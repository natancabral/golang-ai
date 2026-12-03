// Package host liga um LLM às ferramentas de um servidor MCP: o host
// descobre as tools via tools/list, entrega as definições ao modelo e,
// quando o modelo pede uma chamada, a repassa ao servidor via tools/call.
package host

import (
	"context"
	"fmt"

	"mcp/internal/llm"
	"mcp/mcp"
)

// Event descreve uma chamada feita durante Ask (para trace).
type Event struct {
	Tool    string
	Args    map[string]any
	Result  string
	IsError bool
}

// Tools converte as ferramentas MCP para o formato do LLM.
func Tools(ts []mcp.Tool) []llm.Tool {
	var out []llm.Tool
	for _, t := range ts {
		out = append(out, llm.Tool{Name: t.Name, Description: t.Description, Parameters: t.InputSchema})
	}
	return out
}

// Ask responde a pergunta usando o LLM e as ferramentas do servidor MCP.
func Ask(ctx context.Context, c llm.Client, srv *mcp.Client, question string, maxSteps int, onEvent func(Event)) (string, error) {
	ts, err := srv.ListTools(ctx)
	if err != nil {
		return "", err
	}
	system := "Você é o assistente da NovaTech Store. Use as ferramentas disponíveis para obter dados reais antes de responder. " +
		"Nunca peça ao usuário uma informação que uma ferramenta pode fornecer. Responda em português, de forma curta."
	if srv.Server.Instructions != "" {
		system += "\nInstruções do servidor: " + srv.Server.Instructions
	}
	msgs := []llm.Message{{Role: llm.RoleUser, Content: question}}
	for step := 0; step < maxSteps; step++ {
		r, err := c.Chat(ctx, llm.Request{System: system, Messages: msgs, Tools: Tools(ts)})
		if err != nil {
			return "", err
		}
		if len(r.ToolCalls) == 0 {
			return r.Text, nil
		}
		msgs = append(msgs, llm.Message{Role: llm.RoleAssistant, Content: r.Text, ToolCalls: r.ToolCalls})
		for _, tc := range r.ToolCalls {
			res, err := srv.CallTool(ctx, tc.Name, tc.Args)
			text := res.Text()
			if err != nil {
				text, res.IsError = err.Error(), true
			}
			if onEvent != nil {
				onEvent(Event{Tool: tc.Name, Args: tc.Args, Result: text, IsError: res.IsError})
			}
			if res.IsError {
				text = "ERRO: " + text
			}
			msgs = append(msgs, llm.Message{Role: llm.RoleTool, ToolCallID: tc.ID, Name: tc.Name, Content: text})
		}
	}
	return "", fmt.Errorf("limite de %d passos atingido", maxSteps)
}
