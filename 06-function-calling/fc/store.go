package fc

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
)

// Order é um pedido do "banco de dados".
type Order struct {
	ID       string   `json:"id"`
	Customer string   `json:"customer"`
	Total    float64  `json:"total"`
	Status   string   `json:"status"`
	Items    []string `json:"items"`
	Reason   string   `json:"cancel_reason,omitempty"`
}

// Store é um banco em memória carregado de um JSON.
type Store struct {
	mu     sync.Mutex
	orders map[string]*Order
}

func LoadStore(path string) (*Store, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var list []*Order
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	s := &Store{orders: map[string]*Order{}}
	for _, o := range list {
		s.orders[o.ID] = o
	}
	return s, nil
}

func (s *Store) Order(id string) (Order, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[strings.ToUpper(id)]
	if !ok {
		return Order{}, false
	}
	return *o, true
}

// Registry cria as funções que o modelo pode chamar sobre este banco.
func (s *Store) Registry() *Registry {
	r := &Registry{}
	orderID := map[string]any{"type": "string", "description": "código do pedido no formato NT-0000", "pattern": `^NT-\d{4}$`}

	r.Register(Function{
		Name:        "get_order_status",
		Description: "Consulta status, itens e valor de um pedido",
		Parameters:  obj(map[string]any{"order_id": orderID}, "order_id"),
		Handler: func(_ context.Context, a map[string]any) (any, error) {
			o, ok := s.Order(a["order_id"].(string))
			if !ok {
				return nil, fmt.Errorf("pedido %s não existe", a["order_id"])
			}
			return o, nil
		},
	})
	r.Register(Function{
		Name:        "cancel_order",
		Description: "Cancela um pedido que ainda não foi enviado",
		Parameters: obj(map[string]any{
			"order_id": orderID,
			"reason":   map[string]any{"type": "string", "enum": []string{"arrependimento", "atraso", "defeito", "outro"}, "description": "motivo do cancelamento"},
		}, "order_id", "reason"),
		Handler: func(_ context.Context, a map[string]any) (any, error) {
			s.mu.Lock()
			defer s.mu.Unlock()
			o, ok := s.orders[a["order_id"].(string)]
			if !ok {
				return nil, fmt.Errorf("pedido %s não existe", a["order_id"])
			}
			if o.Status == "entregue" || o.Status == "em_transito" {
				return nil, fmt.Errorf("pedido %s já foi enviado (status %s); use devolução", o.ID, o.Status)
			}
			o.Status, o.Reason = "cancelado", a["reason"].(string)
			return map[string]any{"ok": true, "order_id": o.ID, "status": o.Status, "refund": o.Total}, nil
		},
	})
	r.Register(Function{
		Name:        "list_orders_by_customer",
		Description: "Lista os pedidos de um cliente pelo primeiro nome",
		Parameters:  obj(map[string]any{"customer": map[string]any{"type": "string", "minLength": 2}}, "customer"),
		Handler: func(_ context.Context, a map[string]any) (any, error) {
			s.mu.Lock()
			defer s.mu.Unlock()
			var out []Order
			for _, o := range s.orders {
				if strings.EqualFold(o.Customer, a["customer"].(string)) {
					out = append(out, *o)
				}
			}
			return map[string]any{"customer": a["customer"], "orders": out, "count": len(out)}, nil
		},
	})
	r.Register(Function{
		Name:        "calculate_shipping",
		Description: "Calcula o preço do frete e o prazo de entrega para um CEP e peso. Use sempre que perguntarem quanto custa o frete.",
		Parameters: obj(map[string]any{
			"cep":       map[string]any{"type": "string", "pattern": `^\d{5}-?\d{3}$`, "description": "CEP de destino, ex.: 01310-100"},
			"weight_kg": map[string]any{"type": "number", "minimum": 0.1, "maximum": 30, "description": "peso em kg"},
		}, "cep", "weight_kg"),
		Handler: func(_ context.Context, a map[string]any) (any, error) {
			return Shipping(a["cep"].(string), a["weight_kg"].(float64)), nil
		},
	})
	return r
}

// Shipping é a regra de frete: base por região (1º dígito do CEP) + R$ 4,50/kg.
func Shipping(cep string, kg float64) map[string]any {
	base, days := 15.0, 3
	switch cep[0] {
	case '4', '5', '6':
		base, days = 28, 7
	case '7':
		base, days = 22, 5
	case '8', '9':
		base, days = 18, 4
	}
	price := math.Round((base+4.5*kg)*100) / 100
	return map[string]any{"cep": cep, "weight_kg": kg, "price": price, "days": days}
}

func obj(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}
