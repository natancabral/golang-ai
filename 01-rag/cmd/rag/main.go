// Comando rag: ingestão, perguntas e avaliação de RAG.
//
//	go run ./cmd/rag ingest
//	go run ./cmd/rag ask "Em quantos dias posso pedir reembolso?"
//	go run ./cmd/rag ask -no-rag "Em quantos dias posso pedir reembolso?"
//	go run ./cmd/rag eval -k 3 -hybrid 0.3
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"rag/internal/llm"
	"rag/rag"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	provider := fs.String("provider", "", "provedor do LLM: "+strings.Join(llm.Providers, ", ")+" (padrão $LLM_PROVIDER ou mock)")
	model := fs.String("model", "", "modelo do LLM (padrão $LLM_MODEL ou o do provedor)")
	embed := fs.String("embed", "", "provedor de embeddings: mock, ollama, openai, gemini (padrão $EMBED_PROVIDER)")
	embedModel := fs.String("embed-model", "", "modelo de embeddings")
	docs := fs.String("docs", "data/docs", "pasta com os documentos")
	indexPath := fs.String("index", "data/index.json", "arquivo do índice")
	size := fs.Int("chunk", 60, "tamanho do chunk em palavras")
	overlap := fs.Int("overlap", 15, "palavras de sobreposição entre chunks")
	k := fs.Int("k", 3, "quantidade de chunks recuperados")
	hybrid := fs.Float64("hybrid", 0, "peso da busca por palavra-chave (0..1)")
	noRAG := fs.Bool("no-rag", false, "pergunta direto ao modelo, sem contexto")
	showCtx := fs.Bool("show-context", false, "mostra os chunks recuperados")
	evalFile := fs.String("eval-file", "data/eval.jsonl", "arquivo de avaliação")
	fs.Parse(args)

	ctx := context.Background()
	emb, err := llm.NewEmbedder(llm.Config{Provider: *embed, Model: *embedModel})
	check(err)
	opt := rag.SearchOptions{K: *k, Hybrid: *hybrid}

	loadIndex := func() *rag.Index {
		idx, err := rag.Load(*indexPath)
		if err == nil && idx.Embedder == emb.Name() {
			return idx
		}
		fmt.Fprintf(os.Stderr, "(re)indexando %s com %s...\n", *docs, emb.Name())
		idx, err = rag.Ingest(ctx, emb, *docs, *size, *overlap)
		check(err)
		check(idx.Save(*indexPath))
		return idx
	}

	switch cmd {
	case "ingest":
		start := time.Now()
		idx, err := rag.Ingest(ctx, emb, *docs, *size, *overlap)
		check(err)
		check(idx.Save(*indexPath))
		fmt.Printf("%d chunks indexados com %s em %s -> %s\n", len(idx.Chunks), emb.Name(), time.Since(start).Round(time.Millisecond), *indexPath)

	case "search":
		idx := loadIndex()
		hits, err := idx.Search(ctx, emb, strings.Join(fs.Args(), " "), opt)
		check(err)
		for _, h := range hits {
			fmt.Printf("%.3f  [%s] %s\n", h.Score, h.ID, h.Text)
		}

	case "ask":
		q := strings.Join(fs.Args(), " ")
		if q == "" {
			usage()
		}
		c, err := llm.New(llm.Config{Provider: *provider, Model: *model})
		check(err)
		idx := loadIndex()
		start := time.Now()
		a, err := rag.Ask(ctx, c, emb, idx, q, opt, !*noRAG)
		check(err)
		if *showCtx {
			for _, h := range a.Hits {
				fmt.Printf("  %.3f [%s] %s\n", h.Score, h.ID, h.Text)
			}
			fmt.Println()
		}
		fmt.Println(a.Text)
		fmt.Fprintf(os.Stderr, "\n(%s · %s · tokens in=%d out=%d · %s)\n", c.Name(), emb.Name(), a.Usage.InputTokens, a.Usage.OutputTokens, time.Since(start).Round(time.Millisecond))

	case "eval":
		c, err := llm.New(llm.Config{Provider: *provider, Model: *model})
		check(err)
		idx := loadIndex()
		cases, err := rag.LoadEval(*evalFile)
		check(err)
		fmt.Printf("## Avaliação RAG — LLM `%s`, embeddings `%s`, k=%d, hybrid=%.2f\n\n", c.Name(), emb.Name(), *k, *hybrid)
		for _, use := range []bool{false, true} {
			res, err := rag.Evaluate(ctx, c, emb, idx, cases, opt, use)
			check(err)
			res.WriteMarkdown(os.Stdout)
		}

	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `uso: rag <ingest|search|ask|eval> [flags] [pergunta]
  rag ingest -embed ollama
  rag search "frete grátis nordeste"
  rag ask -provider ollama -show-context "Quanto custa a NovaCare?"
  rag ask -no-rag "Quanto custa a NovaCare?"
  rag eval -provider anthropic -embed ollama -k 3`)
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
