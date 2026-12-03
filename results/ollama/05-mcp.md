# MCP — provider `ollama`, embeddings `ollama`

_Gerado em 2026-12-02 16:10_

```
$ ./bin/mcp-host inspect -server ./bin/mcp-server
```

conectado a novatech-mcp 1.0.0 (protocolo 2025-06-18)
TOOLS:
  get_order_status   Consulta o status, valor e previsão de entrega de um pedido pelo código (ex.: NT-1002)  params={"order_id":{"description":"código do pedido, ex.: NT-1002","type":"string"}}
  get_weather        Previsão do tempo (simulada) de uma cidade, útil para estimar atrasos de entrega  params={"city":{"type":"string"}}
  list_late_orders   Lista todos os pedidos atrasados  params={}
RESOURCES:
  file:///politicas.txt      text/plain
  file:///roadmap.md         text/markdown
PROMPTS:
  resposta_cliente   Gera uma resposta educada para o cliente sobre um pedido

```
$ ./bin/mcp-host call -server ./bin/mcp-server list_late_orders
```

conectado a novatech-mcp 1.0.0 (protocolo 2025-06-18)
isError=false
[{"id":"NT-1002","customer":"Diego","total":1299,"status":"atrasado","eta":"2026-11-25"},{"id":"NT-1004","customer":"Fábio","total":459.5,"status":"atrasado","eta":"2026-11-27"}]

```
$ ./bin/mcp-host ask -server ./bin/mcp-server -provider ollama Qual o status do pedido NT-1004 e quando ele deveria ter chegado?
```

conectado a novatech-mcp 1.0.0 (protocolo 2025-06-18)
🔌 MCP tools/call get_order_status {"order_id":"NT-1004"} → {"id":"NT-1004","customer":"Fábio","total":459.5,"status":"atrasado","eta":"2026-11-27"}

O pedido NT-1004, de Fábio, tem status atrasado. Ele deveria ter chegado no dia 27 de novembro de 2026.
(ollama/qwen2.5:1.5b)

```
$ ./bin/mcp-host ask -server ./bin/mcp-server -provider ollama Quais pedidos estão atrasados e qual o valor total deles?
```

conectado a novatech-mcp 1.0.0 (protocolo 2025-06-18)

Para obter informações sobre pedidos atrasados e o valor total, preciso primeiro consultar os dados. Por favor, me informe o código do pedido.
(ollama/qwen2.5:1.5b)
