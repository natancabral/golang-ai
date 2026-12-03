# Guia — MCP (Model Context Protocol)

## 1. O que é, em uma frase

MCP é um **padrão aberto (tipo "USB-C para IA")** para conectar modelos a dados e ferramentas: você escreve **um servidor** que expõe ferramentas, documentos e prompts, e qualquer aplicativo compatível (Claude Code, Claude Desktop, Cursor, VS Code, agentes próprios) passa a usá-lo.

Sem MCP: N aplicativos × M sistemas = N×M integrações. Com MCP: N + M.

## 2. O que este projeto tem

- **Protocolo implementado do zero em Go** (JSON-RPC 2.0, uma mensagem por linha via stdin/stdout): `initialize`, `ping`, `tools/list`, `tools/call`, `resources/list`, `resources/read`, `prompts/list`, `prompts/get`.
- **Servidor de exemplo (NovaTech)**: tools `get_order_status`, `list_late_orders`, `get_weather`; arquivos como resources; prompt `resposta_cliente`.
- **Host**: liga as tools do servidor a qualquer LLM (`-provider`).

Resultado com Ollama: o modelo chamou `get_order_status` via MCP e respondeu "O pedido NT-1004, de Fábio, está atrasado; deveria ter chegado em 27/11/2026". Na pergunta "quais pedidos estão atrasados?", o modelo de 1,5B pediu um código ao usuário em vez de chamar `list_late_orders` — com modelos maiores isso funciona; o servidor e o protocolo estão corretos (o `call` direto devolve a lista).

## 3. Como usar

```bash
cd 05-mcp
go test ./...
go build -o bin/mcp-server ./cmd/mcp-server
go build -o bin/mcp-host   ./cmd/mcp-host

./bin/mcp-host inspect -server ./bin/mcp-server                         # descobre tools/resources/prompts
./bin/mcp-host call    -server ./bin/mcp-server get_order_status '{"order_id":"NT-1002"}'
./bin/mcp-host read    -server ./bin/mcp-server file:///politicas.txt
./bin/mcp-host prompt  -server ./bin/mcp-server resposta_cliente '{"order_id":"NT-1002","tom":"formal"}'
./bin/mcp-host ask     -server ./bin/mcp-server -provider ollama "Qual o status do pedido NT-1004?"

# o protocolo "cru", sem cliente:
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./bin/mcp-server
# logs das requisições no stderr:
./bin/mcp-host inspect -server "./bin/mcp-server -v"
```

### Conectar no Claude Code / Claude Desktop

```bash
claude mcp add novatech -- "$(pwd)/bin/mcp-server" -data "$(pwd)/data"
# depois, no Claude Code: "quais pedidos da NovaTech estão atrasados?"
```

Claude Desktop (`claude_desktop_config.json`):

```json
{ "mcpServers": { "novatech": { "command": "/caminho/05-mcp/bin/mcp-server", "args": ["-data", "/caminho/05-mcp/data"] } } }
```

### Usar servidores de terceiros com este host

```bash
./bin/mcp-host inspect -server "npx -y @modelcontextprotocol/server-filesystem /tmp"
```

## 4. Como funciona

```
host (mcp-host / Claude Code)                 servidor (mcp-server)
  ── initialize {protocolVersion, clientInfo} ─►
  ◄─ {capabilities: tools, resources, prompts, serverInfo}
  ── notifications/initialized ──────────────► (sem resposta)
  ── tools/list ─────────────────────────────►
  ◄─ [{name, description, inputSchema}]
  LLM decide chamar get_order_status
  ── tools/call {name, arguments} ───────────►
  ◄─ {content:[{type:text, text}], isError}
```

| Arquivo | Papel |
|---|---|
| [mcp/protocol.go](mcp/protocol.go) | tipos do protocolo e códigos de erro |
| [mcp/server.go](mcp/server.go) | roteamento de métodos, validação de argumentos obrigatórios |
| [mcp/client.go](mcp/client.go) | cliente concorrente (várias requisições em paralelo, por id) |
| [novatech/novatech.go](novatech/novatech.go) | **onde você cria suas ferramentas** |
| [host/host.go](host/host.go) | ponte MCP → LLM |

Detalhes importantes: **stdout é exclusivo do protocolo** (logs vão para stderr); erro de negócio volta como `isError: true` (o modelo consegue reagir), e erro de protocolo como erro JSON-RPC.

## 5. Como melhorar

1. **Suas ferramentas**: em `novatech.go`, troque o JSON por consultas ao seu banco/API. Uma ferramenta = nome claro + descrição de quando usar + JSON Schema.
2. **Transporte HTTP** (Streamable HTTP) para servidores remotos compartilhados por vários usuários.
3. **Autenticação** (OAuth no transporte HTTP) e escopo por usuário.
4. **Notificações** (`notifications/tools/list_changed`), paginação, `resources/subscribe`.
5. **SDK oficial**: para produção, considere `github.com/modelcontextprotocol/go-sdk`; este projeto mostra o que acontece por baixo.
6. **Testes de contrato**: os testes em [host/host_test.go](host/host_test.go) usam pipes em memória — replique para cada ferramenta nova.

## 6. Como aplicar em empresas

### Ideia central

Crie **servidores MCP por domínio** (pedidos, CRM, RH, financeiro, observabilidade) mantidos pelos times donos dos sistemas. Qualquer assistente ou agente da empresa passa a usar esses dados sem nova integração.

### Exemplos

| Servidor MCP | Ferramentas | Quem usa |
|---|---|---|
| Pedidos | status, rastreio, cancelamento | atendimento, agentes de SAC |
| CRM | buscar cliente, histórico, oportunidades | vendas no Claude/Cursor |
| Engenharia | logs, métricas, deploys, incidentes | devs no Claude Code |
| Documentos | busca (RAG) em políticas e manuais | todos |
| BI | consultas SQL somente leitura pré-aprovadas | analistas |

### Segurança

- Servidores com **menor privilégio** e, se possível, **somente leitura**.
- Ferramentas de escrita exigem confirmação no host.
- Autenticação por usuário (não uma credencial global de "admin").
- Registro de auditoria de todo `tools/call`.
- Revise servidores MCP de terceiros como qualquer dependência: eles executam código na sua máquina.
- Conteúdo devolvido por ferramentas pode conter prompt injection — aplique guardrails (projeto 08).

### Checklist

- [ ] Escolher 1 sistema com alta demanda de consulta.
- [ ] Expor 3–5 ferramentas somente leitura com descrições claras.
- [ ] Testar com `mcp-host inspect/call` e com o Claude Code.
- [ ] Adicionar autenticação e auditoria antes de abrir para outros times.
