// Comando prompteng: compara técnicas de prompt engineering.
//
//	go run ./cmd/prompteng list
//	go run ./cmd/prompteng show -technique few-shot -kind sentiment
//	go run ./cmd/prompteng run -technique chain-of-thought -kind math "Quanto é 15% de 240?"
//	go run ./cmd/prompteng compare -provider ollama
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"prompteng/internal/llm"
	"prompteng/prompt"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	provider := fs.String("provider", "", "provedor do LLM: "+strings.Join(llm.Providers, ", "))
	model := fs.String("model", "", "modelo do LLM")
	tech := fs.String("technique", "", "técnica (vazio = todas)")
	kind := fs.String("kind", "", "math | sentiment (vazio = todas)")
	data := fs.String("tasks", "data/tasks.jsonl", "tarefas com gabarito")
	verbose := fs.Bool("v", false, "mostra cada resposta")
	fs.Parse(os.Args[2:])
	ctx := context.Background()

	switch cmd {
	case "list":
		for _, t := range prompt.Techniques {
			fmt.Printf("%-18s %s\n", t.Name, t.Description)
		}

	case "show":
		t := mustTechnique(*tech)
		k := or(*kind, "math")
		req, err := t.Build(prompt.Task{Kind: k, Input: "<ENTRADA DO USUÁRIO>"})
		check(err)
		fmt.Printf("=== SYSTEM ===\n%s\n=== USER ===\n%s\n(json=%v temperatura=%.1f amostras=%d)\n", req.System, req.Messages[0].Content, req.JSON, req.Temperature, max(t.Samples, 1))

	case "run":
		c := client(*provider, *model)
		t := mustTechnique(*tech)
		res, err := t.Run(ctx, c, prompt.Task{Kind: or(*kind, "math"), Input: strings.Join(fs.Args(), " ")})
		check(err)
		fmt.Printf("%s\n\n→ resposta extraída: %q (tokens in=%d out=%d)\n", res.Raw, res.Answer, res.Tokens.InputTokens, res.Tokens.OutputTokens)

	case "compare":
		c := client(*provider, *model)
		tasks := loadTasks(*data, *kind)
		var techs []prompt.Technique
		for _, t := range prompt.Techniques {
			if *tech == "" || t.Name == *tech {
				techs = append(techs, t)
			}
		}
		fmt.Printf("## Prompt Engineering — `%s` · %d tarefas\n\n", c.Name(), len(tasks))
		fmt.Println("| Técnica | Matemática | Sentimento | Total | Tokens médios (in/out) | Tempo |")
		fmt.Println("|---|---|---|---|---|---|")
		var details strings.Builder
		for _, t := range techs {
			ok, n := map[string]int{}, map[string]int{}
			var in, out int
			start := time.Now()
			for _, task := range tasks {
				res, err := t.Run(ctx, c, task)
				check(err)
				n[task.Kind]++
				if res.Correct {
					ok[task.Kind]++
				}
				in += res.Tokens.InputTokens
				out += res.Tokens.OutputTokens
				if *verbose {
					fmt.Fprintf(&details, "- **%s** `%s` esperado=%s obtido=%q %s\n", t.Name, short(task.Input), task.Answer, res.Answer, mark(res.Correct))
				}
			}
			cell := func(k string) string {
				if n[k] == 0 {
					return "—"
				}
				return fmt.Sprintf("%d/%d", ok[k], n[k])
			}
			tot := ok["math"] + ok["sentiment"]
			fmt.Printf("| %s | %s | %s | **%.0f%%** | %d / %d | %s |\n", t.Name, cell("math"), cell("sentiment"),
				100*float64(tot)/float64(len(tasks)), in/len(tasks), out/len(tasks), time.Since(start).Round(time.Millisecond))
		}
		if details.Len() > 0 {
			fmt.Println("\n### Detalhes\n\n" + details.String())
		}

	default:
		usage()
	}
}

func client(p, m string) llm.Client {
	c, err := llm.New(llm.Config{Provider: p, Model: m})
	check(err)
	return c
}

func mustTechnique(name string) prompt.Technique {
	t, ok := prompt.Find(name)
	if !ok {
		check(fmt.Errorf("técnica %q desconhecida; veja: prompteng list", name))
	}
	return t
}

func loadTasks(path, kind string) []prompt.Task {
	f, err := os.Open(path)
	check(err)
	defer f.Close()
	var ts []prompt.Task
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var t prompt.Task
		if json.Unmarshal(sc.Bytes(), &t) == nil && (kind == "" || t.Kind == kind) {
			ts = append(ts, t)
		}
	}
	return ts
}

func short(s string) string {
	if r := []rune(s); len(r) > 50 {
		return string(r[:50]) + "…"
	}
	return s
}

func mark(b bool) string {
	if b {
		return "✅"
	}
	return "❌"
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func usage() {
	fmt.Fprintln(os.Stderr, "uso: prompteng <list|show|run|compare> [-provider p] [-technique t] [-kind math|sentiment] [-v]")
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
