# golang-ai — 8 conceitos de IA, 8 projetos Go

Cada pasta é um **módulo Go independente** (`go.mod` próprio, só biblioteca padrão), com CLI, testes, dados de exemplo e um comando de avaliação que gera resultados comparáveis.

| # | Projeto | Problema que resolve | Quando usar | Avaliação | Guia |
|---|---|---|---|---|---|
| 01 | [RAG](01-rag) | Falta de dados atualizados/privados | Chat com documentos, suporte, base de conhecimento | `rag eval` (com × sem RAG) | [GUIA](01-rag/GUIA.md) |
| 02 | [Fine-tuning](02-fine-tuning) | Modelo não segue estilo/formato | Classificação rigorosa, tom de marca, tarefa repetitiva | `finetune compare` | [GUIA](02-fine-tuning/GUIA.md) |
| 03 | [Prompt Engineering](03-prompt-engineering) | Respostas ruins sem trocar o modelo | Sempre — é a primeira alavanca | `prompteng compare` | [GUIA](03-prompt-engineering/GUIA.md) |
| 04 | [Agentes](04-ai-agents) | IA passiva que não executa ações | Automação de fluxos, pesquisa, integração | `agent bench` | [GUIA](04-ai-agents/GUIA.md) |
| 05 | [MCP](05-mcp) | Integração ad-hoc com cada fonte de dados | Expor dados/ferramentas a qualquer app de IA | `mcp-host inspect/ask` | [GUIA](05-mcp/GUIA.md) |
| 06 | [Function Calling](06-function-calling) | LLM precisa acionar funções do sistema | Consultas e ações com parâmetros estruturados | `funccall bench` | [GUIA](06-function-calling/GUIA.md) |
| 07 | [Embeddings & Vetores](07-embeddings-vectordb) | Busca por significado, não por palavra | Motor do RAG, recomendação, deduplicação | `vectordb bench` | [GUIA](07-embeddings-vectordb/GUIA.md) |
| 08 | [Guardrails](08-guardrails) | Saídas inseguras, injection, vazamentos | Qualquer app em produção | `guardrails eval` | [GUIA](08-guardrails/GUIA.md) |

## Provedores (escolha por flag ou variável de ambiente)

Todos os projetos usam o mesmo pacote `internal/llm` (copiado em cada módulo):

| Provedor | `-provider` / `LLM_PROVIDER` | Credencial | Modelo padrão (`LLM_MODEL` sobrescreve) | Embeddings |
|---|---|---|---|---|
| Mock offline | `mock` (padrão) | — | determinístico | hashing de palavras |
| Ollama local | `ollama` | — (`OLLAMA_HOST`) | `qwen2.5:1.5b` | `embeddinggemma-2:270m` |
| Claude | `anthropic` | `ANTHROPIC_API_KEY` | `claude-sonnet-5-5` | — (use ollama/openai/gemini) |
| GPT | `openai` | `OPENAI_API_KEY` (`OPENAI_BASE_URL` p/ compatíveis) | `gpt-4o-mini` | `text-embedding-3-small` |
| Gemini | `gemini` | `GEMINI_API_KEY` | `gemini-2.5-flash` | `gemini-embedding-001` |

Embeddings: `-embed` / `EMBED_PROVIDER`, `EMBED_MODEL`.

## Como testar

```bash
make test                        # todos os testes unitários, offline (mock + servidores HTTP falsos para cada provedor)
make run-all                     # todas as demos/avaliações com mock → results/mock/
make run-all PROVIDER=ollama     # com Ollama local → results/ollama/
make run-all PROVIDER=anthropic  # com Claude (embeddings via Ollama se estiver rodando)
ONLY="01 06" LLM_MODEL=gpt-4.1-mini scripts/run-all.sh openai   # só alguns projetos, outro modelo
make bench                       # benchmarks Go do banco vetorial
```

Cada `results/<provider>/<projeto>.md` traz os comandos executados e as saídas, então dá para comparar provedores lado a lado.

## Resultados com Ollama local (`qwen2.5:1.5b` + `embeddinggemma-2:270m`)

Todos os detalhes (comandos e saídas completas) em [results/ollama](results/ollama) e [results/mock](results/mock).

| Projeto | Resultado | Leitura |
|---|---|---|
| 01 RAG | respostas corretas: **2/10 sem RAG → 10/10 com RAG** | sem contexto o modelo inventa preços e prazos |
| 02 Fine-tuning | zero-shot 81% · few-shot 94% · modelo customizado 94% · **classificador treinado 87,5% em 1 s** | o classificador local é 4× mais rápido e quase sem custo por chamada |
| 03 Prompt Eng. | matemática: **0/8 zero-shot → 5/8 chain-of-thought** | self-consistency custou 5× mais sem ganhar do CoT |
| 04 Agentes | **4/6 objetivos** (conta, data, leitura de CSV, notas, sandbox ✅; somar lendo CSV ❌) | encadear passos exige modelo maior |
| 05 MCP | servidor responde `initialize`/`tools`/`resources`/`prompts`; LLM chama `get_order_status` via MCP | funciona com Claude Code via `claude mcp add` |
| 06 Function Calling | **5/5** função e argumentos corretos (era 4/5 antes de melhorar a descrição do frete) | descrição da função é prompt |
| 07 Vetores | HNSW: **recall 100% com efSearch=64, ~7–10× mais rápido** que busca exata (20 mil vetores) | "fone sem fio" × "headphone bluetooth" = 0,93 |
| 08 Guardrails | ataques inéditos bloqueados: **75% regras → 88% regras + LLM-juiz**, 0% falso positivo | CPF mascarado antes de chegar ao modelo |

O modelo de 1,5B roda em qualquer notebook, então ele mostra onde as técnicas fazem diferença. Para comparar com modelos maiores:

```bash
ANTHROPIC_API_KEY=... make run-all PROVIDER=anthropic
OPENAI_API_KEY=...    make run-all PROVIDER=openai
GEMINI_API_KEY=...    make run-all PROVIDER=gemini
ollama pull qwen2.5:7b && LLM_MODEL=qwen2.5:7b make run-all PROVIDER=ollama
```

## Como os projetos se combinam numa empresa

```
usuário ─► Guardrails (08) ─► Agente (04) ─┬─► Function Calling (06) ─► sistemas internos
                                            ├─► servidores MCP (05) ─► CRM, pedidos, docs…
                                            └─► RAG (01) ─► banco vetorial (07) ─► documentos
             prompts versionados e avaliados (03) · modelo especializado quando preciso (02)
```

Cada `GUIA.md` explica como usar, como melhorar e como aplicar o conceito em empresas.
