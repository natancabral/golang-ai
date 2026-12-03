// Package mcp é uma implementação mínima, sem dependências, do Model Context
// Protocol (MCP): JSON-RPC 2.0 sobre stdio (uma mensagem JSON por linha).
//
// Servidores expõem três primitivas para os modelos:
//   - tools:     funções que o modelo pode chamar (tools/list, tools/call)
//   - resources: dados que o host pode ler (resources/list, resources/read)
//   - prompts:   templates reutilizáveis (prompts/list, prompts/get)
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// ProtocolVersion anunciada no initialize.
const ProtocolVersion = "2025-06-18"

// Códigos de erro JSON-RPC.
const (
	ErrParse          = -32700
	ErrInvalidRequest = -32600
	ErrMethodNotFound = -32601
	ErrInvalidParams  = -32602
	ErrInternal       = -32603
)

type message struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  json.RawMessage  `json:"result,omitempty"`
	Error   *RPCError        `json:"error,omitempty"`
}

// RPCError é um erro JSON-RPC.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string { return fmt.Sprintf("mcp erro %d: %s", e.Code, e.Message) }

// Implementation identifica cliente/servidor.
type Implementation struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitializeResult é a resposta do initialize.
type InitializeResult struct {
	ProtocolVersion string         `json:"protocolVersion"`
	Capabilities    map[string]any `json:"capabilities"`
	ServerInfo      Implementation `json:"serverInfo"`
	Instructions    string         `json:"instructions,omitempty"`
}

// Tool é uma ferramenta exposta pelo servidor.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Handler     ToolHandler    `json:"-"`
}

// ToolHandler executa a ferramenta.
type ToolHandler func(ctx context.Context, args map[string]any) (string, error)

// Content é um bloco de conteúdo (apenas texto nesta implementação).
type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// CallToolResult é o retorno de tools/call. Erros da ferramenta voltam com
// IsError=true (e não como erro de protocolo), para o modelo poder reagir.
type CallToolResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

// Text concatena os blocos de texto.
func (r CallToolResult) Text() string {
	s := ""
	for _, c := range r.Content {
		s += c.Text
	}
	return s
}

// Resource é um dado legível pelo host.
type Resource struct {
	URI         string                 `json:"uri"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	MimeType    string                 `json:"mimeType,omitempty"`
	Read        func() (string, error) `json:"-"`
}

// ResourceContents é o retorno de resources/read.
type ResourceContents struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text"`
}

// PromptArgument descreve um argumento de prompt.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// Prompt é um template exposto pelo servidor.
type Prompt struct {
	Name        string                                       `json:"name"`
	Description string                                       `json:"description,omitempty"`
	Arguments   []PromptArgument                             `json:"arguments,omitempty"`
	Get         func(args map[string]string) (string, error) `json:"-"`
}

// PromptMessage é uma mensagem gerada por prompts/get.
type PromptMessage struct {
	Role    string  `json:"role"`
	Content Content `json:"content"`
}
