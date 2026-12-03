package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var weatherTool = Tool{Name: "get_weather", Description: "Consulta o clima de uma cidade", Parameters: map[string]any{
	"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}, "required": []string{"city"},
}}

// conversation com uma ida e volta de ferramenta, usada por todos os provedores.
var toolConversation = Request{
	System: "sys",
	Tools:  []Tool{weatherTool},
	Messages: []Message{
		{Role: RoleUser, Content: "clima em Recife?"},
		{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: "t1", Name: "get_weather", Args: map[string]any{"city": "Recife"}}}},
		{Role: RoleTool, ToolCallID: "t1", Name: "get_weather", Content: `{"temp":30}`},
	},
}

// fake inicia um servidor que guarda o corpo recebido e devolve reply.
func fake(t *testing.T, path, reply string) (*httptest.Server, *map[string]any) {
	t.Helper()
	got := map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, path) {
			t.Errorf("path = %s, quer prefixo %s", r.URL.Path, path)
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func dig(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			a, _ := v.([]any)
			if k >= len(a) {
				return nil
			}
			v = a[k]
		}
	}
	return v
}

func TestAnthropic(t *testing.T) {
	srv, got := fake(t, "/v1/messages", `{"model":"claude","content":[{"type":"text","text":"ok"},{"type":"tool_use","id":"x","name":"get_weather","input":{"city":"Natal"}}],"usage":{"input_tokens":5,"output_tokens":2}}`)
	c := &Anthropic{BaseURL: srv.URL, APIKey: "k", Model: "claude"}
	r, err := c.Chat(context.Background(), toolConversation)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != "ok" || len(r.ToolCalls) != 1 || r.ToolCalls[0].Args["city"] != "Natal" || r.Usage.InputTokens != 5 {
		t.Fatalf("resposta inesperada: %+v", r)
	}
	if dig(*got, "messages", 2, "content", 0, "type") != "tool_result" || dig(*got, "tools", 0, "input_schema", "type") != "object" {
		t.Fatalf("corpo enviado inesperado: %v", *got)
	}
}

func TestOpenAI(t *testing.T) {
	srv, got := fake(t, "/v1/chat/completions", `{"model":"gpt","choices":[{"message":{"content":"","tool_calls":[{"id":"c1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Natal\"}"}}]}}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`)
	c := &OpenAI{BaseURL: srv.URL, APIKey: "k", Model: "gpt"}
	r, err := c.Chat(context.Background(), toolConversation)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.ToolCalls) != 1 || r.ToolCalls[0].Args["city"] != "Natal" {
		t.Fatalf("resposta inesperada: %+v", r)
	}
	if dig(*got, "messages", 0, "role") != "system" || dig(*got, "messages", 3, "tool_call_id") != "t1" ||
		dig(*got, "messages", 2, "tool_calls", 0, "function", "arguments") != `{"city":"Recife"}` {
		t.Fatalf("corpo enviado inesperado: %v", *got)
	}
}

func TestGemini(t *testing.T) {
	srv, got := fake(t, "/v1beta/models/gem:generateContent", `{"candidates":[{"content":{"parts":[{"text":"oi"},{"functionCall":{"name":"get_weather","args":{"city":"Natal"}}}]}}],"usageMetadata":{"promptTokenCount":4,"candidatesTokenCount":2}}`)
	c := &Gemini{BaseURL: srv.URL, APIKey: "k", Model: "gem"}
	req := toolConversation
	req.Tools = []Tool{{Name: "get_weather", Parameters: map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{}}}}
	r, err := c.Chat(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != "oi" || r.ToolCalls[0].Name != "get_weather" {
		t.Fatalf("resposta inesperada: %+v", r)
	}
	if dig(*got, "tools", 0, "functionDeclarations", 0, "parameters", "additionalProperties") != nil {
		t.Fatal("additionalProperties deveria ser removido para o Gemini")
	}
	if dig(*got, "contents", 1, "role") != "model" || dig(*got, "contents", 2, "parts", 0, "functionResponse", "response", "temp") != 30.0 {
		t.Fatalf("corpo enviado inesperado: %v", *got)
	}
}

func TestOllama(t *testing.T) {
	srv, got := fake(t, "/api/chat", `{"model":"q","message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"get_weather","arguments":{"city":"Natal"}}}]},"prompt_eval_count":7,"eval_count":3}`)
	c := &Ollama{BaseURL: srv.URL, Model: "q"}
	r, err := c.Chat(context.Background(), toolConversation)
	if err != nil {
		t.Fatal(err)
	}
	if r.ToolCalls[0].Args["city"] != "Natal" || r.Usage.OutputTokens != 3 {
		t.Fatalf("resposta inesperada: %+v", r)
	}
	if dig(*got, "messages", 3, "tool_name") != "get_weather" || dig(*got, "stream") != false {
		t.Fatalf("corpo enviado inesperado: %v", *got)
	}
}

func TestMockPicksToolAndSummarizes(t *testing.T) {
	m := NewMock()
	r, _ := m.Chat(context.Background(), Request{Tools: []Tool{weatherTool}, Messages: []Message{{Role: RoleUser, Content: "Qual o clima hoje?"}}})
	if len(r.ToolCalls) != 1 || r.ToolCalls[0].Name != "get_weather" {
		t.Fatalf("mock deveria chamar get_weather: %+v", r)
	}
	r, _ = m.Chat(context.Background(), toolConversation)
	if !strings.Contains(r.Text, `"temp":30`) {
		t.Fatalf("mock deveria resumir resultado: %q", r.Text)
	}
}

func TestMockAnswersFromContext(t *testing.T) {
	r, _ := NewMock().Chat(context.Background(), Request{System: "O prazo de reembolso é de 30 dias. A loja abre às 9h.",
		Messages: []Message{{Role: RoleUser, Content: "Qual o prazo de reembolso?"}}})
	if !strings.Contains(r.Text, "30 dias") {
		t.Fatalf("resposta = %q", r.Text)
	}
}

func TestMockEmbedderSimilarity(t *testing.T) {
	e := &MockEmbedder{Dim: 512}
	v, _ := e.Embed(context.Background(), []string{"política de reembolso de produtos", "reembolso do produto", "previsão do tempo amanhã"})
	if Cosine(v[0], v[1]) <= Cosine(v[0], v[2]) {
		t.Fatalf("textos parecidos deveriam ser mais próximos: %f vs %f", Cosine(v[0], v[1]), Cosine(v[0], v[2]))
	}
}

func TestNewUnknownProvider(t *testing.T) {
	if _, err := New(Config{Provider: "xyz"}); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestToolCallFromText(t *testing.T) {
	tc, ok := ToolCallFromText("```json\n{\"name\": \"get_weather\", \"arguments\": {\"city\": \"Natal\"}}\n```", []Tool{weatherTool})
	if !ok || tc.Name != "get_weather" || tc.Args["city"] != "Natal" {
		t.Fatalf("tc=%+v ok=%v", tc, ok)
	}
	if _, ok := ToolCallFromText(`{"name": "rm_rf", "arguments": {}}`, []Tool{weatherTool}); ok {
		t.Fatal("não deve aceitar ferramenta não declarada")
	}
	if _, ok := ToolCallFromText("O clima está bom.", []Tool{weatherTool}); ok {
		t.Fatal("texto comum não é tool call")
	}
}
