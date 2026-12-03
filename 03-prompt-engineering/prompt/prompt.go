// Package prompt implementa técnicas de Prompt Engineering como templates
// reutilizáveis e um avaliador que mede o efeito de cada técnica.
package prompt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"prompteng/internal/llm"
)

// Task é uma tarefa com gabarito.
type Task struct {
	Kind   string `json:"kind"` // math | sentiment
	Input  string `json:"input"`
	Answer string `json:"answer"`
}

// Technique descreve como montar o prompt e como ler a resposta.
type Technique struct {
	Name        string
	Description string
	System      string // template
	User        string // template
	Shots       bool   // inclui exemplos (few-shot)
	JSON        bool   // pede saída estruturada
	Samples     int    // >1 = self-consistency (votação)
	Temperature float64
}

// instruções por tipo de tarefa, usadas dentro dos templates.
var instructions = map[string]string{
	"math":      "Resolva o problema de matemática. A resposta final é apenas um número.",
	"sentiment": "Classifique o sentimento do comentário como positivo, negativo ou neutro.",
}

// Exemplos para few-shot (diferentes dos itens avaliados).
var shots = map[string][]Task{
	"math": {
		{Input: "Uma caixa tem 6 pacotes com 5 pilhas cada. Usei 8 pilhas. Quantas sobraram?", Answer: "22"},
		{Input: "Um fone custa R$ 80 e tem 10% de desconto. Quanto pago?", Answer: "72"},
	},
	"sentiment": {
		{Input: "Amei o produto, chegou rápido!", Answer: "positivo"},
		{Input: "Veio com defeito e o suporte me ignorou.", Answer: "negativo"},
		{Input: "O produto pesa 300 gramas.", Answer: "neutro"},
		{Input: "Legal… só demorou um mês pra chegar e veio riscado.", Answer: "negativo"},
	},
}

// Techniques são as técnicas comparadas.
var Techniques = []Technique{
	{
		Name: "zero-shot", Description: "só a instrução, sem exemplos",
		User: "{{.Instruction}}\n\n{{.Input}}\n\nResponda apenas com a resposta final.",
	},
	{
		Name: "few-shot", Description: "instrução + exemplos resolvidos", Shots: true,
		User: "{{.Instruction}}\n\n{{range .Shots}}Entrada: {{.Input}}\nResposta: {{.Answer}}\n\n{{end}}Entrada: {{.Input}}\nResposta:",
	},
	{
		Name: "role/system", Description: "persona especialista no system prompt",
		System: "Você é um especialista meticuloso em {{if eq .Kind \"math\"}}matemática financeira e lógica{{else}}análise de sentimento em português, atento a ironia e sarcasmo{{end}}. Nunca erra por pressa.",
		User:   "{{.Instruction}}\n\n{{.Input}}\n\nResponda apenas com a resposta final.",
	},
	{
		Name: "chain-of-thought", Description: "pede raciocínio passo a passo",
		User: "{{.Instruction}}\n\n{{.Input}}\n\nPense passo a passo, mostrando o raciocínio. Na última linha escreva exatamente: Resposta: <resposta>",
	},
	{
		Name: "json estruturado", Description: "força saída em JSON com campo answer", JSON: true,
		User: "{{.Instruction}}\n\n{{.Input}}\n\nResponda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}.",
	},
	{
		Name: "self-consistency", Description: "CoT 5x com temperatura 0.7 + voto majoritário", Samples: 5, Temperature: 0.7,
		User: "{{.Instruction}}\n\n{{.Input}}\n\nPense passo a passo, mostrando o raciocínio. Na última linha escreva exatamente: Resposta: <resposta>",
	},
}

// Find devolve a técnica pelo nome.
func Find(name string) (Technique, bool) {
	for _, t := range Techniques {
		if t.Name == name {
			return t, true
		}
	}
	return Technique{}, false
}

// Build renderiza os templates da técnica para a tarefa.
func (t Technique) Build(task Task) (llm.Request, error) {
	data := map[string]any{"Kind": task.Kind, "Input": task.Input, "Instruction": instructions[task.Kind]}
	if t.Shots {
		data["Shots"] = shots[task.Kind]
	}
	sys, err := render(t.System, data)
	if err != nil {
		return llm.Request{}, err
	}
	user, err := render(t.User, data)
	if err != nil {
		return llm.Request{}, err
	}
	return llm.Request{System: sys, Messages: []llm.Message{{Role: llm.RoleUser, Content: user}},
		JSON: t.JSON, Temperature: t.Temperature, MaxTokens: 600}, nil
}

