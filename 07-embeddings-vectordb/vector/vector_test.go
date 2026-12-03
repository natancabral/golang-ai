package vector

import (
	"context"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNormalizedAndDot(t *testing.T) {
	v := Normalized([]float32{3, 4})
	if math.Abs(Dot(v, v)-1) > 1e-6 || math.Abs(float64(v[0])-0.6) > 1e-6 {
		t.Fatalf("Normalized = %v", v)
	}
	if Dot(Normalized([]float32{1, 0}), Normalized([]float32{0, 1})) != 0 {
		t.Fatal("ortogonais devem ter cosseno 0")
	}
}

func TestFlatSearchFilterAndUpsert(t *testing.T) {
	f := NewFlat()
	f.Upsert(
		Item{ID: "a", Vector: []float32{1, 0}, Meta: map[string]string{"cat": "x"}},
		Item{ID: "b", Vector: []float32{0.9, 0.1}, Meta: map[string]string{"cat": "y"}},
		Item{ID: "c", Vector: []float32{0, 1}, Meta: map[string]string{"cat": "y"}},
	)
	rs, _ := f.Search([]float32{1, 0}, 2, nil)
	if rs[0].ID != "a" || rs[1].ID != "b" {
		t.Fatalf("ordem errada: %+v", rs)
	}
	rs, _ = f.Search([]float32{1, 0}, 5, map[string]string{"cat": "y"})
	if len(rs) != 2 || rs[0].ID != "b" {
		t.Fatalf("filtro falhou: %+v", rs)
	}
	f.Upsert(Item{ID: "a", Vector: []float32{0, 1}})
	if f.Len() != 3 {
		t.Fatalf("upsert deveria substituir: len=%d", f.Len())
	}
}

func TestHNSWRecall(t *testing.T) {
	all := RandomItems(3100, 64, 30, 1) // consultas da mesma distribuição dos dados
	items := all[:3000]
	var qs [][]float32
	for _, it := range all[3000:] {
		qs = append(qs, it.Vector)
	}
	rs, err := Benchmark(items, qs, 10, NewHNSW(16, 100, 64, 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("recall@10=%.3f latência=%s", rs[0].RecallAtK, rs[0].AvgQuery)
	if rs[0].RecallAtK < 0.9 {
		t.Fatalf("recall baixo: %.3f", rs[0].RecallAtK)
	}
}

func TestHNSWFilterFallback(t *testing.T) {
	h := NewHNSW(8, 32, 8, 1)
	items := RandomItems(500, 16, 5, 3)
	items[0].Meta = map[string]string{"cluster": "raro"}
	h.Upsert(items...)
	rs, _ := h.Search(items[10].Vector, 3, map[string]string{"cluster": "raro"})
	if len(rs) != 1 || rs[0].ID != items[0].ID {
		t.Fatalf("filtro raro deveria cair na varredura exata: %+v", rs)
	}
	if err := h.Upsert(Item{ID: items[1].ID, Vector: items[2].Vector}); err == nil {
		t.Fatal("trocar vetor de um ID existente não é suportado")
	}
}

func TestPersistenceRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "items.json")
	in := []Item{{ID: "x", Vector: []float32{0.5, 0.5}, Text: "olá", Meta: map[string]string{"k": "v"}}}
	if err := SaveItems(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := LoadItems(path)
	if err != nil || out[0].Text != "olá" || out[0].Meta["k"] != "v" || out[0].Vector[1] != 0.5 {
		t.Fatalf("round trip = %+v %v", out, err)
	}
}

// Roda só se houver um Qdrant em QDRANT_URL (ex.: docker run -p 6333:6333 qdrant/qdrant).
func TestQdrantIntegration(t *testing.T) {
	url := os.Getenv("QDRANT_URL")
	if url == "" {
		t.Skip("defina QDRANT_URL para testar com Qdrant real")
	}
	if _, err := (&http.Client{Timeout: time.Second}).Get(url); err != nil {
		t.Skip("Qdrant indisponível:", err)
	}
	q, err := NewQdrant(context.Background(), url, "golang_ai_test", 2, true)
	if err != nil {
		t.Fatal(err)
	}
	q.Upsert(Item{ID: "a", Vector: []float32{1, 0}, Text: "A", Meta: map[string]string{"cat": "x"}},
		Item{ID: "b", Vector: []float32{0, 1}, Text: "B", Meta: map[string]string{"cat": "y"}})
	rs, err := q.Search([]float32{0.1, 1}, 1, map[string]string{"cat": "y"})
	if err != nil || len(rs) != 1 || rs[0].ID != "b" || rs[0].Text != "B" {
		t.Fatalf("qdrant = %+v %v", rs, err)
	}
}

func BenchmarkFlat10k(b *testing.B) { benchStore(b, NewFlat()) }
func BenchmarkHNSW10k(b *testing.B) { benchStore(b, NewHNSW(16, 100, 64, 1)) }

func benchStore(b *testing.B, s Store) {
	items := RandomItems(10000, 128, 50, 1)
	s.Upsert(items...)
	q := RandomItems(1, 128, 50, 9)[0].Vector
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Search(q, 10, nil)
	}
}
