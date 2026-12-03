package fc

import (
	"context"
	"fmt"
	"io"
	"math"
	"strings"
)

// BenchCase verifica se o modelo escolhe a função e os argumentos certos.
type BenchCase struct {
	Question string
	Function string         // "" = não deveria chamar função
	Args     map[string]any // subconjunto esperado (strings comparadas sem caixa)
}

var Bench = []BenchCase{
	{"Qual o status do pedido NT-1002?", "get_order_status", map[string]any{"order_id": "NT-1002"}},
	{"Quanto custa o frete para o CEP 01310-100 de um pacote de 2,5 kg?", "calculate_shipping", map[string]any{"cep": "01310-100", "weight_kg": 2.5}},
	{"Quero cancelar o pedido NT-1003 porque me arrependi da compra.", "cancel_order", map[string]any{"order_id": "NT-1003", "reason": "arrependimento"}},
	{"Quais pedidos a cliente Carla tem?", "list_orders_by_customer", map[string]any{"customer": "Carla"}},
	{"Qual é a capital da França?", "", nil},
}

// BenchRow é o resultado de um caso.
type BenchRow struct {
	Case    BenchCase
	Result  Result
	Err     error
	OKFunc  bool
	OKArgs  bool
	Invalid int // chamadas rejeitadas pela validação
}

func RunBench(ctx context.Context, newRun func(q string) (Result, error)) []BenchRow {
	var rows []BenchRow
	for _, c := range Bench {
		res, err := newRun(c.Question)
		row := BenchRow{Case: c, Result: res, Err: err}
		for _, call := range res.Calls {
			if len(call.Errors) > 0 {
				row.Invalid++
			}
		}
		if c.Function == "" {
			row.OKFunc, row.OKArgs = len(res.Calls) == 0, len(res.Calls) == 0
		} else {
			for _, call := range res.Calls {
				if call.Name == c.Function {
					row.OKFunc = true
					if matchArgs(call.Args, c.Args) && len(call.Errors) == 0 {
						row.OKArgs = true
					}
				}
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func matchArgs(got, want map[string]any) bool {
	for k, w := range want {
		g, ok := got[k]
		if !ok {
			return false
		}
		gf, gok := g.(float64)
		wf, wok := w.(float64)
		if gok && wok {
			if math.Abs(gf-wf) > 1e-9 {
				return false
			}
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(fmt.Sprint(g)), fmt.Sprint(w)) {
			return false
		}
	}
	return true
}

func WriteBench(w io.Writer, title string, rows []BenchRow) {
	f, a := 0, 0
	for _, r := range rows {
		if r.OKFunc {
			f++
		}
		if r.OKArgs {
			a++
		}
	}
	fmt.Fprintf(w, "## %s\n\nFunção correta: %d/%d · Argumentos corretos e válidos: %d/%d\n\n", title, f, len(rows), a, len(rows))
	fmt.Fprintln(w, "| Pergunta | Esperado | Chamadas do modelo | Função | Args | Resposta |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|")
	for _, r := range rows {
		var calls []string
		for _, c := range r.Result.Calls {
			s := fmt.Sprintf("`%s(%v)`", c.Name, c.Args)
			if len(c.Errors) > 0 {
				s += " ⚠️ " + strings.Join(c.Errors, "; ")
			}
			calls = append(calls, s)
		}
		exp := r.Case.Function
		if exp == "" {
			exp = "(nenhuma)"
		}
		ans := r.Result.Answer
		if r.Err != nil {
			ans = "erro: " + r.Err.Error()
		}
		ans = strings.Join(strings.Fields(strings.ReplaceAll(ans, "|", "/")), " ")
		if rs := []rune(ans); len(rs) > 120 {
			ans = string(rs[:120]) + "…"
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s | %s | %s |\n", r.Case.Question, exp, strings.Join(calls, "<br>"), mark(r.OKFunc), mark(r.OKArgs), ans)
	}
	fmt.Fprintln(w)
}

func mark(b bool) string {
	if b {
		return "✅"
	}
	return "❌"
}
