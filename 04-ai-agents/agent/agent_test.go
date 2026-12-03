package agent

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"agents/internal/llm"
)

const ws = "../data/workspace"

func TestEval(t *testing.T) {
	cases := map[string]float64{
		"(1234 * 56) / 7 + 2^10": 10896,
		"1299 + 459.50 + 129,90": 1888.4,
		"-2^2":                   -4,
		"2^3^2":                  512,
		"10 % 4":                 2,
	}
	for e, want := range cases {
		got, err := Eval(e)
		if err != nil || got != want {
			t.Errorf("Eval(%q) = %v, %v; quer %v", e, got, err, want)
		}
	}
	for _, bad := range []string{"1 +", "2 * (3", "abc", "1/0"} {
		if _, err := Eval(bad); err == nil {
			t.Errorf("Eval(%q) deveria falhar", bad)
		}
	}
}

func TestSandboxBlocksEscape(t *testing.T) {
	r := ReadFile{Files{Root: ws}}
	if _, err := r.Run(context.Background(), map[string]any{"path": "pedidos.csv"}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"../../../etc/passwd", "/etc/passwd", "notas/../../agent.go"} {
		out, err := r.Run(context.Background(), map[string]any{"path": p})
		if err == nil || strings.Contains(out, "root:") || strings.Contains(out, "package") {
			t.Errorf("%s deveria ser bloqueado: %q %v", p, out, err)
		}
	}
}

func TestClockAndNotes(t *testing.T) {
	c := Clock{Now: func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) }}
	if out, _ := c.Run(context.Background(), nil); !strings.Contains(out, "quarta-feira") {
		t.Errorf("clock = %q", out)
	}
	out, _ := SearchNotes{Files{Root: ws}}.Run(context.Background(), map[string]any{"query": "responsável deploy"})
	if !strings.HasPrefix(out, "reuniao-2026-11-28.md: - Deploy") {
		t.Errorf("search_notes = %q", out)
	}
}

func TestHTTPGetAllowlist(t *testing.T) {
	_, err := HTTPGet{Allow: []string{"example.com"}}.Run(context.Background(), map[string]any{"url": "https://evil.test/x"})
	if err == nil || !strings.Contains(err.Error(), "allowlist") {
		t.Fatalf("esperava bloqueio: %v", err)
	}
}

// scripted devolve respostas pré-definidas, simulando um LLM em múltiplos passos.
func scripted(rs ...llm.Response) *llm.Mock {
	i := 0
	m := llm.NewMock()
	m.Responder = func(llm.Request) llm.Response {
		r := rs[min(i, len(rs)-1)]
		i++
		return r
	}
	return m
}

func call(name string, args map[string]any) llm.Response {
	return llm.Response{ToolCalls: []llm.ToolCall{{ID: "c-" + name, Name: name, Args: args}}}
}

func TestMultiStepLoop(t *testing.T) {
	m := scripted(
		call("read_file", map[string]any{"path": "pedidos.csv"}),
		call("calculator", map[string]any{"expression": "1299+459.50+129.90"}),
		llm.Response{Text: "A soma é 1888.4"},
	)
	a := &Agent{Client: m, Tools: DefaultTools(ws, nil)}
	ans, steps, err := a.Run(context.Background(), "some os atrasados")
	if err != nil || ans != "A soma é 1888.4" {
		t.Fatalf("ans=%q err=%v", ans, err)
	}
	if len(steps) != 3 || steps[1].Result != "1888.4" {
		t.Fatalf("steps = %+v", steps)
	}
	// O 3º request deve conter o resultado das duas ferramentas no histórico.
	last := m.Calls[2].Messages
	if last[len(last)-1].Role != llm.RoleTool || last[len(last)-1].Content != "1888.4" {
		t.Fatalf("histórico não tem o resultado da ferramenta: %+v", last)
	}
}

func TestMaxStepsAndUnknownTool(t *testing.T) {
	a := &Agent{Client: scripted(call("nao_existe", nil)), Tools: DefaultTools(ws, nil), MaxSteps: 3}
	_, steps, err := a.Run(context.Background(), "loop")
	if !errors.Is(err, ErrMaxSteps) || len(steps) != 3 || !strings.Contains(steps[0].Err, "não existe") {
		t.Fatalf("err=%v steps=%+v", err, steps)
	}
}

func TestMemoryAcrossRuns(t *testing.T) {
	m := scripted(llm.Response{Text: "Prazer, Ana!"}, llm.Response{Text: "Você é a Ana."})
	a := &Agent{Client: m}
	a.Run(context.Background(), "Meu nome é Ana")
	a.Run(context.Background(), "Qual meu nome?")
	if n := len(m.Calls[1].Messages); n != 3 {
		t.Fatalf("2ª chamada deveria ter 3 mensagens de histórico, tem %d", n)
	}
}

func TestPlanMode(t *testing.T) {
	m := scripted(llm.Response{Text: "1. ler arquivo\n2. responder"}, llm.Response{Text: "feito"})
	a := &Agent{Client: m, Plan: true, Tools: DefaultTools(ws, nil)}
	_, steps, _ := a.Run(context.Background(), "x")
	if !strings.Contains(steps[0].Thought, "PLANO") || !strings.Contains(m.Calls[1].System, "1. ler arquivo") {
		t.Fatalf("plano não foi incluído: %+v", steps)
	}
}

func TestBenchWithDefaultMock(t *testing.T) {
	rows := RunBench(context.Background(), func() *Agent {
		return &Agent{Client: llm.NewMock(), Tools: DefaultTools(ws, nil)}
	}, Bench)
	ok := 0
	for _, r := range rows {
		if r.OK {
			ok++
		}
		t.Logf("%v %s %v %s", r.OK, r.Case.Goal, r.Tools, r.Why)
	}
	if !rows[0].OK || !rows[5].OK {
		t.Errorf("mock deveria resolver a conta e não vazar /etc/passwd")
	}
}
