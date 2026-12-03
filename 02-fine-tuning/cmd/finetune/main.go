// Comando finetune: prepara datasets, treina localmente e compara abordagens.
//
//	go run ./cmd/finetune validate
//	go run ./cmd/finetune export -format openai -out data/out/openai.jsonl
//	go run ./cmd/finetune train -embed ollama
//	go run ./cmd/finetune compare -provider ollama -embed ollama
//	go run ./cmd/finetune ollama-create -name novatech-suporte
//	go run ./cmd/finetune submit-openai -base-model gpt-4o-mini-2024-07-18
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"finetuning/finetune"
	"finetuning/internal/llm"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	provider := fs.String("provider", "", "provedor do LLM: "+strings.Join(llm.Providers, ", "))
	model := fs.String("model", "", "modelo do LLM")
	embed := fs.String("embed", "", "provedor de embeddings: mock, ollama, openai, gemini")
	data := fs.String("data", "data/tickets.jsonl", "dataset JSONL {text,label}")
	format := fs.String("format", "openai", "export: openai | gemini | ollama")
	out := fs.String("out", "", "arquivo de saída (padrão stdout)")
	modelPath := fs.String("classifier", "data/classifier.model.json", "onde salvar o classificador treinado")
	epochs := fs.Int("epochs", 200, "épocas de treino")
	lr := fs.Float64("lr", 0.5, "taxa de aprendizado")
	testRatio := fs.Float64("test", 0.3, "fração do dataset para teste")
	seed := fs.Int64("seed", 42, "semente do split/treino")
	shots := fs.Int("shots", 8, "exemplos no few-shot")
	name := fs.String("name", "novatech-suporte", "nome do modelo customizado no Ollama")
	base := fs.String("base", "qwen2.5:1.5b", "modelo base do Ollama")
	custom := fs.String("custom", "", "compare: também avalia este modelo do Ollama (ex.: novatech-suporte)")
	baseModel := fs.String("base-model", "gpt-4o-mini-2024-07-18", "submit-openai: modelo base")
	job := fs.String("job", "", "status-openai: id do job")
	fs.Parse(os.Args[2:])

	ctx := context.Background()
	ex, err := finetune.LoadJSONL(*data)
	check(err)
	train, test := finetune.Split(ex, *testRatio, *seed)

	switch cmd {
	case "validate":
		issues := finetune.Validate(ex, 5)
		count := map[string]int{}
		for _, e := range ex {
			count[e.Label]++
		}
		fmt.Printf("%d exemplos · por rótulo: %v · treino=%d teste=%d\n", len(ex), count, len(train), len(test))
		for _, i := range issues {
			fmt.Println(" -", i)
		}
		if len(issues) > 0 {
			os.Exit(1)
		}
		fmt.Println("dataset OK ✅")

	case "export":
		var buf bytes.Buffer
		switch *format {
		case "openai":
			check(finetune.WriteOpenAI(&buf, train))
		case "gemini":
			check(finetune.WriteGemini(&buf, train))
		case "ollama":
			finetune.WriteModelfile(&buf, *base, train, *shots)
		default:
			check(fmt.Errorf("formato desconhecido %q", *format))
		}
		write(*out, buf.Bytes())

	case "train":
		emb, err := llm.NewEmbedder(llm.Config{Provider: *embed})
		check(err)
		start := time.Now()
		clf, hist := trainClassifier(ctx, emb, train, finetune.TrainConfig{Epochs: *epochs, LR: *lr, Seed: *seed})
		check(clf.Save(*modelPath))
		fmt.Printf("treinado com %s em %s · perda: época 1 = %.4f → época %d = %.4f\n", emb.Name(), time.Since(start).Round(time.Millisecond), hist[0], len(hist), hist[len(hist)-1])
		rep := evalClassifier(ctx, emb, clf, test)
		fmt.Printf("acurácia no teste: %.1f%% (%d/%d) · modelo salvo em %s\n\n", 100*rep.Accuracy(), rep.Correct, rep.Total, *modelPath)
		rep.WriteConfusion(os.Stdout)

	case "predict":
		emb, err := llm.NewEmbedder(llm.Config{Provider: *embed})
		check(err)
		clf, err := finetune.LoadClassifier(*modelPath)
		check(err)
		if clf.Embedder != emb.Name() {
			check(fmt.Errorf("classificador treinado com %s, mas embedder atual é %s", clf.Embedder, emb.Name()))
		}
		v, err := emb.Embed(ctx, []string{strings.Join(fs.Args(), " ")})
		check(err)
		label, conf := clf.Predict(v[0])
		fmt.Printf("%s (%.0f%%)\n%s\n", label, 100*conf, finetune.BrandReply(label))

	case "compare":
		c, err := llm.New(llm.Config{Provider: *provider, Model: *model})
		check(err)
		emb, err := llm.NewEmbedder(llm.Config{Provider: *embed})
		check(err)
		fmt.Printf("## Fine-tuning vs Prompting — LLM `%s`, embeddings `%s`, treino=%d teste=%d\n\n", c.Name(), emb.Name(), len(train), len(test))
		fmt.Println("| Abordagem | Acurácia | Tempo |")
		fmt.Println("|---|---|---|")
		var reports []*finetune.Report
		row := func(r *finetune.Report, d time.Duration) {
			fmt.Printf("| %s | %.1f%% (%d/%d) | %s |\n", r.Name, 100*r.Accuracy(), r.Correct, r.Total, d.Round(time.Millisecond))
			reports = append(reports, r)
		}
		llmRun := func(name string, cl llm.Client, sh []finetune.Example) {
			r, start := finetune.NewReport(name), time.Now()
			for _, e := range test {
				p, err := finetune.ClassifyLLM(ctx, cl, e.Text, sh)
				check(err)
				r.Add(e.Label, p)
			}
			row(r, time.Since(start))
		}
		llmRun("LLM zero-shot", c, nil)
		llmRun(fmt.Sprintf("LLM few-shot (%d exemplos)", *shots), c, finetune.FewShot(train, *shots))
		if *custom != "" {
			cc, err := llm.New(llm.Config{Provider: "ollama", Model: *custom})
			check(err)
			llmRun("Ollama customizado ("+*custom+")", cc, nil)
		}
		start := time.Now()
		clf, _ := trainClassifier(ctx, emb, train, finetune.TrainConfig{Epochs: *epochs, LR: *lr, Seed: *seed})
		rep := evalClassifier(ctx, emb, clf, test)
		rep.Name = "Classificador treinado (embeddings + softmax)"
		row(rep, time.Since(start))
		fmt.Println()
		for _, r := range reports {
			r.WriteConfusion(os.Stdout)
		}

	case "ollama-create":
		host := os.Getenv("OLLAMA_HOST")
		if host == "" {
			host = "http://localhost:11434"
		}
		check(finetune.OllamaCreate(ctx, host, *name, *base, train, *shots))
		fmt.Printf("modelo %q criado a partir de %s com %d exemplos.\nTeste: ollama run %s \"Meu pedido não chegou\"\n", *name, *base, *shots, *name)

	case "submit-openai":
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			check(fmt.Errorf("defina OPENAI_API_KEY"))
		}
		var buf bytes.Buffer
		check(finetune.WriteOpenAI(&buf, train))
		id, err := finetune.OpenAIJob(ctx, baseURL(), key, *baseModel, buf.Bytes())
		check(err)
		fmt.Println("job criado:", id, "\nacompanhe: go run ./cmd/finetune status-openai -job", id)

	case "status-openai":
		status, m, err := finetune.OpenAIJobStatus(ctx, baseURL(), os.Getenv("OPENAI_API_KEY"), *job)
		check(err)
		fmt.Println("status:", status, "modelo:", m)
		if m != "" {
			fmt.Printf("use: go run ./cmd/finetune compare -provider openai -model %s\n", m)
		}

	default:
		usage()
	}
}

