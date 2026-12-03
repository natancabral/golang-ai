package vector

import (
	"container/heap"
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// HNSW (Hierarchical Navigable Small World) é um grafo em camadas: as camadas
// de cima têm poucos nós e ligações longas (navegação rápida), a camada 0 tem
// todos os nós e ligações curtas (precisão). A busca desce as camadas de forma
// gulosa e faz uma busca em largura limitada (ef) na camada 0.
type HNSW struct {
	M              int // vizinhos por nó (camada 0 usa 2*M)
	EfConstruction int // largura da busca ao inserir
	EfSearch       int // largura da busca ao consultar
	mL             float64
	rng            *rand.Rand

	nodes    []*hnode
	ids      map[string]int
	entry    int
	maxLevel int
}

type hnode struct {
	item    Item
	friends [][]int // por camada
}

func NewHNSW(m, efConstruction, efSearch int, seed int64) *HNSW {
	if m <= 0 {
		m = 16
	}
	return &HNSW{M: m, EfConstruction: max(efConstruction, m), EfSearch: max(efSearch, 1), mL: 1 / math.Log(float64(m)),
		rng: rand.New(rand.NewSource(seed)), ids: map[string]int{}, entry: -1}
}

func (h *HNSW) Name() string {
	return fmt.Sprintf("hnsw (M=%d efC=%d efS=%d)", h.M, h.EfConstruction, h.EfSearch)
}
func (h *HNSW) Len() int { return len(h.nodes) }

func (h *HNSW) dist(a, b []float32) float64 { return 1 - Dot(a, b) }

func (h *HNSW) Upsert(items ...Item) error {
	for _, it := range items {
		it.Vector = Normalized(it.Vector)
		if i, ok := h.ids[it.ID]; ok {
			// simplificação: atualiza metadados/texto; trocar o vetor exigiria religar o grafo
			if Dot(h.nodes[i].item.Vector, it.Vector) < 0.9999 {
				return fmt.Errorf("hnsw: atualizar o vetor de %q não é suportado", it.ID)
			}
			h.nodes[i].item = it
			continue
		}
		h.insert(it)
	}
	return nil
}

func (h *HNSW) insert(it Item) {
	level := int(math.Floor(-math.Log(h.rng.Float64()+1e-12) * h.mL))
	id := len(h.nodes)
	n := &hnode{item: it, friends: make([][]int, level+1)}
	h.nodes = append(h.nodes, n)
	h.ids[it.ID] = id
	if h.entry < 0 {
		h.entry, h.maxLevel = id, level
		return
	}
	ep := h.entry
	for l := h.maxLevel; l > level; l-- {
		ep = h.greedy(it.Vector, ep, l)
	}
	for l := min(level, h.maxLevel); l >= 0; l-- {
		cands := h.searchLayer(it.Vector, []int{ep}, h.EfConstruction, l)
		maxM := h.M
		if l == 0 {
			maxM = 2 * h.M
		}
		neigh := h.selectNeighbors(cands, h.M)
		for _, c := range neigh {
			n.friends[l] = append(n.friends[l], c.id)
			f := h.nodes[c.id]
			f.friends[l] = append(f.friends[l], id)
			if len(f.friends[l]) > maxM {
				f.friends[l] = h.closest(f.item.Vector, f.friends[l], maxM)
			}
		}
		ep = cands[0].id
	}
	if level > h.maxLevel {
		h.entry, h.maxLevel = id, level
	}
}

// greedy anda sempre para o vizinho mais próximo até não melhorar.
func (h *HNSW) greedy(q []float32, ep, l int) int {
	best := h.dist(q, h.nodes[ep].item.Vector)
	for changed := true; changed; {
		changed = false
		for _, f := range h.nodes[ep].friends[l] {
			if d := h.dist(q, h.nodes[f].item.Vector); d < best {
				best, ep, changed = d, f, true
			}
		}
	}
	return ep
}

type cand struct {
	id int
	d  float64
}

// minHeap: candidatos a explorar (mais próximo primeiro).
type minHeap []cand

func (m minHeap) Len() int           { return len(m) }
func (m minHeap) Less(i, j int) bool { return m[i].d < m[j].d }
func (m minHeap) Swap(i, j int)      { m[i], m[j] = m[j], m[i] }
func (m *minHeap) Push(x any)        { *m = append(*m, x.(cand)) }
func (m *minHeap) Pop() any          { o := *m; x := o[len(o)-1]; *m = o[:len(o)-1]; return x }

// maxHeap: melhores resultados até agora (pior no topo, para descartar).
type maxHeap struct{ minHeap }

func (m maxHeap) Less(i, j int) bool { return m.minHeap[i].d > m.minHeap[j].d }

// searchLayer devolve até ef candidatos ordenados do mais próximo ao mais distante.
func (h *HNSW) searchLayer(q []float32, eps []int, ef, l int) []cand {
	visited := map[int]bool{}
	cands := &minHeap{}
	res := &maxHeap{}
	for _, e := range eps {
		c := cand{e, h.dist(q, h.nodes[e].item.Vector)}
		visited[e] = true
		heap.Push(cands, c)
		heap.Push(res, c)
	}
	for cands.Len() > 0 {
		c := heap.Pop(cands).(cand)
		if res.Len() >= ef && c.d > res.minHeap[0].d {
			break
		}
		if l >= len(h.nodes[c.id].friends) {
			continue
		}
		for _, f := range h.nodes[c.id].friends[l] {
			if visited[f] {
				continue
			}
			visited[f] = true
			d := h.dist(q, h.nodes[f].item.Vector)
			if res.Len() < ef || d < res.minHeap[0].d {
				heap.Push(cands, cand{f, d})
				heap.Push(res, cand{f, d})
				if res.Len() > ef {
					heap.Pop(res)
				}
			}
		}
	}
	out := append([]cand(nil), res.minHeap...)
	sort.Slice(out, func(i, j int) bool { return out[i].d < out[j].d })
	return out
}

func (h *HNSW) closest(q []float32, ids []int, n int) []int {
	cs := make([]cand, len(ids))
	for i, id := range ids {
		cs[i] = cand{id, h.dist(q, h.nodes[id].item.Vector)}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].d < cs[j].d })
	out := make([]int, 0, n)
	for _, c := range h.selectNeighbors(cs, n) {
		out = append(out, c.id)
	}
	return out
}

