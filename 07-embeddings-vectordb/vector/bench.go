package vector

import (
	"fmt"
	"math/rand"
	"time"
)

// RandomItems gera n vetores aleatórios agrupados em clusters (mais parecido
// com embeddings reais do que ruído uniforme).
func RandomItems(n, dim, clusters int, seed int64) []Item {
	r := rand.New(rand.NewSource(seed))
	centers := make([][]float32, clusters)
	for c := range centers {
		centers[c] = make([]float32, dim)
		for d := range centers[c] {
			centers[c][d] = float32(r.NormFloat64())
		}
	}
	items := make([]Item, n)
	for i := range items {
		c := centers[r.Intn(clusters)]
		v := make([]float32, dim)
		for d := range v {
			v[d] = c[d] + 0.6*float32(r.NormFloat64())
		}
		items[i] = Item{ID: fmt.Sprintf("v%d", i), Vector: v, Meta: map[string]string{"cluster": fmt.Sprint(i % 4)}}
	}
	return items
}

// BenchResult compara uma loja aproximada com a busca exata.
type BenchResult struct {
	Store       string
	Build       time.Duration
	AvgQuery    time.Duration
	RecallAtK   float64
	QueriesPerS float64
}

// Benchmark mede recall@k (fração dos k vizinhos exatos encontrados) e latência.
func Benchmark(items []Item, queries [][]float32, k int, stores ...Store) ([]BenchResult, error) {
	exact := NewFlat()
	exact.Upsert(items...)
	truth := make([]map[string]bool, len(queries))
	for i, q := range queries {
		rs, _ := exact.Search(q, k, nil)
		truth[i] = map[string]bool{}
		for _, r := range rs {
			truth[i][r.ID] = true
		}
	}
	var out []BenchResult
	for _, s := range stores {
		start := time.Now()
		if err := s.Upsert(items...); err != nil {
			return nil, err
		}
		br := BenchResult{Store: s.Name(), Build: time.Since(start)}
		hits := 0
		start = time.Now()
		for i, q := range queries {
			rs, err := s.Search(q, k, nil)
			if err != nil {
				return nil, err
			}
			for _, r := range rs {
				if truth[i][r.ID] {
					hits++
				}
			}
		}
		el := time.Since(start)
		br.AvgQuery = el / time.Duration(len(queries))
		br.QueriesPerS = float64(len(queries)) / el.Seconds()
		br.RecallAtK = float64(hits) / float64(len(queries)*k)
		out = append(out, br)
	}
	return out, nil
}
