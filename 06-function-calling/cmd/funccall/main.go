// Comando funccall: function calling com validação de JSON Schema.
//
//	go run ./cmd/funccall schemas -format anthropic
//	go run ./cmd/funccall call cancel_order '{"order_id":"NT-1003","reason":"arrependimento"}'
//	go run ./cmd/funccall ask -provider ollama "Qual o status do pedido NT-1002?"
//	go run ./cmd/funccall bench -provider ollama
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"funccall/fc"
	"funccall/internal/llm"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	provider := fs.String("provider", "", "provedor do LLM: "+strings.Join(llm.Providers, ", "))
	model := fs.String("model", "", "modelo do LLM")
	data := fs.String("data", "data/orders.json", "banco de pedidos")
	format := fs.String("format", "openai", "schemas: openai | anthropic | gemini | ollama")
	rounds := fs.Int("rounds", 4, "máximo de rodadas modelo↔funções")
	fs.Parse(os.Args[2:])
	ctx := context.Background()

	newStore := func() *fc.Store {
		s, err := fc.LoadStore(*data)
		check(err)
		return s
	}

	switch cmd {
	case "schemas":
		reg := newStore().Registry()
		for _, t := range reg.Tools() {
			f, _ := reg.Get(t.Name)
			b, _ := json.MarshalIndent(fc.ProviderFormat(f, *format), "", "  ")
			fmt.Println(string(b))
		}

	case "call":
		if fs.NArg() < 1 {
			usage()
		}
		args := map[string]any{}
		if fs.NArg() > 1 {
			check(json.Unmarshal([]byte(fs.Arg(1)), &args))
		}
		c := newStore().Registry().Dispatch(ctx, llm.ToolCall{Name: fs.Arg(0), Args: args})
		b, _ := json.MarshalIndent(c, "", "  ")
		fmt.Println(string(b))

	case "ask":
		c, err := llm.New(llm.Config{Provider: *provider, Model: *model})
		check(err)
		res, err := fc.Run(ctx, c, newStore().Registry(), strings.Join(fs.Args(), " "), *rounds)
		for _, call := range res.Calls {
			b, _ := json.Marshal(call.Args)
			if len(call.Errors) > 0 {
				fmt.Fprintf(os.Stderr, "⚙️  %s %s → ⚠️ %s\n", call.Name, b, strings.Join(call.Errors, "; "))
			} else {
				fmt.Fprintf(os.Stderr, "⚙️  %s %s → %s\n", call.Name, b, call.Result)
			}
		}
		check(err)
		fmt.Printf("\n%s\n(%s · %d rodada(s))\n", res.Answer, c.Name(), res.Rounds)

	case "bench":
		c, err := llm.New(llm.Config{Provider: *provider, Model: *model})
		check(err)
		rows := fc.RunBench(ctx, func(q string) (fc.Result, error) {
			return fc.Run(ctx, c, newStore().Registry(), q, *rounds) // banco novo por caso
		})
		fc.WriteBench(os.Stdout, fmt.Sprintf("Function Calling — `%s`", c.Name()), rows)

	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "uso: funccall <schemas|call|ask|bench> [-provider p] [-format f] [args]")
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
