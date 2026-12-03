// Package rag implementa Retrieval-Augmented Generation: quebra documentos em
// pedaços (chunks), gera embeddings, recupera os mais parecidos com a pergunta
// e injeta esse contexto no prompt do LLM.
package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"rag/internal/llm"
)

// Chunk é um pedaço de documento com seu embedding.
type Chunk struct {
	ID     string    `json:"id"` // doc#n
	Doc    string    `json:"doc"`
	Text   string    `json:"text"`
	Vector []float32 `json:"vector"`
}

// Hit é um resultado de busca.
type Hit struct {
	Chunk
	Score float64 `json:"score"`
}

// Index guarda os chunks em memória (pode ser salvo em JSON).
type Index struct {
	Embedder string  `json:"embedder"`
	Chunks   []Chunk `json:"chunks"`
}

// SplitWords divide o texto em janelas de size palavras com overlap palavras
// repetidas entre janelas vizinhas, para não cortar uma informação ao meio.
func SplitWords(text string, size, overlap int) []string {
	if size <= 0 {
		size = 60
	}
	if overlap < 0 || overlap >= size {
		overlap = 0
	}
	words := strings.Fields(text)
	var out []string
	for start := 0; start < len(words); start += size - overlap {
		end := min(start+size, len(words))
		out = append(out, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
	}
	return out
}

// SplitSentences agrupa frases inteiras até ~size palavras por chunk e repete
// as últimas frases (até overlap palavras) no início do chunk seguinte.
// Não corta frases ao meio, o que costuma melhorar a recuperação.
func SplitSentences(text string, size, overlap int) []string {
	var sents []string
	for _, line := range strings.Split(text, "\n") {
		for _, s := range sentenceRe.Split(line, -1) {
			if s = strings.TrimSpace(s); s != "" {
				sents = append(sents, s)
			}
		}
	}
	var out, cur []string
	words := 0
	for _, s := range sents {
		n := len(strings.Fields(s))
		if words+n > size && len(cur) > 0 {
			out = append(out, strings.Join(cur, " "))
			// mantém o final do chunk anterior como sobreposição
			var keep []string
			kw := 0
			for i := len(cur) - 1; i >= 0; i-- {
				w := len(strings.Fields(cur[i]))
				if kw+w > overlap {
					break
				}
				keep, kw = append([]string{cur[i]}, keep...), kw+w
			}
			cur, words = keep, kw
		}
		cur, words = append(cur, s), words+n
	}
	if len(cur) > 0 {
		out = append(out, strings.Join(cur, " "))
	}
	return out
}

var sentenceRe = regexp.MustCompile(`(?:[.!?])\s+`)

// Ingest lê todos os .md/.txt de dir, faz o chunking e gera embeddings.
func Ingest(ctx context.Context, emb llm.Embedder, dir string, size, overlap int) (*Index, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		return nil, err
	}
	idx := &Index{Embedder: emb.Name()}
	var texts []string
	for _, f := range files {
		if ext := filepath.Ext(f); ext != ".md" && ext != ".txt" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		for i, c := range SplitSentences(string(b), size, overlap) {
			idx.Chunks = append(idx.Chunks, Chunk{ID: fmt.Sprintf("%s#%d", filepath.Base(f), i), Doc: filepath.Base(f), Text: c})
			texts = append(texts, c)
		}
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("nenhum documento .md/.txt em %s", dir)
	}
	vecs, err := emb.Embed(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("gerando embeddings: %w", err)
	}
	for i := range idx.Chunks {
		idx.Chunks[i].Vector = vecs[i]
	}
	return idx, nil
}

func (idx *Index) Save(path string) error {
	b, err := json.Marshal(idx)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func Load(path string) (*Index, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var idx Index
	return &idx, json.Unmarshal(b, &idx)
}

// SearchOptions controla a recuperação.
type SearchOptions struct {
	K      int
	Hybrid float64 // 0 = só vetorial; 0..1 = peso da busca por palavras-chave
}

// Search devolve os K chunks mais relevantes para a pergunta.
func (idx *Index) Search(ctx context.Context, emb llm.Embedder, query string, opt SearchOptions) ([]Hit, error) {
	if opt.K <= 0 {
		opt.K = 3
	}
	qv, err := emb.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	hits := make([]Hit, len(idx.Chunks))
	for i, c := range idx.Chunks {
		s := llm.Cosine(qv[0], c.Vector)
		if opt.Hybrid > 0 {
			s = (1-opt.Hybrid)*s + opt.Hybrid*keywordScore(query, c.Text)
		}
		hits[i] = Hit{Chunk: c, Score: s}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	return hits[:min(opt.K, len(hits))], nil
}

// keywordScore é uma fração das palavras da pergunta presentes no texto,
// ponderada por tamanho (palavras longas costumam ser mais informativas).
func keywordScore(query, text string) float64 {
	t := map[string]bool{}
	for _, w := range llm.Tokenize(text) {
		t[w] = true
	}
	var hit, total float64
	for _, w := range llm.Tokenize(query) {
		wt := math.Log(float64(len(w)) + 1)
		total += wt
		if t[w] {
			hit += wt
		}
	}
	if total == 0 {
		return 0
	}
	return hit / total
}

// SystemPrompt instrui o modelo a usar apenas o contexto recuperado.
const SystemPrompt = `Você é o assistente da NovaTech Store. Responda em português, de forma curta,
usando SOMENTE as informações do CONTEXTO. Cite a fonte copiando o identificador
entre colchetes do trecho usado (ex.: [garantia.md#0]).
Se a resposta não estiver no contexto, diga que não sabe.`

// BuildPrompt monta a mensagem do usuário com o contexto recuperado.
func BuildPrompt(question string, hits []Hit) string {
	var b strings.Builder
	b.WriteString("CONTEXTO:\n")
	for _, h := range hits {
		fmt.Fprintf(&b, "[%s] %s\n", h.ID, h.Text)
	}
	b.WriteString("\nPERGUNTA:\n")
	b.WriteString(question)
	return b.String()
}

// Answer é a resposta final com as fontes usadas.
type Answer struct {
	Text  string
	Hits  []Hit
	Usage llm.Usage
}

// Ask executa o fluxo completo de RAG. Com useRAG=false pergunta direto ao
// modelo (útil para comparar e ver alucinações).
func Ask(ctx context.Context, c llm.Client, emb llm.Embedder, idx *Index, question string, opt SearchOptions, useRAG bool) (Answer, error) {
	if !useRAG {
		r, err := c.Chat(ctx, llm.Request{
			System:   "Você é o assistente da NovaTech Store. Responda em português, de forma curta.",
			Messages: []llm.Message{{Role: llm.RoleUser, Content: question}},
		})
		return Answer{Text: r.Text, Usage: r.Usage}, err
	}
	hits, err := idx.Search(ctx, emb, question, opt)
	if err != nil {
		return Answer{}, err
	}
	r, err := c.Chat(ctx, llm.Request{
		System:   SystemPrompt,
		Messages: []llm.Message{{Role: llm.RoleUser, Content: BuildPrompt(question, hits)}},
	})
	if err != nil {
		return Answer{}, err
	}
	text := r.Text
	// O mock não sabe citar; adicionamos a fonte do melhor trecho para manter o formato.
	if c.Name() == "mock" && len(hits) > 0 && !strings.Contains(text, ".md#") {
		text += " [" + hits[0].ID + "]"
	}
	return Answer{Text: text, Hits: hits, Usage: r.Usage}, nil
}
