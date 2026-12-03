package prompt

import (
	"context"
	"strings"
	"testing"

	"prompteng/internal/llm"
)

func TestBuildRendersTemplates(t *testing.T) {
	task := Task{Kind: "sentiment", Input: "Adorei!"}
	for _, tech := range Techniques {
		req, err := tech.Build(task)
		if err != nil {
			t.Fatalf("%s: %v", tech.Name, err)
		}
		user := req.Messages[0].Content
		if !strings.Contains(user, "Adorei!") || !strings.Contains(user, "sentimento") {
			t.Errorf("%s: prompt sem entrada/instrução:\n%s", tech.Name, user)
		}
	}
	fs, _ := Find("few-shot")
	req, _ := fs.Build(task)
	if strings.Count(req.Messages[0].Content, "Entrada:") != len(shots["sentiment"])+1 {
		t.Errorf("few-shot deveria listar os exemplos:\n%s", req.Messages[0].Content)
	}
	role, _ := Find("role/system")
	req, _ = role.Build(Task{Kind: "math", Input: "1+1"})
	if !strings.Contains(req.System, "matemática") {
		t.Errorf("system prompt da persona errado: %q", req.System)
	}
	js, _ := Find("json estruturado")
	if req, _ := js.Build(task); !req.JSON {
		t.Error("técnica JSON deveria ligar req.JSON")
	}
}

func TestParse(t *testing.T) {
	cases := []struct{ kind, text, want string }{
		{"math", "Primeiro 23*3=69. Depois 92-7.\nResposta: 85", "85"},
		{"math", "O preço final é R$ 80,00.", "80"},
		{"math", `{"raciocinio":"12*19,9=238,8","answer":"39,80"}`, "39.8"},
		{"math", "Resposta final: 1.234,50 reais", "1234.5"},
		{"math", "sem número", ""},
		{"sentiment", "Resposta: Negativo (há ironia)", "negativo"},
		{"sentiment", `{"answer":"positivo"}`, "positivo"},
		{"sentiment", "neutro.", "neutro"},
	}
	for _, c := range cases {
		if got := Parse(c.kind, c.text); got != c.want {
			t.Errorf("Parse(%s, %q) = %q, quer %q", c.kind, c.text, got, c.want)
		}
	}
	if !Same("math", "39.8", "39.80") || Same("math", "39", "39.80") {
		t.Error("Same deveria comparar números com tolerância")
	}
}

func TestVote(t *testing.T) {
	if v := Vote([]string{"12", "9", "12", "", "9", "12"}); v != "12" {
		t.Errorf("Vote = %q", v)
	}
	if v := Vote([]string{"a", "b"}); v != "a" {
		t.Errorf("empate deveria ficar com o primeiro: %q", v)
	}
	if v := Vote(nil); v != "" {
		t.Errorf("Vote(nil) = %q", v)
	}
}

func TestSelfConsistencySamplesAndVotes(t *testing.T) {
	answers := []string{"Resposta: 12", "Resposta: 9", "Resposta: 12", "Resposta: 12", "Resposta: 6"}
	i := 0
	m := llm.NewMock()
	m.Responder = func(req llm.Request) llm.Response {
		if req.Temperature == 0 {
			t.Error("self-consistency precisa de temperatura > 0")
		}
		i++
		return llm.Response{Text: answers[i-1]}
	}
	sc, _ := Find("self-consistency")
	res, err := sc.Run(context.Background(), m, Task{Kind: "math", Input: "x", Answer: "12"})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Calls) != 5 || res.Answer != "12" || !res.Correct {
		t.Fatalf("chamadas=%d resposta=%q correto=%v", len(m.Calls), res.Answer, res.Correct)
	}
}
