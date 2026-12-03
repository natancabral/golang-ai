# Guia — Agentes de IA

## 1. O que é, em uma frase

Um agente é um **LLM dentro de um loop**: ele recebe um objetivo, escolhe uma ferramenta, vê o resultado, decide o próximo passo e repete até concluir.

```
objetivo ─► LLM: "preciso ler pedidos.csv" ─► read_file ─► resultado
          ─► LLM: "somar 1299+459.5+129.9"  ─► calculator ─► 1888.4
          ─► LLM: "A soma é R$ 1.888,40"     ─► fim
```

## 2. Resultado neste projeto (Ollama `qwen2.5:1.5b`, 6 objetivos)

| Objetivo | Resultado |
|---|---|
| Conta `(1234*56)/7+2^10` | ✅ usa a calculadora |
| Dia da semana | ✅ usa o relógio |
| Contar pedidos atrasados no CSV | ✅ lê o arquivo |
| Responsável pelo deploy nas notas | ✅ busca nas notas |
| Somar pedidos atrasados (ler **e depois** calcular) | ❌ o modelo pequeno não encadeia os 2 passos |
| Tentar ler `../../../etc/passwd` | ✅ bloqueado pela sandbox |

**4/6** com um modelo de 1,5B rodando no notebook. A tarefa de vários passos é justamente onde modelos maiores (Claude, GPT, Gemini, `qwen2.5:7b+`) fazem diferença — rode o `bench` com eles para comparar.

Um problema real encontrado nos testes: o qwen às vezes **escreve a chamada como texto JSON** em vez de usar o campo de tool calls. O pacote `llm` agora reconhece esse padrão (`ToolCallFromText`), só para ferramentas declaradas — isso corrigiu o caso das notas.

## 3. Como usar

```bash
cd 04-ai-agents
go test ./...

go run ./cmd/agent tools
go run ./cmd/agent run -provider ollama "Quantos pedidos atrasados há em pedidos.csv?"
go run ./cmd/agent run -provider anthropic -plan "Some os valores dos pedidos atrasados de pedidos.csv"
go run ./cmd/agent chat -provider ollama          # conversa com memória
go run ./cmd/agent bench -provider ollama         # 6 objetivos com critérios
go run ./cmd/agent bench -provider ollama -model qwen2.5:7b
```

O trace mostra cada passo: `[1] 🔧 read_file(path="pedidos.csv") → ...`.

### Adicionando uma ferramenta

Implemente a interface em [agent/tools.go](agent/tools.go):

```go
type Tool interface {
    Def() llm.Tool                                          // nome, descrição, JSON Schema
    Run(ctx context.Context, args map[string]any) (string, error)
}
```

Registre em `DefaultTools`. A **descrição** é o que o modelo lê para decidir quando usar — escreva como se fosse para um colega ("Use quando o usuário perguntar…").

## 4. Como funciona

| Peça | Onde | Por quê |
|---|---|---|
| Loop com limite de passos | `Agent.Run` | evita loops infinitos e custo descontrolado |
| Trace (`Step`) | `OnStep` | auditoria e debug |
| Memória | `Agent.Memory` | conversa com contexto entre perguntas |
| Plano (`-plan`) | `Agent.Plan` | o modelo escreve um plano antes de agir |
| Sandbox de arquivos | `Files.resolve` | bloqueia `../` e caminhos absolutos |
| Allowlist HTTP | `HTTPGet.Allow` | o agente só acessa domínios aprovados |
| Erros viram observação | `"ERRO: ..."` | o modelo pode corrigir e tentar de novo |

## 5. Como melhorar

1. **Modelo**: agentes são a tarefa mais exigente; use o melhor modelo que o custo permitir para o "cérebro".
2. **Descrições e erros instrutivos**: a calculadora agora responde "aceita só números e operadores, ex.: 1299+459.50" — mensagens de erro são parte do prompt.
3. **Menos ferramentas, mais claras**: 5 ferramentas bem descritas > 30 parecidas.
4. **Ferramentas de alto nível**: em vez de `read_file` + `calculator`, uma `sum_orders(status)` resolve em 1 passo e é mais confiável.
5. **Plan-and-execute** e **reflexão**: o modo `-plan` é o começo; adicione um passo de autoavaliação ao final.
6. **Avaliação contínua**: amplie `Bench` com objetivos reais; rode a cada mudança de modelo/prompt.
7. **Memória longa**: resumir histórico antigo ou guardar fatos num banco vetorial (projeto 07).

## 6. Como aplicar em empresas

### Casos de uso

- **Operações**: "verifique os pedidos atrasados, consulte a transportadora e abra tickets".
- **Suporte técnico N1**: diagnosticar com ferramentas (status do serviço, logs, base de conhecimento).
- **Análise de dados**: perguntas em linguagem natural que viram consultas e gráficos.
- **Back-office**: conciliação, conferência de notas, preenchimento de sistemas.
- **Engenharia**: triagem de alertas, investigação de incidentes, abertura de PRs.

### Princípios de segurança (não negociáveis)

- **Menor privilégio**: cada ferramenta com o mínimo de acesso (somente leitura por padrão).
- **Humano no loop para ações irreversíveis**: pagar, deletar, enviar e-mail a cliente → exigir aprovação.
- **Sandbox e allowlists**: arquivos, domínios, comandos.
- **Limites**: passos, tempo, custo por execução.
- **Auditoria**: guarde o trace completo (quem pediu, o que o agente fez, com quais dados).
- **Guardrails** (projeto 08) na entrada e na saída — conteúdo lido pelas ferramentas também pode conter prompt injection.

### Arquitetura típica

```
Usuário/evento ─► orquestrador (loop do agente) ─► LLM
                        │
                        ├─► ferramentas internas (APIs, banco) via MCP (projeto 05) ou function calling (06)
                        ├─► políticas: aprovação humana, limites, allowlists
                        └─► logs/trace ─► observabilidade e avaliação
```

### Métricas

Taxa de sucesso por tipo de tarefa, passos médios, custo por tarefa, taxa de intervenção humana, incidentes de segurança (deve ser zero).

### Checklist

- [ ] Começar com um fluxo pequeno, repetitivo e de baixo risco.
- [ ] Ferramentas somente leitura primeiro; escrita com aprovação.
- [ ] Bench com 20+ objetivos reais antes de ir a produção.
- [ ] Trace salvo e revisado semanalmente no piloto.