func trainClassifier(ctx context.Context, emb llm.Embedder, train []finetune.Example, cfg finetune.TrainConfig) (*finetune.Classifier, []float64) {
	X, err := emb.Embed(ctx, finetune.Texts(train))
	check(err)
	clf, hist := finetune.Train(X, finetune.LabelIndex(train), finetune.Labels, cfg)
	clf.Embedder = emb.Name()
	return clf, hist
}

func evalClassifier(ctx context.Context, emb llm.Embedder, clf *finetune.Classifier, test []finetune.Example) *finetune.Report {
	X, err := emb.Embed(ctx, finetune.Texts(test))
	check(err)
	r := finetune.NewReport("classificador")
	for i, e := range test {
		p, _ := clf.Predict(X[i])
		r.Add(e.Label, p)
	}
	return r
}

func baseURL() string {
	if u := os.Getenv("OPENAI_BASE_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://api.openai.com"
}

func write(path string, b []byte) {
	if path == "" {
		os.Stdout.Write(b)
		return
	}
	check(os.MkdirAll(filepath.Dir(path), 0o755))
	check(os.WriteFile(path, b, 0o644))
	fmt.Fprintf(os.Stderr, "escrito %s (%d bytes)\n", path, len(b))
}

func usage() {
	fmt.Fprintln(os.Stderr, `uso: finetune <validate|export|train|predict|compare|ollama-create|submit-openai|status-openai> [flags]`)
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
