// Package vector implementa bancos vetoriais: busca exata (força bruta),
// um índice aproximado HNSW (o algoritmo usado por Qdrant, pgvector, Weaviate…)
// e um cliente REST para o Qdrant — todos atrás da mesma interface.
package vector

import (
	"encoding/json"
	"math"
	"os"
	"sort"
)

// Item é um vetor com identificador, texto original e metadados.
type Item struct {
	ID     string            `json:"id"`
	Vector []float32         `json:"vector"`
	Text   string            `json:"text,omitempty"`
	Meta   map[string]string `json:"meta,omitempty"`
}

// Result é um item encontrado com sua similaridade de cosseno.
type Result struct {
	Item
	Score float64 `json:"score"`
}

// Store é a interface comum dos bancos vetoriais.
type Store interface {
	Upsert(items ...Item) error
	Search(query []float32, k int, filter map[string]string) ([]Result, error)
	Len() int
	Name() string
}

// Dot é o produto interno (= cosseno quando os vetores são unitários).
func Dot(a, b []float32) float64 {
	var s float32
	for i := range a {
		s += a[i] * b[i]
	}
	return float64(s)
}

// Normalized devolve uma cópia unitária de v.
func Normalized(v []float32) []float32 {
	var n float64
	for _, x := range v {
		n += float64(x) * float64(x)
	}
	out := make([]float32, len(v))
	if n == 0 {
		return out
	}
	n = math.Sqrt(n)
	for i, x := range v {
		out[i] = float32(float64(x) / n)
	}
	return out
}

func matches(meta, filter map[string]string) bool {
	for k, v := range filter {
		if meta[k] != v {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- Flat

// Flat compara a consulta com todos os vetores: exato, O(n) por busca.
type Flat struct {
	items []Item
	ids   map[string]int
}

func NewFlat() *Flat { return &Flat{ids: map[string]int{}} }

func (f *Flat) Name() string { return "flat (exato)" }
func (f *Flat) Len() int     { return len(f.items) }

func (f *Flat) Upsert(items ...Item) error {
	for _, it := range items {
		it.Vector = Normalized(it.Vector)
		if i, ok := f.ids[it.ID]; ok {
			f.items[i] = it
			continue
		}
		f.ids[it.ID] = len(f.items)
		f.items = append(f.items, it)
	}
	return nil
}

func (f *Flat) Search(q []float32, k int, filter map[string]string) ([]Result, error) {
	q = Normalized(q)
	// mantém só os k melhores (ordenados) em vez de ordenar tudo
	type scored struct {
		i int
		s float64
	}
	top := make([]scored, 0, k+1)
	for i := range f.items {
		if len(filter) > 0 && !matches(f.items[i].Meta, filter) {
			continue
		}
		s := Dot(q, f.items[i].Vector)
		if len(top) == k && s <= top[k-1].s {
			continue
		}
		pos := sort.Search(len(top), func(j int) bool { return top[j].s < s })
		top = append(top, scored{})
		copy(top[pos+1:], top[pos:])
		top[pos] = scored{i, s}
		if len(top) > k {
			top = top[:k]
		}
	}
	rs := make([]Result, len(top))
	for j, t := range top {
		rs[j] = Result{f.items[t.i], t.s}
	}
	return rs, nil
}

// Items expõe os itens (para persistência).
func (f *Flat) Items() []Item { return f.items }

// SaveItems grava itens em JSON.
func SaveItems(path string, items []Item) error {
	b, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// LoadItems lê itens gravados com SaveItems.
func LoadItems(path string) ([]Item, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var items []Item
	return items, json.Unmarshal(b, &items)
}
