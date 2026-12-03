# 03 — Prompt Engineering

**Problema:** respostas ruins sem mudar o modelo.
**Solução:** estruturar as instruções. Cada técnica é um template (`text/template`) + parser da resposta:

| Técnica | Ideia |
|---|---|
| zero-shot | só a instrução |
| few-shot | exemplos resolvidos no prompt |
| role/system | persona especialista no system prompt |
| chain-of-thought | "pense passo a passo" + `Resposta: X` na última linha |
| json estruturado | saída JSON com campo `answer` |
| self-consistency | CoT 5× com temperatura 0.7 + voto majoritário |

`data/tasks.jsonl` tem 16 tarefas com gabarito (8 de matemática com pegadinhas, 8 de sentimento com ironia).

## Rodar

```bash
go run ./cmd/prompteng list
go run ./cmd/prompteng show -technique few-shot -kind sentiment      # veja o prompt gerado
go run ./cmd/prompteng run -provider ollama -technique chain-of-thought -kind math "Quanto é 15% de 240 menos 7?"
go run ./cmd/prompteng compare -provider ollama -v                    # tabela de acerto por técnica
go run ./cmd/prompteng compare -provider anthropic -kind math
```

Adicione tarefas em `data/tasks.jsonl` ou técnicas em [prompt/prompt.go](prompt/prompt.go).
