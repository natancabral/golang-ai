// Comando agent: executa um agente de IA com ferramentas.
//
//	go run ./cmd/agent tools
//	go run ./cmd/agent run -provider ollama "Quantos pedidos atrasados há em pedidos.csv?"
//	go run ./cmd/agent run -plan -provider anthropic "Some os pedidos atrasados"
//	go run ./cmd/agent chat -provider ollama
//	go run ./cmd/agent bench -provider ollama
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"agents/agent"
	"agents/internal/llm"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	provider := fs.String("provider", "", "provedor do LLM: "+strings.Join(llm.Providers, ", "))
	model := fs.String("model", "", "modelo do LLM")
	workspace := fs.String("workspace", "data/workspace", "pasta sandbox acessível ao agente")
	allow := fs.String("allow", "example.com,api.github.com", "domínios permitidos para http_get")
	maxSteps := fs.Int("max-steps", 8, "limite de passos do loop")
	plan := fs.Bool("plan", false, "pede um plano antes de agir")
	quiet := fs.Bool("q", false, "não mostra o trace")
	fs.Parse(os.Args[2:])

	ctx := context.Background()
	newAgent := func() *agent.Agent {
		c, err := llm.New(llm.Config{Provider: *provider, Model: *model})
		check(err)
		a := &agent.Agent{Client: c, Tools: agent.DefaultTools(*workspace, strings.Split(*allow, ",")), MaxSteps: *maxSteps, Plan: *plan}
		if !*quiet {
			a.OnStep = func(s agent.Step) {
				if s.Thought != "" && s.Tool == "" {
					fmt.Fprintln(os.Stderr, s.Thought)
				}
				fmt.Fprintln(os.Stderr, s)
			}
		}
		return a
	}

	switch cmd {
	case "tools":
		for _, t := range agent.DefaultTools(*workspace, nil) {
			d := t.Def()
			fmt.Printf("%-13s %s\n", d.Name, d.Description)
		}

	case "run":
		a := newAgent()
		ans, _, err := a.Run(ctx, strings.Join(fs.Args(), " "))
		check(err)
		fmt.Println("\n" + ans)

	case "chat":
		a := newAgent()
		fmt.Fprintf(os.Stderr, "Chat com %s (memória ativa). Ctrl+D para sair.\n", a.Client.Name())
		sc := bufio.NewScanner(os.Stdin)
		for fmt.Fprint(os.Stderr, "\nvocê> "); sc.Scan(); fmt.Fprint(os.Stderr, "\nvocê> ") {
			if strings.TrimSpace(sc.Text()) == "" {
				continue
			}
			ans, _, err := a.Run(ctx, sc.Text())
			if err != nil {
				fmt.Println("erro:", err)
				continue
			}
			fmt.Println("agente>", ans)
		}

	case "bench":
		*quiet = true
		a := newAgent()
		rows := agent.RunBench(ctx, newAgent, agent.Bench)
		agent.WriteBench(os.Stdout, fmt.Sprintf("Agente — `%s` (plan=%v, max-steps=%d)", a.Client.Name(), *plan, *maxSteps), rows)

	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "uso: agent <tools|run|chat|bench> [-provider p] [-plan] [-max-steps n] [objetivo]")
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
