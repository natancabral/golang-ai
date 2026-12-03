package rag

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"rag/internal/llm"
)

// EvalCase é uma pergunta com o documento esperado e palavras que a resposta deve conter.
type EvalCase struct {
	Question string   `json:"question"`
	Expect   []string `json:"expect"`
	Doc      string   `json:"doc"`
}

// EvalResult agrega as métricas de uma rodada.
type EvalResult struct {
	Mode         string
	Cases        int
	RetrievalHit int // documento esperado apareceu no top-K
	AnswerHit    int // resposta contém todas as palavras esperadas
	Rows         []EvalRow
}

type EvalRow struct {
	Case      EvalCase
	Answer    string
	Retrieved bool
	Correct   bool
}

func LoadEval(path string) ([]EvalCase, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cs []EvalCase
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var c EvalCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, sc.Err()
}

// Evaluate roda todas as perguntas com ou sem RAG.
func Evaluate(ctx context.Context, c llm.Client, emb llm.Embedder, idx *Index, cases []EvalCase, opt SearchOptions, useRAG bool) (EvalResult, error) {
	res := EvalResult{Mode: map[bool]string{true: "com RAG", false: "sem RAG"}[useRAG], Cases: len(cases)}
	for _, tc := range cases {
		a, err := Ask(ctx, c, emb, idx, tc.Question, opt, useRAG)
		if err != nil {
			return res, err
		}
		row := EvalRow{Case: tc, Answer: a.Text, Correct: containsAll(a.Text, tc.Expect)}
		for _, h := range a.Hits {
			if h.Doc == tc.Doc {
				row.Retrieved = true
			}
		}
		if row.Retrieved {
			res.RetrievalHit++
		}
		if row.Correct {
			res.AnswerHit++
		}
		res.Rows = append(res.Rows, row)
	}
	return res, nil
}

func containsAll(text string, want []string) bool {
	low := strings.ToLower(text)
	for _, w := range want {
		if !strings.Contains(low, strings.ToLower(w)) {
			return false
		}
	}
	return true
}

// WriteMarkdown imprime o resultado como tabela Markdown.
func (r EvalResult) WriteMarkdown(w io.Writer) {
	pct := func(n int) string {
		return fmt.Sprintf("%d/%d (%.0f%%)", n, r.Cases, 100*float64(n)/float64(max(r.Cases, 1)))
	}
	fmt.Fprintf(w, "### %s\n\nRecuperação (doc certo no top-K): %s · Respostas corretas: %s\n\n", r.Mode, pct(r.RetrievalHit), pct(r.AnswerHit))
	fmt.Fprintln(w, "| Pergunta | Esperado | Doc? | OK? | Resposta |")
	fmt.Fprintln(w, "|---|---|---|---|---|")
	for _, row := range r.Rows {
		ans := strings.ReplaceAll(strings.ReplaceAll(row.Answer, "\n", " "), "|", "/")
		if r := []rune(ans); len(r) > 160 {
			ans = string(r[:160]) + "…"
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s | %s |\n", row.Case.Question, strings.Join(row.Case.Expect, ", "), mark(row.Retrieved), mark(row.Correct), ans)
	}
	fmt.Fprintln(w)
}

func mark(b bool) string {
	if b {
		return "✅"
	}
	return "❌"
}
