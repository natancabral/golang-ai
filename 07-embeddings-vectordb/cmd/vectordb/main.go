// Comando vectordb: embeddings, similaridade e bancos vetoriais.
//
//	go run ./cmd/vectordb similarity -embed ollama "fone sem fio" "headphone bluetooth" "cafeteira"
//	go run ./cmd/vectordb search -embed ollama -backend hnsw "algo para ouvir música correndo"
//	go run ./cmd/vectordb search -embed ollama -category casa "segurança da minha casa"
//	go run ./cmd/vectordb search -backend qdrant -embed ollama "presente para gamer"
//	go run ./cmd/vectordb bench -n 20000 -dim 128
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"vectordb/internal/llm"
	"vectordb/vector"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	embed := fs.String("embed", "", "embeddings: mock, ollama, openai, gemini (padrão $EMBED_PROVIDER)")
	embedModel := fs.String("embed-model", "", "modelo de embeddings")
	backend := fs.String("backend", "flat", "flat | hnsw | qdrant")
	qdrantURL := fs.String("qdrant", "http://localhost:6333", "URL do Qdrant")
	category := fs.String("category", "", "filtro por categoria (metadado)")
	k := fs.Int("k", 5, "resultados")
	n := fs.Int("n", 20000, "bench: quantidade de vetores")
	dim := fs.Int("dim", 128, "bench: dimensão")
	nq := fs.Int("queries", 200, "bench: quantidade de consultas")
	m := fs.Int("m", 16, "HNSW: vizinhos por nó")
	efc := fs.Int("efc", 100, "HNSW: efConstruction")
	efs := fs.String("efs", "16,32,64,128", "bench: valores de efSearch a testar")
	fs.Parse(os.Args[2:])
	ctx := context.Background()

	newEmb := func() llm.Embedder {
		e, err := llm.NewEmbedder(llm.Config{Provider: *embed, Model: *embedModel})
		check(err)
		return e
	}

	switch cmd {
	case "similarity":
		texts := fs.Args()
		if len(texts) < 2 {
			usage()
		}
		emb := newEmb()
		vs, err := emb.Embed(ctx, texts)
		check(err)
		fmt.Printf("Similaridade de cosseno (%s, dimensão %d)\n\n", emb.Name(), len(vs[0]))
		for i := range texts {
			fmt.Printf("%-3d %s\n", i, texts[i])
		}
		fmt.Print("\n     ")
		for j := range texts {
			fmt.Printf("%6d", j)
		}
		fmt.Println()
		for i := range vs {
			fmt.Printf("%-5d", i)
			for j := range vs {
				fmt.Printf("%6.2f", llm.Cosine(vs[i], vs[j]))
			}
			fmt.Println()
		}

	case "search":
		q := strings.Join(fs.Args(), " ")
		emb := newEmb()
		items := loadProducts(ctx, emb)
		var store vector.Store
		switch *backend {
		case "flat":
			store = vector.NewFlat()
		case "hnsw":
			store = vector.NewHNSW(*m, *efc, 64, 1)
		case "qdrant":
			qs, err := vector.NewQdrant(ctx, *qdrantURL, "produtos_"+sanitize(emb.Name()), len(items[0].Vector), false)
			check(err)
			store = qs
		default:
			check(fmt.Errorf("backend desconhecido %q", *backend))
		}
		check(store.Upsert(items...))
		qv, err := emb.Embed(ctx, []string{q})
		check(err)
		var filter map[string]string
		if *category != "" {
			filter = map[string]string{"category": *category}
		}
		start := time.Now()
		rs, err := store.Search(qv[0], *k, filter)
		check(err)
		fmt.Printf("🔎 %q em %s (%d itens, %s, %s)\n\n", q, store.Name(), store.Len(), emb.Name(), time.Since(start).Round(time.Microsecond))
		for _, r := range rs {
			fmt.Printf("  %.3f  [%s/%s] %s\n", r.Score, r.ID, r.Meta["category"], r.Text)
		}

	case "bench":
		all := vector.RandomItems(*n+*nq, *dim, 50, 7) // consultas da mesma distribuição
		items := all[:*n]
		queries := make([][]float32, *nq)
		for i, it := range all[*n:] {
			queries[i] = it.Vector
		}
		stores := []vector.Store{vector.NewFlat()}
		for _, e := range strings.Split(*efs, ",") {
			var ef int
			fmt.Sscan(e, &ef)
			stores = append(stores, vector.NewHNSW(*m, *efc, ef, 1))
		}
		fmt.Printf("## Benchmark — %d vetores, dim=%d, %d consultas, recall@%d\n\n", *n, *dim, *nq, *k)
		fmt.Println("| Índice | Construção | Latência média | Consultas/s | Recall |")
		fmt.Println("|---|---|---|---|---|")
		for _, s := range stores {
			rs, err := vector.Benchmark(items, queries, *k, s)
			check(err)
			r := rs[0]
			fmt.Printf("| %s | %s | %s | %.0f | %.1f%% |\n", r.Store, r.Build.Round(time.Millisecond), r.AvgQuery.Round(time.Microsecond), r.QueriesPerS, 100*r.RecallAtK)
		}

	default:
		usage()
	}
}

// loadProducts embeda o catálogo uma vez e guarda em cache por embedder.
func loadProducts(ctx context.Context, emb llm.Embedder) []vector.Item {
	cache := "data/index-" + sanitize(emb.Name()) + ".json"
	if items, err := vector.LoadItems(cache); err == nil {
		return items
	}
	f, err := os.Open("data/products.jsonl")
	check(err)
	defer f.Close()
	var items []vector.Item
	var texts []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var p struct{ ID, Category, Text string }
		check(json.Unmarshal(sc.Bytes(), &p))
		items = append(items, vector.Item{ID: p.ID, Text: p.Text, Meta: map[string]string{"category": p.Category}})
		texts = append(texts, p.Text)
	}
	fmt.Fprintf(os.Stderr, "gerando embeddings de %d produtos com %s...\n", len(texts), emb.Name())
	vs, err := emb.Embed(ctx, texts)
	check(err)
	for i := range items {
		items[i].Vector = vs[i]
	}
	check(vector.SaveItems(cache, items))
	return items
}

var nonAlnum = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func sanitize(s string) string { return strings.Trim(nonAlnum.ReplaceAllString(s, "_"), "_") }

func usage() {
	fmt.Fprintln(os.Stderr, "uso: vectordb <similarity|search|bench> [-embed e] [-backend flat|hnsw|qdrant] [-category c] [texto]")
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
