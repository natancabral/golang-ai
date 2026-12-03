// Package novatech monta o servidor MCP de exemplo da NovaTech Store:
// pedidos (tools), arquivos internos (resources) e um template (prompt).
package novatech

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"strings"

	"mcp/mcp"
)

type Order struct {
	ID       string  `json:"id"`
	Customer string  `json:"customer"`
	Total    float64 `json:"total"`
	Status   string  `json:"status"`
	ETA      string  `json:"eta"`
}

func schema(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required}
}

// New cria o servidor lendo dados de dataDir (orders.json e files/).
func New(dataDir string) (*mcp.Server, error) {
	b, err := os.ReadFile(filepath.Join(dataDir, "orders.json"))
	if err != nil {
		return nil, err
	}
	var orders []Order
	if err := json.Unmarshal(b, &orders); err != nil {
		return nil, err
	}
	find := func(id string) (Order, bool) {
		id = strings.ToUpper(strings.TrimSpace(id))
		for _, o := range orders {
			if o.ID == id {
				return o, true
			}
		}
		return Order{}, false
	}

	s := mcp.NewServer("novatech-mcp", "1.0.0")
	s.Instructions = "Servidor da NovaTech Store: consulte pedidos, clima para entregas e documentos internos."

	s.AddTool(mcp.Tool{
		Name:        "get_order_status",
		Description: "Consulta o status, valor e previsão de entrega de um pedido pelo código (ex.: NT-1002)",
		InputSchema: schema(map[string]any{"order_id": map[string]any{"type": "string", "description": "código do pedido, ex.: NT-1002"}}, "order_id"),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			o, ok := find(fmt.Sprint(args["order_id"]))
			if !ok {
				return "", fmt.Errorf("pedido %v não encontrado", args["order_id"])
			}
			b, _ := json.Marshal(o)
			return string(b), nil
		},
	})
	s.AddTool(mcp.Tool{
		Name:        "list_late_orders",
		Description: "Lista todos os pedidos atrasados",
		InputSchema: schema(map[string]any{}),
		Handler: func(context.Context, map[string]any) (string, error) {
			var late []Order
			for _, o := range orders {
				if o.Status == "atrasado" {
					late = append(late, o)
				}
			}
			b, _ := json.Marshal(late)
			return string(b), nil
		},
	})
	s.AddTool(mcp.Tool{
		Name:        "get_weather",
		Description: "Previsão do tempo (simulada) de uma cidade, útil para estimar atrasos de entrega",
		InputSchema: schema(map[string]any{"city": map[string]any{"type": "string"}}, "city"),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			city := fmt.Sprint(args["city"])
			h := fnv.New32a()
			h.Write([]byte(strings.ToLower(city)))
			n := h.Sum32()
			conds := []string{"ensolarado", "nublado", "chuva forte", "garoa"}
			return fmt.Sprintf(`{"city":%q,"temp_c":%d,"condition":%q}`, city, 18+int(n%15), conds[n%4]), nil
		},
	})

	files, _ := filepath.Glob(filepath.Join(dataDir, "files", "*"))
	for _, f := range files {
		f := f
		mime := "text/plain"
		if filepath.Ext(f) == ".md" {
			mime = "text/markdown"
		}
		s.AddResource(mcp.Resource{
			URI: "file:///" + filepath.Base(f), Name: filepath.Base(f), MimeType: mime,
			Description: "documento interno",
			Read: func() (string, error) {
				b, err := os.ReadFile(f)
				return string(b), err
			},
		})
	}

	s.AddPrompt(mcp.Prompt{
		Name: "resposta_cliente", Description: "Gera uma resposta educada para o cliente sobre um pedido",
		Arguments: []mcp.PromptArgument{{Name: "order_id", Required: true}, {Name: "tom", Description: "formal ou casual"}},
		Get: func(a map[string]string) (string, error) {
			tom := a["tom"]
			if tom == "" {
				tom = "casual"
			}
			return fmt.Sprintf("Use a ferramenta get_order_status para o pedido %s e escreva uma resposta %s ao cliente explicando a situação.", a["order_id"], tom), nil
		},
	})
	return s, nil
}
