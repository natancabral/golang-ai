package host

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"mcp/internal/llm"
	"mcp/mcp"
	"mcp/novatech"
)

// connect liga cliente e servidor por pipes em memória (sem subprocesso).
func connect(t *testing.T) *mcp.Client {
	t.Helper()
	s, err := novatech.New("../data")
	if err != nil {
		t.Fatal(err)
	}
	cr, sw := io.Pipe() // servidor -> cliente
	sr, cw := io.Pipe() // cliente -> servidor
	go s.Serve(context.Background(), sr, sw)
	c := mcp.NewClient(cr, cw)
	t.Cleanup(func() { cw.Close(); sw.Close() })
	if _, err := c.Initialize(context.Background(), mcp.Implementation{Name: "test", Version: "0"}); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHandshakeAndCapabilities(t *testing.T) {
	c := connect(t)
	if c.Server.ServerInfo.Name != "novatech-mcp" || c.Server.ProtocolVersion != mcp.ProtocolVersion {
		t.Fatalf("initialize = %+v", c.Server)
	}
	for _, cap := range []string{"tools", "resources", "prompts"} {
		if _, ok := c.Server.Capabilities[cap]; !ok {
			t.Errorf("faltou capability %s", cap)
		}
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestToolsListAndCall(t *testing.T) {
	ctx := context.Background()
	c := connect(t)
	ts, err := c.ListTools(ctx)
	if err != nil || len(ts) != 3 || ts[0].Name != "get_order_status" {
		t.Fatalf("tools = %+v, %v", ts, err)
	}
	r, err := c.CallTool(ctx, "get_order_status", map[string]any{"order_id": "nt-1002"})
	if err != nil || r.IsError || !strings.Contains(r.Text(), `"status":"atrasado"`) {
		t.Fatalf("call = %+v %v", r, err)
	}
	// erro de negócio volta como isError, não como erro de protocolo
	r, err = c.CallTool(ctx, "get_order_status", map[string]any{"order_id": "NT-9"})
	if err != nil || !r.IsError {
		t.Fatalf("esperava isError: %+v %v", r, err)
	}
	r, _ = c.CallTool(ctx, "get_order_status", map[string]any{})
	if !r.IsError || !strings.Contains(r.Text(), "order_id") {
		t.Fatalf("esperava erro de argumento obrigatório: %+v", r)
	}
	_, err = c.CallTool(ctx, "nao_existe", nil)
	var rpc *mcp.RPCError
	if !errors.As(err, &rpc) || rpc.Code != mcp.ErrInvalidParams {
		t.Fatalf("esperava erro -32602: %v", err)
	}
}

func TestResourcesAndPrompts(t *testing.T) {
	ctx := context.Background()
	c := connect(t)
	rs, _ := c.ListResources(ctx)
	if len(rs) != 2 {
		t.Fatalf("resources = %+v", rs)
	}
	text, err := c.ReadResource(ctx, "file:///politicas.txt")
	if err != nil || !strings.Contains(text, "21 dias") {
		t.Fatalf("read = %q %v", text, err)
	}
	p, err := c.GetPrompt(ctx, "resposta_cliente", map[string]string{"order_id": "NT-1002", "tom": "formal"})
	if err != nil || !strings.Contains(p, "NT-1002") || !strings.Contains(p, "formal") {
		t.Fatalf("prompt = %q %v", p, err)
	}
	if _, err := c.GetPrompt(ctx, "resposta_cliente", nil); err == nil {
		t.Fatal("esperava erro de argumento obrigatório")
	}
}

func TestUnknownMethod(t *testing.T) {
	_, err := connect(t).Raw(context.Background(), "foo/bar", nil)
	var rpc *mcp.RPCError
	if !errors.As(err, &rpc) || rpc.Code != mcp.ErrMethodNotFound {
		t.Fatalf("esperava -32601: %v", err)
	}
}

func TestAskUsesMCPTools(t *testing.T) {
	c := connect(t)
	var events []Event
	ans, err := Ask(context.Background(), llm.NewMock(), c, "Qual o status do pedido NT-1004?", 4, func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Tool != "get_order_status" || events[0].Args["order_id"] != "NT-1004" {
		t.Fatalf("eventos = %+v", events)
	}
	if !strings.Contains(ans, "Fábio") {
		t.Fatalf("resposta deveria usar o resultado do MCP: %q", ans)
	}
}
