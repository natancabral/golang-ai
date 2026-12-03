package fc

import (
	"context"
	"strings"
	"testing"

	"funccall/internal/llm"
)

func store(t *testing.T) *Store {
	t.Helper()
	s, err := LoadStore("../data/orders.json")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestValidate(t *testing.T) {
	reg := store(t).Registry()
	ship, _ := reg.Get("calculate_shipping")
	cases := []struct {
		args map[string]any
		want string // "" = válido
	}{
		{map[string]any{"cep": "01310-100", "weight_kg": 2.5}, ""},
		{map[string]any{"cep": "01310100", "weight_kg": "2,5"}, ""}, // string numérica é convertida
		{map[string]any{"cep": "123", "weight_kg": 1.0}, "não casa"},
		{map[string]any{"cep": "01310-100", "weight_kg": 99.0}, "máximo"},
		{map[string]any{"cep": "01310-100"}, "weight_kg: obrigatório"},
		{map[string]any{"cep": "01310-100", "weight_kg": 1.0, "x": 1}, "não permitida"},
		{map[string]any{"cep": "01310-100", "weight_kg": "pesado"}, "deveria ser número"},
	}
	for _, c := range cases {
		errs := strings.Join(Validate(c.args, ship.Parameters), "; ")
		if (c.want == "") != (errs == "") || !strings.Contains(errs, c.want) {
			t.Errorf("Validate(%v) = %q, quer %q", c.args, errs, c.want)
		}
	}
	cancel, _ := reg.Get("cancel_order")
	if errs := Validate(map[string]any{"order_id": "NT-1003", "reason": "tédio"}, cancel.Parameters); len(errs) != 1 || !strings.Contains(errs[0], "não está em") {
		t.Errorf("enum deveria falhar: %v", errs)
	}
}

func TestDispatch(t *testing.T) {
	ctx := context.Background()
	s := store(t)
	reg := s.Registry()
	c := reg.Dispatch(ctx, llm.ToolCall{Name: "cancel_order", Args: map[string]any{"order_id": "NT-1003", "reason": "arrependimento"}})
	if len(c.Errors) > 0 || !strings.Contains(c.Result, `"refund":89.9`) {
		t.Fatalf("cancelamento = %+v", c)
	}
	if o, _ := s.Order("NT-1003"); o.Status != "cancelado" {
		t.Fatalf("status não mudou: %+v", o)
	}
	// regra de negócio: pedido em trânsito não pode ser cancelado
	c = reg.Dispatch(ctx, llm.ToolCall{Name: "cancel_order", Args: map[string]any{"order_id": "NT-1004", "reason": "atraso"}})
	if len(c.Errors) == 0 || !strings.Contains(c.Errors[0], "já foi enviado") {
		t.Fatalf("esperava erro de regra: %+v", c)
	}
	if c := reg.Dispatch(ctx, llm.ToolCall{Name: "drop_table"}); len(c.Errors) == 0 {
		t.Fatal("função inexistente deveria falhar")
	}
	if !strings.Contains(c.Message("x").Content, "Corrija") {
		t.Fatal("erro deveria orientar o modelo a corrigir")
	}
	c = reg.Dispatch(ctx, llm.ToolCall{Name: "list_orders_by_customer", Args: map[string]any{"customer": "carla"}})
	if !strings.Contains(c.Result, `"count":2`) {
		t.Fatalf("lista = %s", c.Result)
	}
}

func TestShipping(t *testing.T) {
	if r := Shipping("01310-100", 2); r["price"] != 24.0 || r["days"] != 3 {
		t.Errorf("SP = %v", r)
	}
	if r := Shipping("50000-000", 1); r["price"] != 32.5 || r["days"] != 7 {
		t.Errorf("NE = %v", r)
	}
}

// O modelo erra o formato do ID, recebe o erro de validação e corrige.
func TestRunSelfCorrection(t *testing.T) {
	step := 0
	m := llm.NewMock()
	m.Responder = func(req llm.Request) llm.Response {
		step++
		switch step {
		case 1:
			return llm.Response{ToolCalls: []llm.ToolCall{{ID: "a", Name: "get_order_status", Args: map[string]any{"order_id": "1002"}}}}
		case 2:
			if !strings.Contains(req.Messages[len(req.Messages)-1].Content, "não casa") {
				t.Errorf("modelo deveria receber o erro de validação: %+v", req.Messages)
			}
			return llm.Response{ToolCalls: []llm.ToolCall{{ID: "b", Name: "get_order_status", Args: map[string]any{"order_id": "NT-1002"}}}}
		}
		return llm.Response{Text: "Seu pedido está atrasado."}
	}
	res, err := Run(context.Background(), m, store(t).Registry(), "status do 1002", 4)
	if err != nil || len(res.Calls) != 2 || len(res.Calls[0].Errors) == 0 || res.Calls[1].Result == "" || res.Rounds != 3 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestProviderFormats(t *testing.T) {
	f, _ := store(t).Registry().Get("get_order_status")
	if ProviderFormat(f, "anthropic").(map[string]any)["input_schema"] == nil {
		t.Error("anthropic usa input_schema")
	}
	if ProviderFormat(f, "openai").(map[string]any)["type"] != "function" {
		t.Error("openai usa type=function")
	}
}

func TestBenchMockPicksStatusFunction(t *testing.T) {
	rows := RunBench(context.Background(), func(q string) (Result, error) {
		return Run(context.Background(), llm.NewMock(), store(t).Registry(), q, 3)
	})
	if !rows[0].OKFunc || !rows[0].OKArgs {
		t.Errorf("mock deveria acertar get_order_status: %+v", rows[0].Result.Calls)
	}
}