// selectNeighbors é a heurística do artigo do HNSW: só aceita um candidato se
// ele estiver mais perto do nó do que de qualquer vizinho já escolhido. Isso
// espalha as ligações em direções diferentes e evita que clusters fiquem
// isolados. Vagas restantes são preenchidas com os descartados mais próximos.
func (h *HNSW) selectNeighbors(cands []cand, m int) []cand {
	var out, pruned []cand
	for _, c := range cands {
		if len(out) >= m {
			break
		}
		ok := true
		for _, r := range out {
			if h.dist(h.nodes[c.id].item.Vector, h.nodes[r.id].item.Vector) < c.d {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, c)
		} else {
			pruned = append(pruned, c)
		}
	}
	for _, c := range pruned {
		if len(out) >= m {
			break
		}
		out = append(out, c)
	}
	return out
}

// Search faz a busca aproximada. Com filtro, amplia ef e filtra depois; se
// não sobrar o suficiente, cai para varredura exata nos itens filtrados.
func (h *HNSW) Search(q []float32, k int, filter map[string]string) ([]Result, error) {
	if h.entry < 0 {
		return nil, nil
	}
	q = Normalized(q)
	ef := max(h.EfSearch, k)
	if len(filter) > 0 {
		ef = max(ef, k*10)
	}
	ep := h.entry
	for l := h.maxLevel; l > 0; l-- {
		ep = h.greedy(q, ep, l)
	}
	var rs []Result
	for _, c := range h.searchLayer(q, []int{ep}, ef, 0) {
		it := h.nodes[c.id].item
		if matches(it.Meta, filter) {
			rs = append(rs, Result{it, 1 - c.d})
		}
	}
	if len(rs) < k && len(filter) > 0 {
		f := NewFlat()
		for _, n := range h.nodes {
			if matches(n.item.Meta, filter) {
				f.Upsert(n.item)
			}
		}
		return f.Search(q, k, nil)
	}
	return rs[:min(k, len(rs))], nil
}
