package finetune

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
)

// Classifier é uma regressão logística multinomial (softmax) treinada sobre
// embeddings: o "modelo base" (embedder) fica congelado e só a última camada
// é ajustada — a mesma ideia de um fine-tuning leve (linear probing).
type Classifier struct {
	Labels   []string    `json:"labels"`
	Embedder string      `json:"embedder"`
	W        [][]float64 `json:"w"` // [classe][dimensão]
	B        []float64   `json:"b"`
}

// TrainConfig controla o treino por gradiente descendente.
type TrainConfig struct {
	Epochs int
	LR     float64
	L2     float64
	Seed   int64
}

func (c TrainConfig) withDefaults() TrainConfig {
	if c.Epochs == 0 {
		c.Epochs = 200
	}
	if c.LR == 0 {
		c.LR = 0.5
	}
	if c.L2 == 0 {
		c.L2 = 1e-4
	}
	return c
}

// Train ajusta pesos para X (embeddings) e y (índices de Labels). Devolve o
// classificador e a perda (cross-entropy média) de cada época.
func Train(X [][]float32, y []int, labels []string, cfg TrainConfig) (*Classifier, []float64) {
	cfg = cfg.withDefaults()
	dim, k := len(X[0]), len(labels)
	c := &Classifier{Labels: labels, W: make([][]float64, k), B: make([]float64, k)}
	for i := range c.W {
		c.W[i] = make([]float64, dim)
	}
	r := rand.New(rand.NewSource(cfg.Seed))
	order := r.Perm(len(X))
	var history []float64
	for ep := 0; ep < cfg.Epochs; ep++ {
		r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		loss := 0.0
		for _, n := range order {
			p := c.probs(X[n])
			loss -= math.Log(p[y[n]] + 1e-12)
			for j := 0; j < k; j++ {
				g := p[j]
				if j == y[n] {
					g -= 1
				}
				for d, x := range X[n] {
					c.W[j][d] -= cfg.LR * (g*float64(x) + cfg.L2*c.W[j][d])
				}
				c.B[j] -= cfg.LR * g
			}
		}
		history = append(history, loss/float64(len(X)))
	}
	return c, history
}

func (c *Classifier) probs(x []float32) []float64 {
	z := make([]float64, len(c.W))
	mx := math.Inf(-1)
	for j, w := range c.W {
		s := c.B[j]
		for d, v := range x {
			s += w[d] * float64(v)
		}
		z[j] = s
		mx = math.Max(mx, s)
	}
	sum := 0.0
	for j := range z {
		z[j] = math.Exp(z[j] - mx)
		sum += z[j]
	}
	for j := range z {
		z[j] /= sum
	}
	return z
}

// Predict devolve o rótulo mais provável e a confiança.
func (c *Classifier) Predict(x []float32) (string, float64) {
	p := c.probs(x)
	best := 0
	for j := range p {
		if p[j] > p[best] {
			best = j
		}
	}
	return c.Labels[best], p[best]
}

func (c *Classifier) Save(path string) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func LoadClassifier(path string) (*Classifier, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Classifier
	return &c, json.Unmarshal(b, &c)
}

// LabelIndex converte rótulos em índices de Labels.
func LabelIndex(ex []Example) []int {
	pos := map[string]int{}
	for i, l := range Labels {
		pos[l] = i
	}
	y := make([]int, len(ex))
	for i, e := range ex {
		y[i] = pos[e.Label]
	}
	return y
}

// Texts extrai os textos dos exemplos.
func Texts(ex []Example) []string {
	t := make([]string, len(ex))
	for i, e := range ex {
		t[i] = e.Text
	}
	return t
}
