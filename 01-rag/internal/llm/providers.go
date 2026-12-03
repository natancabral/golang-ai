package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ---------------------------------------------------------------- Anthropic

// Anthropic fala com a Messages API do Claude.
type Anthropic struct{ BaseURL, APIKey, Model string }

func (a *Anthropic) Name() string { return "anthropic/" + a.Model }

func (a *Anthropic) Chat(ctx context.Context, req Request) (Response, error) {
	type block struct {
		Type      string         `json:"type"`
		Text      string         `json:"text,omitempty"`
		ID        string         `json:"id,omitempty"`
		Name      string         `json:"name,omitempty"`
		Input     map[string]any `json:"input,omitempty"`
		ToolUseID string         `json:"tool_use_id,omitempty"`
		Content   string         `json:"content,omitempty"`
	}
	type msg struct {
		Role    string  `json:"role"`
		Content []block `json:"content"`
	}
	var msgs []msg
	for _, m := range req.Messages {
		switch m.Role {
		case RoleTool:
			b := block{Type: "tool_result", ToolUseID: m.ToolCallID, Content: m.Content}
			// resultados consecutivos devem ir na mesma mensagem "user"
			if n := len(msgs); n > 0 && msgs[n-1].Role == "user" && msgs[n-1].Content[0].Type == "tool_result" {
				msgs[n-1].Content = append(msgs[n-1].Content, b)
			} else {
				msgs = append(msgs, msg{Role: "user", Content: []block{b}})
			}
		case RoleAssistant:
			var bs []block
			if m.Content != "" {
				bs = append(bs, block{Type: "text", Text: m.Content})
			}
			for _, tc := range m.ToolCalls {
				in := tc.Args
				if in == nil {
					in = map[string]any{}
				}
				bs = append(bs, block{Type: "tool_use", ID: tc.ID, Name: tc.Name, Input: in})
			}
			msgs = append(msgs, msg{Role: "assistant", Content: bs})
		default:
			msgs = append(msgs, msg{Role: "user", Content: []block{{Type: "text", Text: m.Content}}})
		}
	}
	body := map[string]any{
		"model":       a.Model,
		"max_tokens":  maxTokens(req.MaxTokens),
		"messages":    msgs,
		"temperature": req.Temperature,
	}
	system := req.System
	if req.JSON {
		system = strings.TrimSpace(system + "\nResponda somente com JSON válido, sem texto extra.")
	}
	if system != "" {
		body["system"] = system
	}
	if len(req.Tools) > 0 {
		var ts []map[string]any
		for _, t := range req.Tools {
			ts = append(ts, map[string]any{"name": t.Name, "description": t.Description, "input_schema": schema(t.Parameters)})
		}
		body["tools"] = ts
	}
	var out struct {
		Model   string  `json:"model"`
		Content []block `json:"content"`
		Usage   struct {
			In  int `json:"input_tokens"`
			Out int `json:"output_tokens"`
		} `json:"usage"`
	}
	start := time.Now()
	err := postJSON(ctx, strings.TrimRight(a.BaseURL, "/")+"/v1/messages", map[string]string{
		"x-api-key": a.APIKey, "anthropic-version": "2023-06-01",
	}, body, &out)
	if err != nil {
		return Response{}, err
	}
	r := Response{Model: out.Model, Latency: time.Since(start), Usage: Usage{out.Usage.In, out.Usage.Out}}
	for _, b := range out.Content {
		switch b.Type {
		case "text":
			r.Text += b.Text
		case "tool_use":
			r.ToolCalls = append(r.ToolCalls, ToolCall{ID: b.ID, Name: b.Name, Args: b.Input})
		}
	}
	return r, nil
}

// ---------------------------------------------------------------- OpenAI

// OpenAI fala com a Chat Completions API (também serve para APIs compatíveis).
type OpenAI struct{ BaseURL, APIKey, Model string }

func (o *OpenAI) Name() string { return "openai/" + o.Model }

type oaToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (o *OpenAI) Chat(ctx context.Context, req Request) (Response, error) {
	type msg struct {
		Role       string       `json:"role"`
		Content    *string      `json:"content"`
		ToolCalls  []oaToolCall `json:"tool_calls,omitempty"`
		ToolCallID string       `json:"tool_call_id,omitempty"`
	}
	str := func(s string) *string { return &s }
	var msgs []msg
	if req.System != "" {
		msgs = append(msgs, msg{Role: "system", Content: str(req.System)})
	}
	for _, m := range req.Messages {
		om := msg{Role: m.Role, Content: str(m.Content), ToolCallID: m.ToolCallID}
		for _, tc := range m.ToolCalls {
			var c oaToolCall
			c.ID, c.Type = tc.ID, "function"
			c.Function.Name, c.Function.Arguments = tc.Name, argsJSON(tc.Args)
			om.ToolCalls = append(om.ToolCalls, c)
		}
		if m.Role == RoleAssistant && len(om.ToolCalls) > 0 && m.Content == "" {
			om.Content = nil
		}
		msgs = append(msgs, om)
	}
	body := map[string]any{"model": o.Model, "messages": msgs, "temperature": req.Temperature, "max_tokens": maxTokens(req.MaxTokens)}
	if req.JSON {
		body["response_format"] = map[string]string{"type": "json_object"}
		if req.System == "" {
			msgs = append([]msg{{Role: "system", Content: str("Responda em JSON.")}}, msgs...)
			body["messages"] = msgs
		}
	}
	if len(req.Tools) > 0 {
		body["tools"] = openAITools(req.Tools)
	}
	var out struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content   string       `json:"content"`
				ToolCalls []oaToolCall `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			In  int `json:"prompt_tokens"`
			Out int `json:"completion_tokens"`
		} `json:"usage"`
	}
	start := time.Now()
	err := postJSON(ctx, strings.TrimRight(o.BaseURL, "/")+"/v1/chat/completions",
		map[string]string{"Authorization": "Bearer " + o.APIKey}, body, &out)
	if err != nil {
		return Response{}, err
	}
	if len(out.Choices) == 0 {
		return Response{}, fmt.Errorf("openai: resposta sem choices")
	}
	m := out.Choices[0].Message
	r := Response{Text: m.Content, Model: out.Model, Latency: time.Since(start), Usage: Usage{out.Usage.In, out.Usage.Out}}
	for _, tc := range m.ToolCalls {
		r.ToolCalls = append(r.ToolCalls, ToolCall{ID: tc.ID, Name: tc.Function.Name, Args: parseArgs(tc.Function.Arguments)})
	}
	return r, nil
}

func openAITools(tools []Tool) []map[string]any {
	var ts []map[string]any
	for _, t := range tools {
		ts = append(ts, map[string]any{"type": "function", "function": map[string]any{
			"name": t.Name, "description": t.Description, "parameters": schema(t.Parameters),
		}})
	}
	return ts
}

// ---------------------------------------------------------------- Gemini

// Gemini fala com a API generateContent do Google AI.
type Gemini struct{ BaseURL, APIKey, Model string }

func (g *Gemini) Name() string { return "gemini/" + g.Model }

func (g *Gemini) Chat(ctx context.Context, req Request) (Response, error) {
	type part map[string]any
	type content struct {
		Role  string `json:"role"`
		Parts []part `json:"parts"`
	}
	var contents []content
	for _, m := range req.Messages {
		switch m.Role {
		case RoleTool:
			var resp any
			if json.Unmarshal([]byte(m.Content), &resp) != nil {
				resp = m.Content
			}
			if _, ok := resp.(map[string]any); !ok {
				resp = map[string]any{"result": resp}
			}
			p := part{"functionResponse": map[string]any{"name": m.Name, "response": resp}}
			if n := len(contents); n > 0 && contents[n-1].Role == "user" && contents[n-1].Parts[0]["functionResponse"] != nil {
				contents[n-1].Parts = append(contents[n-1].Parts, p)
			} else {
				contents = append(contents, content{Role: "user", Parts: []part{p}})
			}
		case RoleAssistant:
			var ps []part
			if m.Content != "" {
				ps = append(ps, part{"text": m.Content})
			}
			for _, tc := range m.ToolCalls {
				ps = append(ps, part{"functionCall": map[string]any{"name": tc.Name, "args": tc.Args}})
			}
			contents = append(contents, content{Role: "model", Parts: ps})
		default:
			contents = append(contents, content{Role: "user", Parts: []part{{"text": m.Content}}})
		}
	}
	gen := map[string]any{"temperature": req.Temperature, "maxOutputTokens": maxTokens(req.MaxTokens)}
	if req.JSON && len(req.Tools) == 0 {
		gen["responseMimeType"] = "application/json"
	}
	body := map[string]any{"contents": contents, "generationConfig": gen}
	if req.System != "" {
		body["systemInstruction"] = map[string]any{"parts": []part{{"text": req.System}}}
	}
	if len(req.Tools) > 0 {
		var fns []map[string]any
		for _, t := range req.Tools {
			fns = append(fns, map[string]any{"name": t.Name, "description": t.Description, "parameters": geminiSchema(schema(t.Parameters))})
		}
		body["tools"] = []map[string]any{{"functionDeclarations": fns}}
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text         string `json:"text"`
					FunctionCall *struct {
						Name string         `json:"name"`
						Args map[string]any `json:"args"`
					} `json:"functionCall"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Usage struct {
			In  int `json:"promptTokenCount"`
			Out int `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
		ModelVersion string `json:"modelVersion"`
	}
	start := time.Now()
	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent", strings.TrimRight(g.BaseURL, "/"), g.Model)
	if err := postJSON(ctx, url, map[string]string{"x-goog-api-key": g.APIKey}, body, &out); err != nil {
		return Response{}, err
	}
	r := Response{Model: first(out.ModelVersion, g.Model), Latency: time.Since(start), Usage: Usage{out.Usage.In, out.Usage.Out}}
	if len(out.Candidates) == 0 {
		return r, fmt.Errorf("gemini: resposta sem candidates")
	}
	for i, p := range out.Candidates[0].Content.Parts {
		r.Text += p.Text
		if p.FunctionCall != nil {
			r.ToolCalls = append(r.ToolCalls, ToolCall{ID: fmt.Sprintf("call_%d", i), Name: p.FunctionCall.Name, Args: p.FunctionCall.Args})
		}
	}
	return r, nil
}

// ---------------------------------------------------------------- Ollama

// Ollama fala com um servidor Ollama local (/api/chat).
type Ollama struct{ BaseURL, Model string }

func (o *Ollama) Name() string { return "ollama/" + o.Model }

func (o *Ollama) Chat(ctx context.Context, req Request) (Response, error) {
	type fn struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	type call struct {
		Function fn `json:"function"`
	}
	type msg struct {
		Role      string `json:"role"`
		Content   string `json:"content"`
		ToolCalls []call `json:"tool_calls,omitempty"`
		ToolName  string `json:"tool_name,omitempty"`
	}
	var msgs []msg
	if req.System != "" {
		msgs = append(msgs, msg{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		om := msg{Role: m.Role, Content: m.Content}
		if m.Role == RoleTool {
			om.ToolName = m.Name
		}
		for _, tc := range m.ToolCalls {
			om.ToolCalls = append(om.ToolCalls, call{fn{tc.Name, tc.Args}})
		}
		msgs = append(msgs, om)
	}
	body := map[string]any{
		"model": o.Model, "messages": msgs, "stream": false,
		"options": map[string]any{"temperature": req.Temperature, "num_predict": maxTokens(req.MaxTokens)},
	}
	if req.JSON {
		body["format"] = "json"
	}
	if len(req.Tools) > 0 {
		body["tools"] = openAITools(req.Tools)
	}
	var out struct {
		Model   string `json:"model"`
		Message msg    `json:"message"`
		In      int    `json:"prompt_eval_count"`
		Out     int    `json:"eval_count"`
	}
	start := time.Now()
	if err := postJSON(ctx, strings.TrimRight(o.BaseURL, "/")+"/api/chat", nil, body, &out); err != nil {
		return Response{}, err
	}
	r := Response{Text: out.Message.Content, Model: out.Model, Latency: time.Since(start), Usage: Usage{out.In, out.Out}}
	for i, tc := range out.Message.ToolCalls {
		r.ToolCalls = append(r.ToolCalls, ToolCall{ID: fmt.Sprintf("call_%d", i), Name: tc.Function.Name, Args: tc.Function.Arguments})
	}
	if len(r.ToolCalls) == 0 && len(req.Tools) > 0 {
		if tc, ok := ToolCallFromText(r.Text, req.Tools); ok {
			r.ToolCalls, r.Text = []ToolCall{tc}, ""
		}
	}
	return r, nil
}

// ToolCallFromText recupera uma chamada que modelos pequenos às vezes escrevem
// como texto JSON ({"name": "...", "arguments": {...}}) em vez de usar o campo
// nativo de tool calls. Só aceita nomes de ferramentas declaradas.
func ToolCallFromText(text string, tools []Tool) (ToolCall, bool) {
	s := strings.TrimSpace(text)
	s = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(s, "```json"), "```"), "```")
	i, j := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if i < 0 || j <= i {
		return ToolCall{}, false
	}
	var v struct {
		Name       string         `json:"name"`
		Arguments  map[string]any `json:"arguments"`
		Parameters map[string]any `json:"parameters"`
	}
	if json.Unmarshal([]byte(s[i:j+1]), &v) != nil || v.Name == "" {
		return ToolCall{}, false
	}
	for _, t := range tools {
		if t.Name == v.Name {
			args := v.Arguments
			if args == nil {
				args = v.Parameters
			}
			return ToolCall{ID: "call_text_0", Name: v.Name, Args: args}, true
		}
	}
	return ToolCall{}, false
}

// schema garante um JSON Schema de objeto válido mesmo para ferramentas sem parâmetros.
func schema(p map[string]any) map[string]any {
	if p == nil {
		return map[string]any{"type": "object", "properties": map[string]any{}}
	}
	return p
}

// geminiSchema remove campos de JSON Schema que a API do Gemini rejeita.
func geminiSchema(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			if k == "additionalProperties" || k == "$schema" {
				continue
			}
			out[k] = geminiSchema(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = geminiSchema(x[i])
		}
		return out
	}
	return v
}
