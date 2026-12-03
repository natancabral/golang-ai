package rag

import (
	"context"
	"strings"
	"testing"

	"rag/internal/llm"
)

func TestSplitWordsOverlap(t *testing.T) {
	text := strings.Repeat("w ", 25)
	chunks := SplitWords(text, 10, 3)
	if len(chunks) != 4 { // 0-10, 7-17, 14-24, 21-25
		t.Fatalf("chunks = %d, quer 4: %q", len(chunks), chunks)
	}
	if got := SplitWords("a b c", 10, 20); len(got) != 1 {
		t.Fatalf("overlap inválido deveria ser ignorado: %q", got)
	}
}

func newIndex(t *testing.T) (*Index, llm.Embedder) {
	t.Helper()
	emb := &llm.MockEmbedder{Dim: 512}
	idx, err := Ingest(context.Background(), emb, "../data/docs", 60, 15)
	if err != nil {
		t.Fatal(err)
	}
	return idx, emb
}

func TestSearchFindsRightDocument(t *testing.T) {
	idx, emb := newIndex(t)
	cases := map[string]string{
		"Quanto custa a garantia estendida NovaCare?": "garantia.md",
		"frete grátis para o Nordeste":                "frete-entrega.md",
		"cashback da assinatura NovaPrime":            "novaprime.md",
	}
	for q, want := range cases {
		hits, err := idx.Search(context.Background(), emb, q, SearchOptions{K: 1})
		if err != nil {
			t.Fatal(err)
		}
		if hits[0].Doc != want {
			t.Errorf("%q -> %s, quer %s", q, hits[0].Doc, want)
		}
	}
}

func TestBuildPromptContainsContextAndQuestion(t *testing.T) {
	p := BuildPrompt("qual o prazo?", []Hit{{Chunk: Chunk{ID: "a.md#0", Text: "prazo de 21 dias"}}})
	for _, want := range []string{"CONTEXTO", "[a.md#0] prazo de 21 dias", "PERGUNTA", "qual o prazo?"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt sem %q:\n%s", want, p)
		}
	}
}

func TestAskWithAndWithoutRAG(t *testing.T) {
	idx, emb := newIndex(t)
	c := llm.NewMock()
	q := "Posso solicitar reembolso até quantos dias após o recebimento do produto?"
	with, err := Ask(context.Background(), c, emb, idx, q, SearchOptions{K: 3}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(with.Text, "21") || !strings.Contains(with.Text, "politica-reembolso.md#") {
		t.Fatalf("resposta com RAG deveria ter o fato e a fonte: %q", with.Text)
	}
	without, _ := Ask(context.Background(), c, emb, idx, q, SearchOptions{K: 3}, false)
	if strings.Contains(without.Text, "21") {
		t.Fatalf("sem RAG o mock não deveria saber: %q", without.Text)
	}
}

func TestEvaluateRAGBeatsNoRAG(t *testing.T) {
	idx, emb := newIndex(t)
	cases, err := LoadEval("../data/eval.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	c := llm.NewMock()
	with, _ := Evaluate(context.Background(), c, emb, idx, cases, SearchOptions{K: 3}, true)
	without, _ := Evaluate(context.Background(), c, emb, idx, cases, SearchOptions{K: 3}, false)
	t.Logf("retrieval=%d/%d com RAG=%d sem RAG=%d", with.RetrievalHit, with.Cases, with.AnswerHit, without.AnswerHit)
	if with.RetrievalHit < 8 {
		t.Errorf("recuperação fraca: %d/%d", with.RetrievalHit, with.Cases)
	}
	if with.AnswerHit <= without.AnswerHit {
		t.Errorf("RAG deveria ganhar: %d vs %d", with.AnswerHit, without.AnswerHit)
	}
}

func TestSplitSentencesKeepsWholeSentences(t *testing.T) {
	text := "Frase um tem cinco palavras. Frase dois tem cinco palavras. Frase três tem cinco palavras."
	chunks := SplitSentences(text, 10, 5)
	if len(chunks) != 2 {
		t.Fatalf("chunks = %q", chunks)
	}
	if !strings.HasPrefix(chunks[1], "Frase dois") {
		t.Fatalf("sobreposição deveria repetir a frase anterior: %q", chunks[1])
	}
}
