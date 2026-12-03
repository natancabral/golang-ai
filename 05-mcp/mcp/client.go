package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"sync"
)

// Client é um cliente MCP (lado do "host", ex.: um app de chat ou IDE).
type Client struct {
	w   io.Writer
	enc *json.Encoder

	mu      sync.Mutex
	nextID  int
	pending map[string]chan message
	closed  chan struct{}
	err     error

	Server InitializeResult
	cmd    *exec.Cmd
}

// NewClient conecta a um servidor através de r (respostas) e w (requisições).
func NewClient(r io.Reader, w io.Writer) *Client {
	c := &Client{w: w, enc: json.NewEncoder(w), pending: map[string]chan message{}, closed: make(chan struct{})}
	go c.readLoop(r)
	return c
}

// NewStdioClient inicia o processo do servidor e conversa via stdin/stdout.
func NewStdioClient(cmd *exec.Cmd) (*Client, error) {
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := NewClient(out, in)
	c.cmd = cmd
	return c, nil
}

// Close encerra o processo do servidor, se houver.
func (c *Client) Close() error {
	if cl, ok := c.w.(io.Closer); ok {
		cl.Close()
	}
	if c.cmd != nil {
		return c.cmd.Wait()
	}
	return nil
}

func (c *Client) readLoop(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var m message
		if json.Unmarshal(sc.Bytes(), &m) != nil || m.ID == nil {
			continue // ignoramos notificações do servidor nesta implementação
		}
		c.mu.Lock()
		ch := c.pending[string(*m.ID)]
		delete(c.pending, string(*m.ID))
		c.mu.Unlock()
		if ch != nil {
			ch <- m
		}
	}
	c.mu.Lock()
	c.err = fmt.Errorf("conexão com o servidor MCP encerrada")
	c.mu.Unlock()
	close(c.closed)
}

// call envia uma requisição e espera a resposta.
func (c *Client) call(ctx context.Context, method string, params, out any) error {
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return c.err
	}
	c.nextID++
	id := json.RawMessage(strconv.Itoa(c.nextID))
	ch := make(chan message, 1)
	c.pending[string(id)] = ch
	p, _ := json.Marshal(params)
	err := c.enc.Encode(message{JSONRPC: "2.0", ID: &id, Method: method, Params: p})
	c.mu.Unlock()
	if err != nil {
		return err
	}
	select {
	case m := <-ch:
		if m.Error != nil {
			return m.Error
		}
		if out != nil {
			return json.Unmarshal(m.Result, out)
		}
		return nil
	case <-c.closed:
		return c.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Client) notify(method string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.enc.Encode(message{JSONRPC: "2.0", Method: method})
}

// Initialize faz o handshake obrigatório.
func (c *Client) Initialize(ctx context.Context, info Implementation) (InitializeResult, error) {
	err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": ProtocolVersion, "capabilities": map[string]any{}, "clientInfo": info,
	}, &c.Server)
	if err != nil {
		return c.Server, err
	}
	return c.Server, c.notify("notifications/initialized")
}

func (c *Client) Ping(ctx context.Context) error { return c.call(ctx, "ping", nil, nil) }

func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	var r struct{ Tools []Tool }
	err := c.call(ctx, "tools/list", map[string]any{}, &r)
	return r.Tools, err
}

func (c *Client) CallTool(ctx context.Context, name string, args map[string]any) (CallToolResult, error) {
	var r CallToolResult
	err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args}, &r)
	return r, err
}

func (c *Client) ListResources(ctx context.Context) ([]Resource, error) {
	var r struct{ Resources []Resource }
	err := c.call(ctx, "resources/list", map[string]any{}, &r)
	return r.Resources, err
}

func (c *Client) ReadResource(ctx context.Context, uri string) (string, error) {
	var r struct{ Contents []ResourceContents }
	if err := c.call(ctx, "resources/read", map[string]any{"uri": uri}, &r); err != nil {
		return "", err
	}
	if len(r.Contents) == 0 {
		return "", nil
	}
	return r.Contents[0].Text, nil
}

func (c *Client) ListPrompts(ctx context.Context) ([]Prompt, error) {
	var r struct{ Prompts []Prompt }
	err := c.call(ctx, "prompts/list", map[string]any{}, &r)
	return r.Prompts, err
}

func (c *Client) GetPrompt(ctx context.Context, name string, args map[string]string) (string, error) {
	var r struct{ Messages []PromptMessage }
	if err := c.call(ctx, "prompts/get", map[string]any{"name": name, "arguments": args}, &r); err != nil {
		return "", err
	}
	s := ""
	for _, m := range r.Messages {
		s += m.Content.Text
	}
	return s, nil
}

// Raw envia um método arbitrário (útil para testar erros).
func (c *Client) Raw(ctx context.Context, method string, params any) (json.RawMessage, error) {
	var out json.RawMessage
	err := c.call(ctx, method, params, &out)
	return out, err
}
