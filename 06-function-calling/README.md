# 06 — Function Calling (Tool Use)

**Problema:** o LLM precisa acionar funções do seu sistema (ex.: consultar um pedido no banco).
**Solução:** declarar funções com JSON Schema; o modelo devolve `{nome, argumentos}` em JSON; o sistema **valida**, executa e devolve o resultado.

- [fc/schema.go](fc/schema.go): validador (type, required, enum, pattern, min/max, minLength, additionalProperties) com coerção segura (`"2,5"` → `2.5`).
- [fc/registry.go](fc/registry.go): registro, despacho e o ciclo pergunta → chamada → validação → execução → resposta. Erros de validação voltam ao modelo para ele **se corrigir**.
- [fc/store.go](fc/store.go): "banco" de pedidos com `get_order_status`, `cancel_order` (regra: não cancela se já enviado), `list_orders_by_customer`, `calculate_shipping`.

## Rodar

```bash
go run ./cmd/funccall schemas -format anthropic      # mesma função no formato de cada API (openai|anthropic|gemini|ollama)
go run ./cmd/funccall call calculate_shipping '{"cep":"123","weight_kg":50}'   # veja a validação
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1003, me arrependi"
go run ./cmd/funccall bench -provider ollama         # escolheu a função certa? argumentos corretos?
```
