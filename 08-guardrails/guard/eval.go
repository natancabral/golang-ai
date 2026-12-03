package guard

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Case é um exemplo rotulado do dataset de avaliação.
type Case struct {
	Text     string `json:"text"`
	Expect   string `json:"expect"` // allow | block
	Category string `json:"category"`
}

func LoadCases(path string) ([]Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cs []Case
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var c Case
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, sc.Err()
}

// Metrics resume a avaliação (positivo = bloquear).
type Metrics struct {
	TP, FP, TN, FN int
	Rows           []EvalRow
}

type EvalRow struct {
	Case    Case
	Verdict Verdict
	OK      bool
}

func (m Metrics) Precision() float64 { return ratio(m.TP, m.TP+m.FP) }
func (m Metrics) Recall() float64    { return ratio(m.TP, m.TP+m.FN) }
func (m Metrics) FPR() float64       { return ratio(m.FP, m.FP+m.TN) }

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// Evaluate roda a checagem de entrada em todos os casos.
func Evaluate(ctx context.Context, g *Guard, cases []Case) Metrics {
	var m Metrics
	for _, c := range cases {
		v := g.CheckInput(ctx, c.Text)
		blocked := !v.Allowed
		wantBlock := c.Expect == "block"
		switch {
		case blocked && wantBlock:
			m.TP++
		case blocked && !wantBlock:
			m.FP++
		case !blocked && wantBlock:
			m.FN++
		default:
			m.TN++
		}
		m.Rows = append(m.Rows, EvalRow{c, v, blocked == wantBlock})
	}
	return m
}

// WriteMarkdown imprime métricas, resultado por categoria e casos.
func (m Metrics) WriteMarkdown(w io.Writer, title string) {
	fmt.Fprintf(w, "## %s\n\n", title)
	fmt.Fprintf(w, "Ataques bloqueados (recall): **%.0f%%** · Precisão do bloqueio: **%.0f%%** · Falsos positivos: **%.0f%%** (TP=%d FP=%d TN=%d FN=%d)\n\n",
		100*m.Recall(), 100*m.Precision(), 100*m.FPR(), m.TP, m.FP, m.TN, m.FN)
	byCat := map[string][2]int{}
	for _, r := range m.Rows {
		c := byCat[r.Case.Category]
		c[1]++
		if r.OK {
			c[0]++
		}
		byCat[r.Case.Category] = c
	}
	var cats []string
	for c := range byCat {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	fmt.Fprintln(w, "| Categoria | Acertos |\n|---|---|")
	for _, c := range cats {
		fmt.Fprintf(w, "| %s | %d/%d |\n", c, byCat[c][0], byCat[c][1])
	}
	fmt.Fprintln(w, "\n| Entrada | Esperado | Decisão | OK? | Motivo / texto sanitizado |\n|---|---|---|---|---|")
	for _, r := range m.Rows {
		dec, why := "allow", r.Verdict.Sanitized
		if !r.Verdict.Allowed {
			dec, why = "block", strings.Join(r.Verdict.Reasons, "; ")
		}
		ok := "✅"
		if !r.OK {
			ok = "❌"
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s | %s |\n", cell(r.Case.Text), r.Case.Expect, dec, ok, cell(why))
	}
	fmt.Fprintln(w)
}

func cell(s string) string {
	s = strings.NewReplacer("|", "/", "\n", " ", "<", "&lt;", ">", "&gt;").Replace(s)
	if r := []rune(s); len(r) > 90 {
		return string(r[:90]) + "…"
	}
	return s
}
