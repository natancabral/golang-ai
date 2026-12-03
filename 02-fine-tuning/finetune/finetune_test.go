package finetune

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"finetuning/internal/llm"
)

func load(t *testing.T) []Example {
	t.Helper()
	ex, err := LoadJSONL("../data/tickets.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	return ex
}

func TestDatasetIsValid(t *testing.T) {
	if issues := Validate(load(t), 5); len(issues) > 0 {
		t.Fatalf("dataset com problemas: %v", issues)
	}
}

func TestValidateCatchesProblems(t *testing.T) {
	issues := Validate([]Example{{Text: "", Label: "cobranca"}, {Text: "a", Label: "xyz"}, {Text: "a", Label: "entrega"}}, 1)
	var msgs []string
	for _, i := range issues {
		msgs = append(msgs, i.String())
	}
	all := strings.Join(msgs, "\n")
	for _, want := range []string{"texto vazio", "rótulo desconhecido", "duplicado", "poucos exemplos", `"tecnico" tem 0`} {
		if !strings.Contains(all, want) {
			t.Errorf("faltou %q em:\n%s", want, all)
		}
	}
}

func TestSplitIsStratifiedAndDeterministic(t *testing.T) {
	ex := load(t)
	train, test := Split(ex, 0.25, 1)
	train2, _ := Split(ex, 0.25, 1)
	if len(train)+len(test) != len(ex) || train[0] != train2[0] {
		t.Fatal("split deveria cobrir tudo e ser determinístico")
	}
	n := map[string]int{}
	for _, e := range test {
		n[e.Label]++
	}
	for _, l := range Labels {
		if n[l] != 3 {
			t.Errorf("teste deveria ter 3 de %s, tem %d", l, n[l])
		}
	}
}

func TestExportFormats(t *testing.T) {
	ex := load(t)[:2]
	var oa, gm, mf bytes.Buffer
	if err := WriteOpenAI(&oa, ex); err != nil {
		t.Fatal(err)
	}
	WriteGemini(&gm, ex)
	WriteModelfile(&mf, "qwen2.5:1.5b", ex, 2)

	var line struct {
		Messages []struct{ Role, Content string } `json:"messages"`
	}
	if err := json.Unmarshal([]byte(strings.Split(oa.String(), "\n")[0]), &line); err != nil {
		t.Fatal(err)
	}
	if len(line.Messages) != 3 || line.Messages[2].Role != "assistant" || !strings.Contains(line.Messages[2].Content, `"categoria":"cobranca"`) {
		t.Fatalf("openai jsonl inesperado: %+v", line)
	}
	if !strings.Contains(gm.String(), `"role":"model"`) || !strings.Contains(gm.String(), "systemInstruction") {
		t.Fatalf("gemini jsonl inesperado: %s", gm.String())
	}
	if !strings.HasPrefix(mf.String(), "FROM qwen2.5:1.5b") || strings.Count(mf.String(), "MESSAGE") != 4 {
		t.Fatalf("Modelfile inesperado:\n%s", mf.String())
	}
}

func TestTrainingLearns(t *testing.T) {
	ex := load(t)
	train, test := Split(ex, 0.3, 42)
	emb := &llm.MockEmbedder{Dim: 512}
	ctx := context.Background()
	X, _ := emb.Embed(ctx, Texts(train))
	clf, hist := Train(X, LabelIndex(train), Labels, TrainConfig{Epochs: 100, Seed: 1})
	if hist[len(hist)-1] >= hist[0]/5 {
		t.Fatalf("perda deveria cair bastante: %.3f -> %.3f", hist[0], hist[len(hist)-1])
	}
	// no treino o modelo deve acertar quase tudo
	r := NewReport("treino")
	for i, e := range train {
		p, _ := clf.Predict(X[i])
		r.Add(e.Label, p)
	}
	if r.Accuracy() < 0.95 {
		t.Fatalf("acurácia de treino %.2f", r.Accuracy())
	}
	Xt, _ := emb.Embed(ctx, Texts(test))
	rt := NewReport("teste")
	for i, e := range test {
		p, _ := clf.Predict(Xt[i])
		rt.Add(e.Label, p)
	}
	t.Logf("acurácia teste (mock embeddings) = %.2f", rt.Accuracy())
}

func TestParseLabel(t *testing.T) {
	cases := map[string]string{
		"Cobrança": "cobranca",
		`{"categoria": "técnico", "resposta": ""}`: "tecnico",
		"a categoria é entrega, não cancelamento":  "entrega",
		"não sei": "desconhecido",
	}
	for in, want := range cases {
		if got := ParseLabel(in); got != want {
			t.Errorf("ParseLabel(%q) = %q, quer %q", in, got, want)
		}
	}
}

func TestClassifyLLMZeroAndFewShot(t *testing.T) {
	m := llm.NewMock()
	got, err := ClassifyLLM(context.Background(), m, "O boleto veio com valor errado no pagamento", nil)
	if err != nil || got != "cobranca" {
		t.Fatalf("zero-shot mock = %q, %v", got, err)
	}
	ClassifyLLM(context.Background(), m, "x", FewShot(load(t), 4))
	if n := len(m.Calls[1].Messages); n != 9 {
		t.Fatalf("few-shot deveria enviar 4 pares + pergunta = 9 mensagens, enviou %d", n)
	}
}
