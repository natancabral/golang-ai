package fc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"funccall/internal/llm"
)

// Function é uma função do sistema exposta ao modelo.
type Function struct {
	Name        string
	Description string
	Parameters  map[string]any
	Handler     func(ctx context.Context, args map[string]any) (any, error)
}

// Registry guarda as funções e faz o despacho seguro.
type Registry struct{ fns []Function }

func (r *Registry) Register(f Function) { r.fns = append(r.fns, f) }

func (r *Registry) Get(name string) (Function, bool) {
	for _, f := range r.fns {
		if f.Name == name {
			return f, true
		}
	}
	return Function{}, false
}

// Tools devolve as definições no formato do pacote llm.
func (r *Registry) Tools() []llm.Tool {
	var ts []llm.Tool
	for _, f := range r.fns {
		ts = append(ts, llm.Tool{Name: f.Name, Description: f.Description, Parameters: f.Parameters})
	}
	return ts
}

// Call é o registro de uma chamada (pedida pelo modelo) e do que aconteceu.
type Call struct {
	Name   string         `json:"name"`
	Args   map[string]any `json:"args"`
	Errors []string       `json:"errors,omitempty"`
	Result string         `json:"result,omitempty"`
}

// Dispatch valida e executa uma chamada. Erros de validação/execução viram
// texto para o modelo poder corrigir os parâmetros na próxima rodada.
func (r *Registry) Dispatch(ctx context.Context, tc llm.ToolCall) Call {
	c := Call{Name: tc.Name, Args: tc.Args}
	if c.Args == nil {
		c.Args = map[string]any{}
	}
	f, ok := r.Get(tc.Name)
	if !ok {
		c.Errors = []string{"função inexistente: " + tc.Name}
		return c
	}
	if errs := Validate(c.Args, f.Parameters); len(errs) > 0 {
		c.Errors = errs
		return c
	}
	out, err := f.Handler(ctx, c.Args)
	if err != nil {
		c.Errors = []string{err.Error()}
		return c
	}
	b, _ := json.Marshal(out)
	c.Result = string(b)
	return c
}

// Message converte o registro em mensagem de ferramenta para o LLM.
func (c Call) Message(id string) llm.Message {
	content := c.Result
	if len(c.Errors) > 0 {
		content = "ERRO de validação/execução: " + strings.Join(c.Errors, "; ") + ". Corrija os parâmetros e tente novamente."
	}
	return llm.Message{Role: llm.RoleTool, ToolCallID: id, Name: c.Name, Content: content}
}

// Result é o resultado do fluxo completo.
type Result struct {
	Calls  []Call
	Answer string
	Rounds int
}

// Run executa o ciclo: pergunta → modelo pede função(ões) → validação →
// execução → resultado volta ao modelo → resposta final.
func Run(ctx context.Context, c llm.Client, reg *Registry, question string, maxRounds int) (Result, error) {
	system := "Você é o assistente da NovaTech Store. Quando a pergunta exigir dados ou ações do sistema, chame a função adequada com os parâmetros corretos. Para perguntas gerais, responda direto. Responda em português."
	msgs := []llm.Message{{Role: llm.RoleUser, Content: question}}
	var res Result
	for res.Rounds = 1; res.Rounds <= maxRounds; res.Rounds++ {
		r, err := c.Chat(ctx, llm.Request{System: system, Messages: msgs, Tools: reg.Tools()})
		if err != nil {
			return res, err
		}
		if len(r.ToolCalls) == 0 {
			res.Answer = r.Text
			return res, nil
		}
		msgs = append(msgs, llm.Message{Role: llm.RoleAssistant, Content: r.Text, ToolCalls: r.ToolCalls})
		for _, tc := range r.ToolCalls {
			call := reg.Dispatch(ctx, tc)
			res.Calls = append(res.Calls, call)
			msgs = append(msgs, call.Message(tc.ID))
		}
	}
	return res, fmt.Errorf("sem resposta final após %d rodadas", maxRounds)
}

// ProviderFormat mostra como a mesma função é declarada em cada API.
func ProviderFormat(f Function, provider string) any {
	switch provider {
	case "openai", "ollama":
		return map[string]any{"type": "function", "function": map[string]any{"name": f.Name, "description": f.Description, "parameters": f.Parameters}}
	case "anthropic":
		return map[string]any{"name": f.Name, "description": f.Description, "input_schema": f.Parameters}
	case "gemini":
		return map[string]any{"functionDeclarations": []any{map[string]any{"name": f.Name, "description": f.Description, "parameters": f.Parameters}}}
	}
	return f
}
