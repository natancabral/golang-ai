package agent

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"agents/internal/llm"
)

// Tool é uma ação que o agente pode executar no mundo.
type Tool interface {
	Def() llm.Tool
	Run(ctx context.Context, args map[string]any) (string, error)
}

func obj(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required}
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

func argString(args map[string]any, k string) string {
	if v, ok := args[k]; ok && v != nil {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}

// ---------------------------------------------------------------- calculadora

// Calculator avalia expressões aritméticas (+ - * / ^ % e parênteses).
type Calculator struct{}

func (Calculator) Def() llm.Tool {
	return llm.Tool{Name: "calculator", Description: "Calcula quanto é uma expressão matemática (contas, somas, porcentagens). Ex.: (2+3)*4^2/5",
		Parameters: obj(map[string]any{"expression": str("expressão aritmética com números, + - * / ^ % e parênteses")}, "expression")}
}

func (Calculator) Run(_ context.Context, args map[string]any) (string, error) {
	v, err := Eval(argString(args, "expression"))
	if err != nil {
		return "", fmt.Errorf("%v. A calculadora aceita só números e operadores (+ - * / ^ %% parênteses), ex.: 1299+459.50+129.90", err)
	}
	return strconv.FormatFloat(v, 'f', -1, 64), nil
}

// Eval é um parser descendente recursivo simples.
func Eval(expr string) (float64, error) {
	p := &parser{s: strings.ReplaceAll(expr, ",", ".")}
	v := p.expr()
	p.skip()
	if p.err == nil && p.i < len(p.s) {
		p.err = fmt.Errorf("caractere inesperado %q na posição %d", p.s[p.i], p.i)
	}
	if p.err == nil && (math.IsInf(v, 0) || math.IsNaN(v)) {
		p.err = fmt.Errorf("resultado inválido (divisão por zero?)")
	}
	return math.Round(v*1e9) / 1e9, p.err
}

type parser struct {
	s   string
	i   int
	err error
}

func (p *parser) skip() {
	for p.i < len(p.s) && p.s[p.i] == ' ' {
		p.i++
	}
}

func (p *parser) peek() byte {
	p.skip()
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

func (p *parser) expr() float64 {
	v := p.term()
	for {
		switch p.peek() {
		case '+':
			p.i++
			v += p.term()
		case '-':
			p.i++
			v -= p.term()
		default:
			return v
		}
	}
}

func (p *parser) term() float64 {
	v := p.power()
	for {
		switch p.peek() {
		case '*', 'x':
			p.i++
			v *= p.power()
		case '/':
			p.i++
			v /= p.power()
		case '%':
			p.i++
			v = math.Mod(v, p.power())
		default:
			return v
		}
	}
}

func (p *parser) power() float64 {
	v := p.unary()
	if p.peek() == '^' {
		p.i++
		return math.Pow(v, p.power())
	}
	return v
}

func (p *parser) unary() float64 {
	switch p.peek() {
	case '-':
		p.i++
		return -p.power() // -2^2 = -(2^2)
	case '+':
		p.i++
		return p.power()
	case '(':
		p.i++
		v := p.expr()
		if p.peek() != ')' {
			p.fail("faltou ')'")
		}
		p.i++
		return v
	}
	start := p.i
	for p.i < len(p.s) && (unicode.IsDigit(rune(p.s[p.i])) || p.s[p.i] == '.') {
		p.i++
	}
	f, err := strconv.ParseFloat(p.s[start:p.i], 64)
	if err != nil {
		p.fail(fmt.Sprintf("número esperado na posição %d", start))
	}
	return f
}

func (p *parser) fail(msg string) {
	if p.err == nil {
		p.err = fmt.Errorf("%s", msg)
	}
	p.i = len(p.s)
}

// ---------------------------------------------------------------- relógio

// Clock informa data e hora (Now pode ser trocado em testes).
type Clock struct{ Now func() time.Time }

func (Clock) Def() llm.Tool {
	return llm.Tool{Name: "clock", Description: "Informa a data, o dia da semana e a hora atuais",
		Parameters: obj(map[string]any{"timezone": str("fuso IANA, ex.: America/Sao_Paulo")})}
}

var weekdays = []string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}

func (c Clock) Run(_ context.Context, args map[string]any) (string, error) {
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	t := now()
	if tz := argString(args, "timezone"); tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			t = t.In(loc)
		}
	}
	return fmt.Sprintf("%s, %s (%s)", t.Format("2006-01-02 15:04"), weekdays[t.Weekday()], t.Location()), nil
}

// ---------------------------------------------------------------- arquivos

// Files dá acesso somente-leitura a uma pasta (sandbox).
type Files struct{ Root string }

