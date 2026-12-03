package finetune

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	"finetuning/internal/llm"
)

// ClassifyLLM pede ao LLM a categoria do ticket. Com shots vazio é zero-shot;
// com exemplos vira few-shot (exemplos como turnos de conversa).
func ClassifyLLM(ctx context.Context, c llm.Client, text string, shots []Example) (string, error) {
	var sys strings.Builder
	sys.WriteString("Classifique o ticket de suporte em exatamente uma categoria. Responda só com o nome da categoria.\nCategorias:\n")
	for _, l := range Labels {
		fmt.Fprintf(&sys, "%s: %s\n", l, LabelDescriptions[l])
	}
	var msgs []llm.Message
	for _, s := range shots {
		msgs = append(msgs, llm.Message{Role: llm.RoleUser, Content: "Ticket: " + s.Text}, llm.Message{Role: llm.RoleAssistant, Content: s.Label})
	}
	msgs = append(msgs, llm.Message{Role: llm.RoleUser, Content: "Ticket: " + text})
	r, err := c.Chat(ctx, llm.Request{System: sys.String(), Messages: msgs, MaxTokens: 20})
	if err != nil {
		return "", err
	}
	return ParseLabel(r.Text), nil
}

// ParseLabel encontra a categoria mencionada primeiro na resposta do modelo.
func ParseLabel(s string) string {
	low := strings.Join(llm.Tokenize(s), " ")
	best, pos := "desconhecido", len(low)+1
	for _, l := range Labels {
		if i := strings.Index(low, l); i >= 0 && i < pos {
			best, pos = l, i
		}
	}
	return best
}

// Report traz acurácia e matriz de confusão.
type Report struct {
	Name      string
	Correct   int
	Total     int
	Confusion map[string]map[string]int // [real][previsto]
}

func NewReport(name string) *Report {
	return &Report{Name: name, Confusion: map[string]map[string]int{}}
}

func (r *Report) Add(gold, pred string) {
	r.Total++
	if gold == pred {
		r.Correct++
	}
	if r.Confusion[gold] == nil {
		r.Confusion[gold] = map[string]int{}
	}
	r.Confusion[gold][pred]++
}

func (r *Report) Accuracy() float64 {
	if r.Total == 0 {
		return 0
	}
	return float64(r.Correct) / float64(r.Total)
}

// WriteConfusion imprime a matriz de confusão em Markdown.
func (r *Report) WriteConfusion(w io.Writer) {
	cols := append([]string(nil), Labels...)
	extra := map[string]bool{}
	for _, row := range r.Confusion {
		for p := range row {
			if !contains(cols, p) {
				extra[p] = true
			}
		}
	}
	var ex []string
	for p := range extra {
		ex = append(ex, p)
	}
	sort.Strings(ex)
	cols = append(cols, ex...)
	fmt.Fprintf(w, "Matriz de confusão — %s (linhas = real, colunas = previsto)\n\n| real \\ prev | %s |\n|---|%s\n", r.Name, strings.Join(cols, " | "), strings.Repeat("---|", len(cols)))
	for _, g := range Labels {
		fmt.Fprintf(w, "| %s |", g)
		for _, p := range cols {
			fmt.Fprintf(w, " %d |", r.Confusion[g][p])
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w)
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
