# Function Calling — provider `ollama`, embeddings `ollama`

_Gerado em 2026-12-02 16:10_

```
$ go run ./cmd/funccall bench -provider ollama
```

## Function Calling — `ollama/qwen2.5:1.5b`

Função correta: 5/5 · Argumentos corretos e válidos: 5/5

| Pergunta | Esperado | Chamadas do modelo | Função | Args | Resposta |
|---|---|---|---|---|---|
| Qual o status do pedido NT-1002? | get_order_status | `get_order_status(map[order_id:NT-1002])` | ✅ | ✅ | O pedido NT-1002 está atrasado. O valor total é de R$ 1.299,00. Os itens são um Smartwatch e um Carregador. |
| Quanto custa o frete para o CEP 01310-100 de um pacote de 2,5 kg? | calculate_shipping | `calculate_shipping(map[cep:01310-100 weight_kg:2.5])` | ✅ | ✅ | O frete para o CEP 01310-100 com um pacote de 2,5 kg custará R$ 26.25. |
| Quero cancelar o pedido NT-1003 porque me arrependi da compra. | cancel_order | `cancel_order(map[order_id:NT-1003 reason:arrependimento])` | ✅ | ✅ | O pedido NT-1003 foi cancelado com sucesso. O valor da devolução foi de R$ 89,90. |
| Quais pedidos a cliente Carla tem? | list_orders_by_customer | `list_orders_by_customer(map[customer:Carla])` | ✅ | ✅ | A cliente Carla tem dois pedidos pendentes. O primeiro é um pedido de 349.90 reais, entregue, com itens: Fone Bluetooth.… |
| Qual é a capital da França? | (nenhuma) |  | ✅ | ✅ | A capital da França é Paris. |


```
$ go run ./cmd/funccall call calculate_shipping {"cep":"123","weight_kg":50}
```

{
  "name": "calculate_shipping",
  "args": {
    "cep": "123",
    "weight_kg": 50
  },
  "errors": [
    "cep: \"123\" não casa com ^\\d{5}-?\\d{3}$",
    "weight_kg: 50 \u003e máximo 30"
  ]
}
