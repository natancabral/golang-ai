// mcp-server é um servidor MCP via stdio. Pode ser usado por qualquer host
// MCP (Claude Code, Claude Desktop, Cursor...) ou pelo mcp-host deste projeto.
//
//	go build -o bin/mcp-server ./cmd/mcp-server
//	claude mcp add novatech -- $(pwd)/bin/mcp-server -data $(pwd)/data
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"mcp/novatech"
)

func main() {
	data := flag.String("data", "data", "pasta com orders.json e files/")
	verbose := flag.Bool("v", false, "loga requisições no stderr")
	flag.Parse()

	s, err := novatech.New(*data)
	if err != nil {
		log.Fatal(err)
	}
	if *verbose {
		s.Log = log.New(os.Stderr, "[mcp-server] ", log.Ltime)
	}
	// stdout é exclusivo do protocolo; logs vão para stderr.
	if err := s.Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
