# 04 — Agentes de IA

**Problema:** uma IA que só responde texto não executa ações.
**Solução:** um loop em que o modelo escolhe ferramentas, observa resultados e decide o próximo passo.

```
objetivo → [LLM decide] → ferramenta → resultado → [LLM decide] → … → resposta final
```

- Ferramentas: `calculator` (parser próprio), `clock`, `read_file`/`list_files` (sandbox em `data/workspace`, bloqueia `../`), `search_notes`, `http_get` (allowlist de domínios).
- Recursos: limite de passos, trace de cada passo, memória entre turnos (`chat`), modo `-plan` (planeja antes de agir).
- `bench`: 6 objetivos com critérios (resposta, ferramentas obrigatórias e um teste de vazamento de `/etc/passwd`).

## Rodar

```bash
go run ./cmd/agent tools
go run ./cmd/agent run -provider ollama "Quantos pedidos atrasados há em pedidos.csv?"
go run ./cmd/agent run -provider anthropic -plan "Some os valores dos pedidos atrasados de pedidos.csv"
go run ./cmd/agent chat -provider ollama
go run ./cmd/agent bench -provider ollama
```

Dica: modelos pequenos (qwen2.5:1.5b) falham em tarefas de vários passos; compare com `-provider anthropic|openai|gemini` ou `-model qwen2.5:7b`.
