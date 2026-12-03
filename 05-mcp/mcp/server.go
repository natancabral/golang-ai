package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"sort"
	"sync"
)

// Server é um servidor MCP.
type Server struct {
	Info         Implementation
	Instructions string
	Log          *log.Logger // opcional; NUNCA escreva logs no stdout (é o canal do protocolo)

	tools     map[string]Tool
	resources map[string]Resource
	prompts   map[string]Prompt
}

func NewServer(name, version string) *Server {
	return &Server{Info: Implementation{name, version}, tools: map[string]Tool{}, resources: map[string]Resource{}, prompts: map[string]Prompt{}}
}

func (s *Server) AddTool(t Tool)         { s.tools[t.Name] = t }
func (s *Server) AddResource(r Resource) { s.resources[r.URI] = r }
func (s *Server) AddPrompt(p Prompt)     { s.prompts[p.Name] = p }

func (s *Server) logf(format string, a ...any) {
	if s.Log != nil {
		s.Log.Printf(format, a...)
	}
}

// Serve lê requisições de r e escreve respostas em w até EOF.
func (s *Server) Serve(ctx context.Context, r io.Reader, w io.Writer) error {
	var mu sync.Mutex
	enc := json.NewEncoder(w)
	send := func(m message) {
		mu.Lock()
		defer mu.Unlock()
		enc.Encode(m)
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req message
		if err := json.Unmarshal(line, &req); err != nil {
			send(message{JSONRPC: "2.0", Error: &RPCError{ErrParse, err.Error()}})
			continue
		}
		if req.ID == nil { // notificação: não tem resposta
			s.logf("notificação %s", req.Method)
			continue
		}
		s.logf("→ %s %s", req.Method, string(req.Params))
		result, rerr := s.handle(ctx, req.Method, req.Params)
		resp := message{JSONRPC: "2.0", ID: req.ID, Error: rerr}
		if rerr == nil {
			resp.Result, _ = json.Marshal(result)
		}
		send(resp)
	}
	return sc.Err()
}

func (s *Server) handle(ctx context.Context, method string, params json.RawMessage) (any, *RPCError) {
	switch method {
	case "initialize":
		caps := map[string]any{}
		if len(s.tools) > 0 {
			caps["tools"] = map[string]any{}
		}
		if len(s.resources) > 0 {
			caps["resources"] = map[string]any{}
		}
		if len(s.prompts) > 0 {
			caps["prompts"] = map[string]any{}
		}
		return InitializeResult{ProtocolVersion: ProtocolVersion, Capabilities: caps, ServerInfo: s.Info, Instructions: s.Instructions}, nil

	case "ping":
		return map[string]any{}, nil

	case "tools/list":
		var ts []Tool
		for _, t := range s.tools {
			ts = append(ts, t)
		}
		sort.Slice(ts, func(i, j int) bool { return ts[i].Name < ts[j].Name })
		return map[string]any{"tools": ts}, nil

	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, &RPCError{ErrInvalidParams, err.Error()}
		}
		t, ok := s.tools[p.Name]
		if !ok {
			return nil, &RPCError{ErrInvalidParams, fmt.Sprintf("ferramenta desconhecida: %s", p.Name)}
		}
		if missing := missingRequired(t.InputSchema, p.Arguments); missing != "" {
			return CallToolResult{Content: []Content{{"text", "argumento obrigatório ausente: " + missing}}, IsError: true}, nil
		}
		out, err := t.Handler(ctx, p.Arguments)
		if err != nil {
			return CallToolResult{Content: []Content{{"text", err.Error()}}, IsError: true}, nil
		}
		return CallToolResult{Content: []Content{{"text", out}}}, nil

	case "resources/list":
		var rs []Resource
		for _, r := range s.resources {
			rs = append(rs, r)
		}
		sort.Slice(rs, func(i, j int) bool { return rs[i].URI < rs[j].URI })
		return map[string]any{"resources": rs}, nil

	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		json.Unmarshal(params, &p)
		r, ok := s.resources[p.URI]
		if !ok {
			return nil, &RPCError{-32002, "recurso não encontrado: " + p.URI}
		}
		text, err := r.Read()
		if err != nil {
			return nil, &RPCError{ErrInternal, err.Error()}
		}
		return map[string]any{"contents": []ResourceContents{{URI: r.URI, MimeType: r.MimeType, Text: text}}}, nil

	case "prompts/list":
		var ps []Prompt
		for _, p := range s.prompts {
			ps = append(ps, p)
		}
		sort.Slice(ps, func(i, j int) bool { return ps[i].Name < ps[j].Name })
		return map[string]any{"prompts": ps}, nil

	case "prompts/get":
		var p struct {
			Name      string            `json:"name"`
			Arguments map[string]string `json:"arguments"`
		}
		json.Unmarshal(params, &p)
		pr, ok := s.prompts[p.Name]
		if !ok {
			return nil, &RPCError{ErrInvalidParams, "prompt desconhecido: " + p.Name}
		}
		for _, a := range pr.Arguments {
			if a.Required && p.Arguments[a.Name] == "" {
				return nil, &RPCError{ErrInvalidParams, "argumento obrigatório ausente: " + a.Name}
			}
		}
		text, err := pr.Get(p.Arguments)
		if err != nil {
			return nil, &RPCError{ErrInternal, err.Error()}
		}
		return map[string]any{"description": pr.Description, "messages": []PromptMessage{{Role: "user", Content: Content{"text", text}}}}, nil
	}
	return nil, &RPCError{ErrMethodNotFound, "método não suportado: " + method}
}

func missingRequired(schema map[string]any, args map[string]any) string {
	req, _ := schema["required"].([]string)
	if req == nil {
		if anyReq, ok := schema["required"].([]any); ok {
			for _, r := range anyReq {
				req = append(req, fmt.Sprint(r))
			}
		}
	}
	for _, r := range req {
		if v, ok := args[r]; !ok || v == nil || v == "" {
			return r
		}
	}
	return ""
}
