package llm

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"strings"
	"unicode"
)

// Embedder transforma textos em vetores.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	Name() string
}

// EmbedderFromEnv escolhe o embedder por EMBED_PROVIDER / EMBED_MODEL.
// Sem EMBED_PROVIDER usa o mesmo de LLM_PROVIDER quando ele tem embeddings
// (ollama, openai, gemini); caso contrário usa o mock.
func EmbedderFromEnv() (Embedder, error) { return NewEmbedder(Config{}) }

func NewEmbedder(cfg Config) (Embedder, error) {
	p := strings.ToLower(first(cfg.Provider, os.Getenv("EMBED_PROVIDER")))
	if p == "" {
		switch lp := strings.ToLower(os.Getenv("LLM_PROVIDER")); lp {
		case "ollama", "openai", "gemini":
			p = lp
		default:
			p = "mock"
		}
	}
	model := first(cfg.Model, os.Getenv("EMBED_MODEL"))
	switch p {
	case "mock":
		return &MockEmbedder{Dim: 512}, nil
	case "ollama":
		return &OllamaEmbedder{BaseURL: first(os.Getenv("OLLAMA_HOST"), "http://localhost:11434"), Model: first(model, "embeddinggemma-2:270m")}, nil
	case "openai":
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("defina OPENAI_API_KEY para embeddings openai")
		}
		return &OpenAIEmbedder{BaseURL: first(os.Getenv("OPENAI_BASE_URL"), "https://api.openai.com"), APIKey: key, Model: first(model, "text-embedding-3-small")}, nil
	case "gemini":
		key := first(os.Getenv("GEMINI_API_KEY"), os.Getenv("GOOGLE_API_KEY"))
		if key == "" {
			return nil, fmt.Errorf("defina GEMINI_API_KEY para embeddings gemini")
		}
		return &GeminiEmbedder{BaseURL: first(os.Getenv("GEMINI_BASE_URL"), "https://generativelanguage.googleapis.com"), APIKey: key, Model: first(model, "gemini-embedding-001")}, nil
	}
	return nil, fmt.Errorf("embedder desconhecido %q (mock, ollama, openai, gemini)", p)
}

// MockEmbedder usa o "hashing trick" sobre palavras e prefixos (radical
// aproximado). Não entende sinônimos, mas é determinístico e offline.
type MockEmbedder struct{ Dim int }

func (m *MockEmbedder) Name() string { return fmt.Sprintf("mock-hash-%d", m.Dim) }

func (m *MockEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, t := range texts {
		v := make([]float32, m.Dim)
		for _, w := range Tokenize(t) {
			add(v, w, 1)
			if r := []rune(w); len(r) > 5 {
				add(v, "stem:"+string(r[:5]), 0.7)
			}
		}
		Normalize(v)
		out[i] = v
	}
	return out, nil
}

func add(v []float32, feat string, w float32) {
	h := fnv.New64a()
	h.Write([]byte(feat))
	s := h.Sum64()
	idx := int(s % uint64(len(v)))
	if s>>63 == 1 {
		w = -w
	}
	v[idx] += w
}

// OllamaEmbedder usa /api/embed.
type OllamaEmbedder struct{ BaseURL, Model string }

func (o *OllamaEmbedder) Name() string { return "ollama/" + o.Model }

func (o *OllamaEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var out struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	err := postJSON(ctx, strings.TrimRight(o.BaseURL, "/")+"/api/embed", nil, map[string]any{"model": o.Model, "input": texts}, &out)
	return out.Embeddings, err
}

// OpenAIEmbedder usa /v1/embeddings.
type OpenAIEmbedder struct{ BaseURL, APIKey, Model string }

func (o *OpenAIEmbedder) Name() string { return "openai/" + o.Model }

func (o *OpenAIEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var out struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	err := postJSON(ctx, strings.TrimRight(o.BaseURL, "/")+"/v1/embeddings",
		map[string]string{"Authorization": "Bearer " + o.APIKey}, map[string]any{"model": o.Model, "input": texts}, &out)
	vs := make([][]float32, len(out.Data))
	for i, d := range out.Data {
		vs[i] = d.Embedding
	}
	return vs, err
}

// GeminiEmbedder usa batchEmbedContents.
type GeminiEmbedder struct{ BaseURL, APIKey, Model string }

func (g *GeminiEmbedder) Name() string { return "gemini/" + g.Model }

func (g *GeminiEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var reqs []map[string]any
	for _, t := range texts {
		reqs = append(reqs, map[string]any{"model": "models/" + g.Model, "content": map[string]any{"parts": []map[string]string{{"text": t}}}})
	}
	var out struct {
		Embeddings []struct {
			Values []float32 `json:"values"`
		} `json:"embeddings"`
	}
	url := fmt.Sprintf("%s/v1beta/models/%s:batchEmbedContents", strings.TrimRight(g.BaseURL, "/"), g.Model)
	err := postJSON(ctx, url, map[string]string{"x-goog-api-key": g.APIKey}, map[string]any{"requests": reqs}, &out)
	vs := make([][]float32, len(out.Embeddings))
	for i, e := range out.Embeddings {
		vs[i] = e.Values
	}
	return vs, err
}

// ---------------------------------------------------------------- utilidades

// Cosine calcula a similaridade de cosseno entre dois vetores.
func Cosine(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		if i >= len(b) {
			break
		}
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// Normalize transforma v em vetor unitário (in-place).
func Normalize(v []float32) {
	var n float64
	for _, x := range v {
		n += float64(x) * float64(x)
	}
	if n == 0 {
		return
	}
	n = math.Sqrt(n)
	for i := range v {
		v[i] = float32(float64(v[i]) / n)
	}
}

var accents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "ê", "e", "è", "e", "í", "i", "ì", "i", "î", "i",
	"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c",
)

var stopwords = set(strings.Fields(`a o as os um uma uns umas de do da dos das em no na nos nas
por para pra com sem e ou que se ao aos é eh ser sao são foi era como mais menos muito
meu minha seu sua seus suas qual quais quem onde quando the of and to in is it for on what`))

// Tokenize normaliza (minúsculas, sem acentos) e remove stopwords.
func Tokenize(s string) []string {
	s = accents.Replace(strings.ToLower(s))
	var out []string
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if !stopwords[w] && len(w) > 1 {
			out = append(out, w)
		}
	}
	return out
}