// resolve impede sair da sandbox com "../" ou caminhos absolutos.
func (f Files) resolve(p string) (string, error) {
	root, err := filepath.Abs(f.Root)
	if err != nil {
		return "", err
	}
	full := filepath.Join(root, filepath.Clean("/"+p))
	if full != root && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("acesso negado fora da sandbox: %s", p)
	}
	if rel, _ := filepath.Rel(root, filepath.Join(root, p)); strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("acesso negado fora da sandbox: %s", p)
	}
	return full, nil
}

// ReadFile lê um arquivo da sandbox.
type ReadFile struct{ Files }

func (ReadFile) Def() llm.Tool {
	return llm.Tool{Name: "read_file", Description: "Lê o conteúdo de um arquivo do workspace (csv, md, txt)",
		Parameters: obj(map[string]any{"path": str("caminho relativo ao workspace, ex.: pedidos.csv")}, "path")}
}

func (r ReadFile) Run(_ context.Context, args map[string]any) (string, error) {
	p, err := r.resolve(argString(args, "path"))
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("não consegui ler %s", argString(args, "path"))
	}
	if len(b) > 8000 {
		b = append(b[:8000], "\n...(truncado)"...)
	}
	return string(b), nil
}

// ListFiles lista os arquivos da sandbox.
type ListFiles struct{ Files }

func (ListFiles) Def() llm.Tool {
	return llm.Tool{Name: "list_files", Description: "Lista os arquivos disponíveis no workspace", Parameters: obj(map[string]any{})}
}

func (l ListFiles) Run(context.Context, map[string]any) (string, error) {
	var out []string
	err := filepath.WalkDir(l.Root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(l.Root, p)
			out = append(out, rel)
		}
		return err
	})
	sort.Strings(out)
	return strings.Join(out, "\n"), err
}

// SearchNotes busca linhas nas notas que contêm palavras da consulta.
type SearchNotes struct{ Files }

func (SearchNotes) Def() llm.Tool {
	return llm.Tool{Name: "search_notes", Description: "Busca nas notas e atas de reunião por palavras-chave (responsável, prazos, decisões)",
		Parameters: obj(map[string]any{"query": str("palavras-chave da busca")}, "query")}
}

func (s SearchNotes) Run(ctx context.Context, args map[string]any) (string, error) {
	q := llm.Tokenize(argString(args, "query"))
	type hit struct {
		line  string
		score int
	}
	var hits []hit
	filepath.WalkDir(s.Root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".md" {
			return nil
		}
		b, _ := os.ReadFile(p)
		for _, line := range strings.Split(string(b), "\n") {
			words := map[string]bool{}
			for _, w := range llm.Tokenize(line) {
				words[w] = true
			}
			score := 0
			for _, w := range q {
				if words[w] {
					score++
				}
			}
			if score > 0 {
				hits = append(hits, hit{filepath.Base(p) + ": " + strings.TrimSpace(line), score})
			}
		}
		return nil
	})
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	var out []string
	for i, h := range hits {
		if i == 5 {
			break
		}
		out = append(out, h.line)
	}
	if len(out) == 0 {
		return "nenhuma nota encontrada", nil
	}
	return strings.Join(out, "\n"), nil
}

// ---------------------------------------------------------------- web

// HTTPGet baixa uma página, só de hosts permitidos.
type HTTPGet struct{ Allow []string }

func (HTTPGet) Def() llm.Tool {
	return llm.Tool{Name: "http_get", Description: "Faz uma requisição HTTP GET a uma URL da web (apenas domínios permitidos)",
		Parameters: obj(map[string]any{"url": str("URL completa https://...")}, "url")}
}

func (h HTTPGet) Run(ctx context.Context, args map[string]any) (string, error) {
	u, err := url.Parse(argString(args, "url"))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", fmt.Errorf("URL inválida")
	}
	allowed := false
	for _, a := range h.Allow {
		if u.Hostname() == a || strings.HasSuffix(u.Hostname(), "."+a) {
			allowed = true
		}
	}
	if !allowed {
		return "", fmt.Errorf("domínio %s não está na allowlist %v", u.Hostname(), h.Allow)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	cl := &http.Client{Timeout: 15 * time.Second}
	resp, err := cl.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4000))
	return fmt.Sprintf("HTTP %d\n%s", resp.StatusCode, b), nil
}

// DefaultTools monta o conjunto padrão de ferramentas sobre um workspace.
func DefaultTools(workspace string, allow []string) []Tool {
	f := Files{Root: workspace}
	return []Tool{Calculator{}, Clock{}, ReadFile{f}, ListFiles{f}, SearchNotes{f}, HTTPGet{Allow: allow}}
}
