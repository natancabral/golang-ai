// Package agent implementa um agente de IA: um loop em que o LLM planeja,
// escolhe ferramentas, observa os resultados e decide o próximo passo até
// chegar a uma resposta final (padrão ReAct com tool use nativo).
package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"agents/internal/llm"
)

// ErrMaxSteps indica que o agente não terminou dentro do limite de passos.
var ErrMaxSteps = errors.New("limite de passos atingido")

// Step é um registro do que aconteceu em cada iteração (trace).
type Step struct {
	N        int
	Thought  string // texto que o modelo escreveu junto da chamada
	Tool     string
	Args     map[string]any
	Result   string
	Err      string
	Final    string
	Duration time.Duration
}

func (s Step) String() string {
	switch {
	case s.Final != "":
		return fmt.Sprintf("[%d] ✅ resposta final (%s)", s.N, s.Duration.Round(time.Millisecond))
	case s.Err != "":
		return fmt.Sprintf("[%d] 🔧 %s(%s) → ⚠️ %s", s.N, s.Tool, llmArgs(s.Args), s.Err)
	default:
		return fmt.Sprintf("[%d] 🔧 %s(%s) → %s", s.N, s.Tool, llmArgs(s.Args), oneLine(s.Result, 120))
	}
}

// Agent junta modelo, ferramentas e memória.
type Agent struct {
	Client   llm.Client
	Tools    []Tool
	MaxSteps int
	Plan     bool // pede um plano antes de agir
	System   string
	OnStep   func(Step)

	Memory []llm.Message // histórico entre chamadas de Run (conversa)
}

const DefaultSystem = `Você é um agente autônomo que resolve tarefas usando ferramentas.
Regras:
- Use as ferramentas sempre que precisar de dados (arquivos, notas, data/hora) ou fazer contas — nunca invente valores.
- Faça uma ação por vez e observe o resultado antes de continuar.
- Se uma ferramenta falhar, leia a mensagem de erro, corrija os argumentos e tente de novo.
- Para contas com dados de arquivos: primeiro leia o arquivo, depois passe os números para a calculadora.
- Quando terminar, responda em português de forma curta e direta.`

func (a *Agent) tool(name string) Tool {
	for _, t := range a.Tools {
		if t.Def().Name == name {
			return t
		}
	}
	return nil
}

// Run executa o loop do agente para um objetivo e devolve a resposta final.
func (a *Agent) Run(ctx context.Context, goal string) (string, []Step, error) {
	maxSteps := a.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 8
	}
	system := a.System
	if system == "" {
		system = DefaultSystem
	}
	var defs []llm.Tool
	for _, t := range a.Tools {
		defs = append(defs, t.Def())
	}

	var steps []Step
	emit := func(s Step) {
		steps = append(steps, s)
		if a.OnStep != nil {
			a.OnStep(s)
		}
	}

	msgs := append([]llm.Message(nil), a.Memory...)
	msgs = append(msgs, llm.Message{Role: llm.RoleUser, Content: goal})

	if a.Plan {
		var names []string
		for _, d := range defs {
			names = append(names, d.Name+": "+d.Description)
		}
		r, err := a.Client.Chat(ctx, llm.Request{System: system, Messages: append(append([]llm.Message(nil), msgs...),
			llm.Message{Role: llm.RoleUser, Content: "Antes de agir, escreva um plano numerado curto (máx. 5 passos) usando estas ferramentas:\n" + strings.Join(names, "\n")})})
		if err != nil {
			return "", steps, err
		}
		emit(Step{N: 0, Thought: "PLANO:\n" + r.Text})
		system += "\n\nSeu plano:\n" + r.Text
	}

	for n := 1; n <= maxSteps; n++ {
		start := time.Now()
		r, err := a.Client.Chat(ctx, llm.Request{System: system, Messages: msgs, Tools: defs})
		if err != nil {
			return "", steps, err
		}
		if len(r.ToolCalls) == 0 {
			emit(Step{N: n, Final: r.Text, Duration: time.Since(start)})
			a.Memory = append(msgs, llm.Message{Role: llm.RoleAssistant, Content: r.Text})
			return r.Text, steps, nil
		}
		msgs = append(msgs, llm.Message{Role: llm.RoleAssistant, Content: r.Text, ToolCalls: r.ToolCalls})
		for _, tc := range r.ToolCalls {
			s := Step{N: n, Thought: r.Text, Tool: tc.Name, Args: tc.Args}
			var out string
			if t := a.tool(tc.Name); t == nil {
				err = fmt.Errorf("ferramenta %q não existe", tc.Name)
			} else {
				out, err = t.Run(ctx, tc.Args)
			}
			if err != nil {
				s.Err = err.Error()
				out = "ERRO: " + err.Error()
			} else {
				s.Result = out
			}
			s.Duration = time.Since(start)
			emit(s)
			msgs = append(msgs, llm.Message{Role: llm.RoleTool, ToolCallID: tc.ID, Name: tc.Name, Content: out})
		}
	}
	return "", steps, fmt.Errorf("%w (%d)", ErrMaxSteps, maxSteps)
}

func llmArgs(m map[string]any) string {
	var parts []string
	for k, v := range m {
		parts = append(parts, fmt.Sprintf("%s=%q", k, fmt.Sprint(v)))
	}
	return strings.Join(parts, ", ")
}

func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
