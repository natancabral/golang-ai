// mcp-host inicia um servidor MCP como subprocesso e conversa com ele.
//
//	go run ./cmd/mcp-host inspect
//	go run ./cmd/mcp-host call get_order_status '{"order_id":"NT-1002"}'
//	go run ./cmd/mcp-host read file:///politicas.txt
//	go run ./cmd/mcp-host prompt resposta_cliente '{"order_id":"NT-1002","tom":"formal"}'
//	go run ./cmd/mcp-host ask -provider ollama "Qual o status do pedido NT-1004?"
//	go run ./cmd/mcp-host ask -server "npx -y @modelcontextprotocol/server-everything" "..."
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"mcp/host"
	"mcp/internal/llm"
	"mcp/mcp"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	server := fs.String("server", "go run ./cmd/mcp-server", "comando que inicia o servidor MCP (stdio)")
	provider := fs.String("provider", "", "provedor do LLM: "+strings.Join(llm.Providers, ", "))
	model := fs.String("model", "", "modelo do LLM")
	fs.Parse(os.Args[2:])
	args := fs.Args()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	parts := strings.Fields(*server)
	proc := exec.Command(parts[0], parts[1:]...)
	proc.Stderr = os.Stderr
	cli, err := mcp.NewStdioClient(proc)
	check(err)
	defer cli.Close()
	info, err := cli.Initialize(ctx, mcp.Implementation{Name: "golang-ai-host", Version: "1.0.0"})
	check(err)
	fmt.Fprintf(os.Stderr, "conectado a %s %s (protocolo %s)\n", info.ServerInfo.Name, info.ServerInfo.Version, info.ProtocolVersion)

	switch cmd {
	case "inspect":
		ts, err := cli.ListTools(ctx)
		check(err)
		fmt.Println("TOOLS:")
		for _, t := range ts {
			b, _ := json.Marshal(t.InputSchema["properties"])
			fmt.Printf("  %-18s %s  params=%s\n", t.Name, t.Description, b)
		}
		if rs, err := cli.ListResources(ctx); err == nil {
			fmt.Println("RESOURCES:")
			for _, r := range rs {
				fmt.Printf("  %-26s %s\n", r.URI, r.MimeType)
			}
		}
		if ps, err := cli.ListPrompts(ctx); err == nil {
			fmt.Println("PROMPTS:")
			for _, p := range ps {
				fmt.Printf("  %-18s %s\n", p.Name, p.Description)
			}
		}

	case "call":
		need(args, 1)
		in := map[string]any{}
		if len(args) > 1 {
			check(json.Unmarshal([]byte(args[1]), &in))
		}
		r, err := cli.CallTool(ctx, args[0], in)
		check(err)
		fmt.Printf("isError=%v\n%s\n", r.IsError, r.Text())

	case "read":
		need(args, 1)
		text, err := cli.ReadResource(ctx, args[0])
		check(err)
		fmt.Println(text)

	case "prompt":
		need(args, 1)
		in := map[string]string{}
		if len(args) > 1 {
			check(json.Unmarshal([]byte(args[1]), &in))
		}
		text, err := cli.GetPrompt(ctx, args[0], in)
		check(err)
		fmt.Println(text)

	case "ask":
		c, err := llm.New(llm.Config{Provider: *provider, Model: *model})
		check(err)
		ans, err := host.Ask(ctx, c, cli, strings.Join(args, " "), 6, func(e host.Event) {
			b, _ := json.Marshal(e.Args)
			fmt.Fprintf(os.Stderr, "🔌 MCP tools/call %s %s → %s\n", e.Tool, b, e.Result)
		})
		check(err)
		fmt.Printf("\n%s\n(%s)\n", ans, c.Name())

	default:
		usage()
	}
}

func need(args []string, n int) {
	if len(args) < n {
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "uso: mcp-host <inspect|call|read|prompt|ask> [-server cmd] [-provider p] [args]")
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
