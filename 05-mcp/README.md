# 05 — MCP (Model Context Protocol)

**Problema:** cada app de IA precisa de integrações próprias com cada fonte de dados.
**Solução:** um protocolo padrão (JSON-RPC 2.0 via stdio) — escreva o servidor uma vez e use em qualquer host (Claude Code, Claude Desktop, Cursor, este `mcp-host`…).

Implementação própria, sem dependências:

- [mcp/server.go](mcp/server.go): `initialize`, `ping`, `tools/list|call`, `resources/list|read`, `prompts/list|get`, erros JSON-RPC.
- [mcp/client.go](mcp/client.go): cliente com requisições concorrentes, sobre pipes ou subprocesso.
- [novatech/](novatech/novatech.go): servidor de exemplo — tools `get_order_status`, `list_late_orders`, `get_weather`; resources (arquivos de `data/files`); prompt `resposta_cliente`.
- [host/](host/host.go): liga as tools do MCP a um LLM (o "host").

## Rodar

```bash
go build -o bin/mcp-server ./cmd/mcp-server && go build -o bin/mcp-host ./cmd/mcp-host
./bin/mcp-host inspect -server ./bin/mcp-server
./bin/mcp-host call -server ./bin/mcp-server get_order_status '{"order_id":"NT-1002"}'
./bin/mcp-host read -server ./bin/mcp-server file:///politicas.txt
./bin/mcp-host ask -server ./bin/mcp-server -provider ollama "Quais pedidos estão atrasados?"
# protocolo "na mão":
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./bin/mcp-server
```

### Usar no Claude Code

```bash
claude mcp add novatech -- "$(pwd)/bin/mcp-server" -data "$(pwd)/data"
```

O `mcp-host` também conversa com servidores de terceiros: `-server "npx -y @modelcontextprotocol/server-everything"`.
