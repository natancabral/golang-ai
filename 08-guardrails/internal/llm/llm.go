// Package llm é uma camada fina e sem dependências externas sobre vários
// provedores de LLM (mock, Ollama, Anthropic/Claude, OpenAI/GPT e Google Gemini).
//
// O mesmo arquivo é copiado em todos os projetos do repositório para que cada
// projeto continue sendo um módulo Go 100% independente.
package llm

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

// Roles aceitos em Message.Role.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// ToolCall é uma chamada de função pedida pelo modelo.
type ToolCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// Message é uma mensagem da conversa. Para resultados de ferramenta use
// Role=RoleTool, ToolCallID e Name (o Gemini exige o nome da função).
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

// Tool descreve uma função que o modelo pode chamar. Parameters é um JSON Schema.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// Request é uma requisição de chat independente de provedor.
type Request struct {
	System      string
	Messages    []Message
	Tools       []Tool
	Temperature float64
	MaxTokens   int
	JSON        bool // pede saída em JSON quando o provedor suporta
}

// Usage traz a contagem de tokens quando o provedor informa.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Response é a resposta do modelo.
type Response struct {
	Text      string
	ToolCalls []ToolCall
	Usage     Usage
	Model     string
	Latency   time.Duration
}

// Client é implementado por todos os provedores.
type Client interface {
	Chat(ctx context.Context, req Request) (Response, error)
	Name() string
}

// Ask é um atalho para uma pergunta simples.
func Ask(ctx context.Context, c Client, system, prompt string) (string, error) {
	r, err := c.Chat(ctx, Request{System: system, Messages: []Message{{Role: RoleUser, Content: prompt}}})
	return r.Text, err
}

// Config define provedor e modelo. Campos vazios são lidos do ambiente.
type Config struct {
	Provider string // mock | ollama | anthropic | openai | gemini
	Model    string
}

// Providers lista os provedores suportados.
var Providers = []string{"mock", "ollama", "anthropic", "openai", "gemini"}

// FromEnv cria um Client a partir de LLM_PROVIDER / LLM_MODEL.
func FromEnv() (Client, error) { return New(Config{}) }

// New cria um Client. Provider vazio usa LLM_PROVIDER (padrão "mock").
func New(cfg Config) (Client, error) {
	p := strings.ToLower(first(cfg.Provider, os.Getenv("LLM_PROVIDER"), "mock"))
	model := first(cfg.Model, os.Getenv("LLM_MODEL"))
	switch p {
	case "mock":
		return NewMock(), nil
	case "ollama":
		return &Ollama{BaseURL: first(os.Getenv("OLLAMA_HOST"), "http://localhost:11434"), Model: first(model, "qwen2.5:1.5b")}, nil
	case "anthropic", "claude":
		key := os.Getenv("ANTHROPIC_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("defina ANTHROPIC_API_KEY para usar o provedor anthropic")
		}
		return &Anthropic{BaseURL: first(os.Getenv("ANTHROPIC_BASE_URL"), "https://api.anthropic.com"), APIKey: key, Model: first(model, "claude-sonnet-5-5")}, nil
	case "openai", "gpt":
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("defina OPENAI_API_KEY para usar o provedor openai")
		}
		return &OpenAI{BaseURL: first(os.Getenv("OPENAI_BASE_URL"), "https://api.openai.com"), APIKey: key, Model: first(model, "gpt-4o-mini")}, nil
	case "gemini", "google":
		key := first(os.Getenv("GEMINI_API_KEY"), os.Getenv("GOOGLE_API_KEY"))
		if key == "" {
			return nil, fmt.Errorf("defina GEMINI_API_KEY para usar o provedor gemini")
		}
		return &Gemini{BaseURL: first(os.Getenv("GEMINI_BASE_URL"), "https://generativelanguage.googleapis.com"), APIKey: key, Model: first(model, "gemini-2.5-flash")}, nil
	}
	return nil, fmt.Errorf("provedor desconhecido %q (use um de %v)", p, Providers)
}

func first(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
