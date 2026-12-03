# Function Calling — provider `mock`, embeddings `ollama`

_Gerado em 2026-12-02 15:58_

```
$ go run ./cmd/funccall bench -provider mock
```

## Function Calling — `mock`

Função correta: 4/5 · Argumentos corretos e válidos: 2/5

| Pergunta | Esperado | Chamadas do modelo | Função | Args | Resposta |
|---|---|---|---|---|---|
| Qual o status do pedido NT-1002? | get_order_status | `get_order_status(map[order_id:NT-1002])` | ✅ | ✅ | [mock] Resultado das ferramentas: {"id":"NT-1002","customer":"Diego","total":1299,"status":"atrasado","items":["Smartwat… |
| Quanto custa o frete para o CEP 01310-100 de um pacote de 2,5 kg? | calculate_shipping | `calculate_shipping(map[cep:Quanto custa o frete para o CEP 01310-100 de um pacote de 2,5 kg? weight_kg:1310])` ⚠️ cep: "Quanto custa o frete para o CEP 01310-100 de um pacote de 2,5 kg?" não casa com ^\d{5}-?\d{3}$; weight_kg: 1310 > máximo 30 | ✅ | ❌ | [mock] Resultado das ferramentas: ERRO de validação/execução: cep: "Quanto custa o frete para o CEP 01310-100 de um paco… |
| Quero cancelar o pedido NT-1003 porque me arrependi da compra. | cancel_order | `get_order_status(map[order_id:NT-1003])` | ❌ | ❌ | [mock] Resultado das ferramentas: {"id":"NT-1003","customer":"Elisa","total":89.9,"status":"processando","items":["Cabo … |
| Quais pedidos a cliente Carla tem? | list_orders_by_customer | `list_orders_by_customer(map[customer:Quais pedidos a cliente Carla tem?])` | ✅ | ❌ | [mock] Resultado das ferramentas: {"count":0,"customer":"Quais pedidos a cliente Carla tem?","orders":null} |
| Qual é a capital da França? | (nenhuma) |  | ✅ | ✅ | [mock] Não tenho informação suficiente para responder: Qual é a capital da França? |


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
