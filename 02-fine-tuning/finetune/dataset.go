// Package finetune mostra o ciclo de fine-tuning: preparar e validar um
// dataset, exportá-lo no formato dos provedores (OpenAI, Gemini, Ollama),
// enviar um job de treino e — para rodar 100% local — treinar de verdade um
// classificador (regressão logística softmax) sobre embeddings.
package finetune

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
)

// Example é um exemplo rotulado de treino.
type Example struct {
	Text  string `json:"text"`
	Label string `json:"label"`
}

// Labels são as categorias aceitas.
var Labels = []string{"cobranca", "entrega", "tecnico", "cancelamento"}

// LabelDescriptions ajudam o LLM no zero-shot.
var LabelDescriptions = map[string]string{
	"cobranca":     "pagamento, cartão, boleto, pix, fatura, nota fiscal, cupom, estorno, cashback, valor cobrado",
	"entrega":      "transportadora, rastreio, prazo de entrega, endereço, pacote, caixa, entregador, retirada",
	"tecnico":      "defeito, não liga, bateria, tela, conexão, driver, bluetooth, aparelho com problema",
	"cancelamento": "cancelar pedido, desistir, devolver, encerrar conta, cancelar assinatura ou garantia",
}

// SystemPrompt é usado no dataset exportado e no modelo customizado do Ollama.
const SystemPrompt = `Você é a Nova, atendente da NovaTech Store. Classifique o ticket do cliente em uma
categoria (cobranca, entrega, tecnico, cancelamento) e responda SEMPRE em JSON:
{"categoria": "<categoria>", "resposta": "<resposta curta, calorosa, terminando com 💜>"}`

// BrandReply é a resposta "no tom da marca" que queremos ensinar ao modelo.
func BrandReply(label string) string {
	switch label {
	case "cobranca":
		return "Oi! Aqui é a Nova. Sinto muito pelo transtorno com o pagamento — já encaminhei para o time financeiro e você recebe um retorno em até 1 dia útil 💜"
	case "entrega":
		return "Oi! Aqui é a Nova. Já abri uma verificação com a transportadora e te aviso por SMS assim que tiver novidades da entrega 💜"
	case "tecnico":
		return "Oi! Aqui é a Nova. Vamos resolver isso juntos: nosso suporte técnico vai te chamar no WhatsApp com o passo a passo 💜"
	case "cancelamento":
		return "Oi! Aqui é a Nova. Que pena que você vai nos deixar! Seu cancelamento foi registrado e você recebe a confirmação por e-mail 💜"
	}
	return "Oi! Aqui é a Nova. Recebi sua mensagem e já vou te ajudar 💜"
}

// LoadJSONL lê um exemplo por linha.
func LoadJSONL(path string) ([]Example, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Example
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e Example
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, fmt.Errorf("linha %d: %w", n, err)
		}
		out = append(out, e)
	}
	return out, sc.Err()
}

// Issue é um problema encontrado na validação do dataset.
type Issue struct {
	Index int // -1 quando é um problema do dataset inteiro
	Msg   string
}

func (i Issue) String() string {
	if i.Index < 0 {
		return "dataset: " + i.Msg
	}
	return fmt.Sprintf("exemplo %d: %s", i.Index+1, i.Msg)
}

// Validate aplica as checagens que os provedores costumam exigir antes do treino.
func Validate(ex []Example, minPerLabel int) []Issue {
	var issues []Issue
	valid := map[string]bool{}
	for _, l := range Labels {
		valid[l] = true
	}
	seen := map[string]int{}
	count := map[string]int{}
	for i, e := range ex {
		t := strings.TrimSpace(e.Text)
		switch {
		case t == "":
			issues = append(issues, Issue{i, "texto vazio"})
		case len([]rune(t)) > 2000:
			issues = append(issues, Issue{i, "texto muito longo (>2000 caracteres)"})
		}
		if !valid[e.Label] {
			issues = append(issues, Issue{i, fmt.Sprintf("rótulo desconhecido %q", e.Label)})
		}
		key := strings.ToLower(t)
		if j, ok := seen[key]; ok {
			issues = append(issues, Issue{i, fmt.Sprintf("duplicado do exemplo %d", j+1)})
		}
		seen[key] = i
		count[e.Label]++
	}
	if len(ex) < 10 {
		issues = append(issues, Issue{-1, fmt.Sprintf("poucos exemplos (%d); a OpenAI exige ao menos 10", len(ex))})
	}
	for _, l := range Labels {
		if count[l] < minPerLabel {
			issues = append(issues, Issue{-1, fmt.Sprintf("rótulo %q tem %d exemplos (mínimo %d)", l, count[l], minPerLabel)})
		}
	}
	return issues
}

// Split separa treino e teste mantendo a proporção de cada rótulo (estratificado).
func Split(ex []Example, testRatio float64, seed int64) (train, test []Example) {
	by := map[string][]Example{}
	for _, e := range ex {
		by[e.Label] = append(by[e.Label], e)
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	r := rand.New(rand.NewSource(seed))
	for _, k := range keys {
		group := append([]Example(nil), by[k]...)
		r.Shuffle(len(group), func(i, j int) { group[i], group[j] = group[j], group[i] })
		nTest := int(float64(len(group))*testRatio + 0.5)
		test = append(test, group[:nTest]...)
		train = append(train, group[nTest:]...)
	}
	return train, test
}