func render(tpl string, data any) (string, error) {
	if tpl == "" {
		return "", nil
	}
	t, err := template.New("p").Parse(tpl)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	err = t.Execute(&b, data)
	return b.String(), err
}

var (
	reFinal  = regexp.MustCompile(`(?i)resposta\s*(?:final)?\s*[:=]\s*(.+)`)
	reNumber = regexp.MustCompile(`-?\d[\d.]*(?:,\d+)?`)
)

// Parse extrai a resposta final do texto do modelo e normaliza.
func Parse(kind, text string) string {
	s := text
	var obj map[string]any
	if json.Unmarshal([]byte(extractJSON(text)), &obj) == nil {
		if a, ok := obj["answer"]; ok {
			s = fmt.Sprint(a)
		}
	} else if m := reFinal.FindAllStringSubmatch(text, -1); len(m) > 0 {
		s = m[len(m)-1][1]
	}
	switch kind {
	case "math":
		nums := reNumber.FindAllString(s, -1)
		if len(nums) == 0 {
			return ""
		}
		return normalizeNumber(nums[len(nums)-1])
	case "sentiment":
		low := strings.Join(llm.Tokenize(s), " ")
		for _, l := range []string{"negativo", "positivo", "neutro"} {
			if strings.Contains(low, l) {
				return l
			}
		}
	}
	return strings.TrimSpace(s)
}

func extractJSON(s string) string {
	i, j := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if i < 0 || j < i {
		return ""
	}
	return s[i : j+1]
}

// normalizeNumber aceita "1.234,50", "39,8", "39.80" e devolve forma canônica.
func normalizeNumber(n string) string {
	n = strings.TrimRight(n, ".")
	if strings.Contains(n, ",") {
		n = strings.ReplaceAll(n, ".", "")
		n = strings.ReplaceAll(n, ",", ".")
	}
	f, err := strconv.ParseFloat(n, 64)
	if err != nil {
		return n
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// Same compara respostas já normalizadas (números com tolerância).
func Same(kind, got, want string) bool {
	if kind == "math" {
		a, err1 := strconv.ParseFloat(normalizeNumber(got), 64)
		b, err2 := strconv.ParseFloat(normalizeNumber(want), 64)
		return err1 == nil && err2 == nil && abs(a-b) < 0.01
	}
	return got == want
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// Vote devolve a resposta mais frequente (desempate pela primeira vista).
func Vote(answers []string) string {
	count := map[string]int{}
	order := map[string]int{}
	for i, a := range answers {
		if a == "" {
			continue
		}
		if _, ok := order[a]; !ok {
			order[a] = i
		}
		count[a]++
	}
	keys := make([]string, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if count[keys[i]] != count[keys[j]] {
			return count[keys[i]] > count[keys[j]]
		}
		return order[keys[i]] < order[keys[j]]
	})
	if len(keys) == 0 {
		return ""
	}
	return keys[0]
}

// Result é o resultado de uma técnica em uma tarefa.
type Result struct {
	Task    Task
	Raw     string
	Answer  string
	Correct bool
	Tokens  llm.Usage
}

// Run executa a técnica (com votação quando Samples > 1).
func (t Technique) Run(ctx context.Context, c llm.Client, task Task) (Result, error) {
	req, err := t.Build(task)
	if err != nil {
		return Result{}, err
	}
	n := max(t.Samples, 1)
	var answers []string
	res := Result{Task: task}
	for i := 0; i < n; i++ {
		r, err := c.Chat(ctx, req)
		if err != nil {
			return res, err
		}
		answers = append(answers, Parse(task.Kind, r.Text))
		res.Raw = r.Text
		res.Tokens.InputTokens += r.Usage.InputTokens
		res.Tokens.OutputTokens += r.Usage.OutputTokens
	}
	res.Answer = Vote(answers)
	res.Correct = Same(task.Kind, res.Answer, task.Answer)
	return res, nil
}
