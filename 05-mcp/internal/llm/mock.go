package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Mock é um LLM determinístico e offline. Sem Responder ele usa heurísticas
// simples (escolha de ferramenta por palavras-chave, resposta pela frase do
// contexto mais parecida com a pergunta) — suficiente para testes e demos.
type Mock struct {
	Responder func(Request) Response

	mu    sync.Mutex
	Calls []Request
}

func NewMock() *Mock { return &Mock{} }

func (m *Mock) Name() string { return "mock" }

func (m *Mock) Chat(ctx context.Context, req Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	m.mu.Lock()
	m.Calls = append(m.Calls, req)
	m.mu.Unlock()
	start := time.Now()
	var r Response
	if m.Responder != nil {
		r = m.Responder(req)
	} else {
		r = DefaultMockResponse(req)
	}
	r.Model, r.Latency = "mock", time.Since(start)
	if r.Usage.InputTokens == 0 {
		r.Usage = Usage{InputTokens: countTokens(req), OutputTokens: len(Tokenize(r.Text))}
	}
	return r, nil
}

// DefaultMockResponse implementa o comportamento padrão do Mock.
func DefaultMockResponse(req Request) Response {
	if len(req.Messages) == 0 {
		return Response{Text: "[mock] sem mensagens"}
	}
	last := req.Messages[len(req.Messages)-1]

	// Depois de executar ferramentas: resume os resultados.
	if last.Role == RoleTool {
		var parts []string
		for i := len(req.Messages) - 1; i >= 0 && req.Messages[i].Role == RoleTool; i-- {
			parts = append([]string{req.Messages[i].Content}, parts...)
		}
		return Response{Text: "[mock] Resultado das ferramentas: " + strings.Join(parts, " | ")}
	}

	// Com ferramentas disponíveis: escolhe a mais parecida com o pedido.
	if len(req.Tools) > 0 && last.Role == RoleUser {
		if t, ok := pickTool(last.Content, req.Tools); ok {
			return Response{ToolCalls: []ToolCall{{ID: "call_mock_1", Name: t.Name, Args: guessArgs(last.Content, t)}}}
		}
	}

	answer := bestSentence(req)
	if req.JSON {
		b, _ := json.Marshal(map[string]string{"answer": answer})
		return Response{Text: string(b)}
	}
	return Response{Text: "[mock] " + answer}
}

// bestSentence devolve a frase do contexto (system + mensagens) com maior
// sobreposição de palavras com a pergunta (última linha não vazia do usuário).
func bestSentence(req Request) string {
	last := req.Messages[len(req.Messages)-1].Content
	lines := strings.Split(strings.TrimSpace(last), "\n")
	question := lines[len(lines)-1]
	q := set(Tokenize(question))

	ctxText := req.System + "\n" + strings.Join(lines[:len(lines)-1], "\n")
	for _, m := range req.Messages[:len(req.Messages)-1] {
		ctxText += "\n" + m.Content
	}
	best, bestScore := "", 0.0
	for _, s := range splitSentences(ctxText) {
		toks := Tokenize(s)
		seen := map[string]bool{}
		for _, w := range toks {
			if q[w] {
				seen[w] = true
			}
		}
		// palavras distintas em comum, penalizando frases longas
		score := float64(len(seen)) / math.Sqrt(float64(len(toks)+1))
		if score > bestScore {
			best, bestScore = s, score
		}
	}
	if best == "" {
		return "Não tenho informação suficiente para responder: " + question
	}
	return best
}

var sentenceSplit = regexp.MustCompile(`(?m)[.!?]\s+|\n+`)

func splitSentences(s string) []string {
	var out []string
	for _, p := range sentenceSplit.Split(s, -1) {
		if p = strings.TrimSpace(p); len(p) > 3 {
			out = append(out, p)
		}
	}
	return out
}

func pickTool(text string, tools []Tool) (Tool, bool) {
	q := set(Tokenize(text))
	type scored struct {
		t Tool
		s int
	}
	var ss []scored
	for i, t := range tools {
		s := 0
		for _, w := range Tokenize(strings.ReplaceAll(t.Name, "_", " ") + " " + t.Description) {
			if q[w] {
				s++
			}
		}
		ss = append(ss, scored{tools[i], s})
	}
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].s > ss[j].s })
	return ss[0].t, ss[0].s > 0
}

var (
	reNumber = regexp.MustCompile(`-?\d+(?:[.,]\d+)?`)
	reID     = regexp.MustCompile(`\b[A-Za-z]{2,}-?\d+\b|#?\b\d{3,}\b`)
	reExpr   = regexp.MustCompile(`[\d.()+\-*/^ %]{3,}`)
)

// guessArgs preenche argumentos a partir do texto usando o JSON Schema da ferramenta.
func guessArgs(text string, t Tool) map[string]any {
	args := map[string]any{}
	props, _ := t.Parameters["properties"].(map[string]any)
	for name, raw := range props {
		p, _ := raw.(map[string]any)
		typ, _ := p["type"].(string)
		lname := strings.ToLower(name)
		switch {
		case typ == "number" || typ == "integer":
			if n := reNumber.FindString(text); n != "" {
				var f float64
				fmt.Sscanf(strings.ReplaceAll(n, ",", "."), "%g", &f)
				args[name] = f
			}
		case p["enum"] != nil:
			enum, _ := p["enum"].([]any)
			low := strings.ToLower(text)
			for _, e := range enum {
				if s := fmt.Sprint(e); strings.Contains(low, strings.ToLower(s)) {
					args[name] = s
					break
				}
			}
			if args[name] == nil && len(enum) > 0 {
				args[name] = fmt.Sprint(enum[0])
			}
		case strings.Contains(lname, "id") || strings.Contains(lname, "code"):
			if id := reID.FindString(text); id != "" {
				args[name] = strings.TrimPrefix(strings.ToUpper(id), "#")
			}
		case strings.Contains(lname, "expr"):
			if e := strings.TrimSpace(reExpr.FindString(text)); e != "" {
				args[name] = e
			}
		default:
			args[name] = text
		}
	}
	return args
}

func countTokens(req Request) int {
	n := len(Tokenize(req.System))
	for _, m := range req.Messages {
		n += len(Tokenize(m.Content))
	}
	return n
}

func set(ws []string) map[string]bool {
	m := map[string]bool{}
	for _, w := range ws {
		m[w] = true
	}
	return m
}
