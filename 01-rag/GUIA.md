# Guia — RAG (Retrieval-Augmented Generation)

## 1. O que é, em uma frase

RAG é **buscar antes de responder**: em vez de confiar na "memória" do modelo, o sistema encontra os trechos relevantes nos documentos da empresa e entrega esses trechos ao LLM junto com a pergunta.

**Por que importa:** no teste deste projeto, o mesmo modelo acertou **2 de 10** perguntas sem RAG (inventando preços e prazos) e **10 de 10** com RAG.

| Sem RAG | Com RAG |
|---|---|
| "A garantia NovaCare custa R$ 199,90" ❌ (inventado) | "Custa 9% do valor do produto [garantia.md#0]" ✅ |

## 2. Como usar (passo a passo)

Pré-requisitos: Go 1.22+ e, para respostas reais, [Ollama](https://ollama.com) ou uma chave de API.

```bash
cd 01-rag

# 1) Testes offline (não precisa de nada instalado além do Go)
go test ./...

# 2) Baixe os modelos locais (uma vez)
ollama pull qwen2.5:1.5b
ollama pull embeddinggemma-2:270m

# 3) Indexe os documentos de data/docs
go run ./cmd/rag ingest -embed ollama

# 4) Veja o que a busca encontra (sem LLM)
go run ./cmd/rag search -embed ollama "frete grátis nordeste"

# 5) Pergunte, mostrando o contexto usado
go run ./cmd/rag ask -provider ollama -embed ollama -show-context "Posso devolver produto aberto?"

# 6) Compare com e sem RAG em 10 perguntas com gabarito
go run ./cmd/rag eval -provider ollama -embed ollama
```

Com provedores na nuvem:

```bash
export ANTHROPIC_API_KEY=...   # ou OPENAI_API_KEY / GEMINI_API_KEY
go run ./cmd/rag eval -provider anthropic -embed ollama
go run ./cmd/rag eval -provider openai -embed openai
go run ./cmd/rag eval -provider gemini -embed gemini
```

### Usando seus próprios documentos

1. Coloque arquivos `.md` ou `.txt` em uma pasta (ex.: `minha-base/`).
2. `go run ./cmd/rag ingest -docs minha-base -index minha-base/index.json -embed ollama`
3. `go run ./cmd/rag ask -docs minha-base -index minha-base/index.json -provider ollama "sua pergunta"`
4. Crie seu `eval.jsonl` (`{"question", "expect": ["palavra"], "doc": "arquivo.md"}`) e rode `eval -eval-file`.

Para PDF/DOCX, converta antes para texto (`pdftotext`, `pandoc`) — ou adicione um leitor em `Ingest`.

## 3. Como funciona por dentro

```
INDEXAÇÃO (uma vez)                              CONSULTA (a cada pergunta)
documentos .md/.txt                              pergunta
   │ SplitSentences: agrupa frases até ~60          │ embedding da pergunta
   │ palavras, repete 15 palavras (overlap)         ▼
   ▼                                             busca top-k por cosseno (+ palavra-chave se -hybrid)
chunks ──embedding──► vetores ──► index.json  ──►   │
                                                    ▼
                                    prompt = regras + CONTEXTO [arquivo#n] + PERGUNTA ──► LLM ──► resposta citada
```

| Arquivo | Responsabilidade |
|---|---|
| [rag/rag.go](rag/rag.go) | chunking, ingestão, busca (vetorial e híbrida), montagem do prompt, `Ask` |
| [rag/eval.go](rag/eval.go) | avaliação: recuperação (doc certo no top-k) e resposta (contém o esperado) |
| [cmd/rag/main.go](cmd/rag/main.go) | CLI: `ingest`, `search`, `ask`, `eval` |
| [internal/llm](internal/llm) | provedores (mock, Ollama, Claude, GPT, Gemini) e embeddings |

Decisões importantes:

- **Chunk por frases, não por palavras soltas**: evita cortar "21 dias" ao meio — no início do projeto o corte por palavras fazia o modelo responder com a frase errada.
- **Overlap**: uma informação na borda entre dois chunks aparece inteira em pelo menos um deles.
- **"Responda SOMENTE com o contexto, senão diga que não sabe"**: é o que transforma alucinação em "não sei".
- **Citação `[arquivo#n]`**: permite auditar de onde veio a resposta.

## 4. Como melhorar

Sempre meça antes e depois com `eval` — melhoria sem métrica é palpite.

| Problema observado | Alavanca | Como testar aqui |
|---|---|---|
| Doc certo não aparece no top-k | embeddings melhores, mais `-k`, busca híbrida | `eval -embed openai`, `-k 5`, `-hybrid 0.3` |
| Siglas/códigos (ex.: "NT-1002") não são achados | busca híbrida (palavra-chave pesa mais) | `-hybrid 0.5` |
| Contexto vem cortado | chunks maiores ou mais overlap | `-chunk 120 -overlap 30` |
| Modelo ignora o contexto | modelo maior, prompt mais rígido | `-provider anthropic`, edite `SystemPrompt` |
| Respostas longas e caras | menos `k`, chunks menores | compare tokens no `ask` |

Melhorias de nível seguinte (não implementadas, ótimos exercícios):

1. **Re-ranking**: buscar 20 trechos e pedir a um modelo (ou cross-encoder) para reordenar os 3 melhores.
2. **Query rewriting**: o LLM reescreve a pergunta ("e pra lá?" → "frete para o Nordeste") antes da busca — essencial em chat com histórico.
3. **Metadados e filtros**: filtrar por produto, data de vigência, área ou permissão do usuário.
4. **Banco vetorial de verdade**: trocar o `index.json` pelo projeto [07](../07-embeddings-vectordb) (HNSW/Qdrant) quando passar de dezenas de milhares de chunks.
5. **Avaliação com LLM-juiz**: medir fidelidade ("a resposta está suportada pelo contexto?") além de palavra-chave — o `eval` atual aceita "Não, a garantia cobre quedas" como certo porque contém "não".
6. **Atualização incremental**: reindexar só os arquivos alterados (hash do conteúdo).

## 5. Como aplicar em empresas

### Casos de uso que pagam a conta

| Área | Exemplo | Valor |
|---|---|---|
| Atendimento | chatbot que responde com base nas políticas e FAQ | menos tickets nível 1, resposta 24h |
| Suporte interno | "como peço reembolso de viagem?" sobre o manual de RH | menos perguntas repetidas ao RH/TI |
| Vendas | assistente que consulta fichas técnicas e tabelas de preço | proposta mais rápida e correta |
| Jurídico/compliance | busca em contratos e normas com citação | revisão mais rápida, rastreável |
| Engenharia | perguntas sobre runbooks, ADRs e documentação | onboarding mais rápido |

### Arquitetura de produção

```
Fontes (Drive, Confluence, SharePoint, banco, site)
   └─► pipeline de ingestão (agendado / por evento) ── extrai texto, limpa, chunk, embedding
            └─► banco vetorial (pgvector, Qdrant…) com metadados: fonte, data, ACL
API de chat ──► guardrails de entrada (projeto 08) ──► reescrita da pergunta ──► busca + filtro de permissão
            ──► re-ranking ──► LLM ──► guardrails de saída ──► resposta com links para as fontes
Observabilidade: log de pergunta, chunks usados, resposta, feedback 👍/👎, custo e latência
```

### Cuidados que costumam ser esquecidos

- **Permissões**: o RAG não pode mostrar trecho de documento que o usuário não pode ler. Guarde a ACL como metadado e filtre **na busca**.
- **Documentos desatualizados**: duas versões da política no índice geram respostas contraditórias. Tenha data de vigência e remova versões antigas.
- **Dados pessoais**: não indexe dados de clientes sem necessidade e base legal (LGPD). Use os guardrails para mascarar PII.
- **Custo**: tokens de contexto dominam o custo. `k` e tamanho do chunk são alavancas diretas.
- **Expectativa**: RAG responde o que está escrito. Se a política é ambígua, a resposta também será.

### Métricas para acompanhar

- Recuperação: % de perguntas em que o documento certo está no top-k (o `eval` deste projeto).
- Fidelidade: % de respostas suportadas pelas fontes citadas.
- Taxa de "não sei" e de escalonamento para humano.
- Feedback do usuário, latência p95 e custo por conversa.

### Checklist para começar em 2 semanas

- [ ] Escolher **um** caso de uso com documentos já organizados.
- [ ] Montar 30–50 perguntas reais com respostas esperadas (o seu `eval.jsonl`).
- [ ] Rodar este projeto com os documentos e medir (com e sem RAG, 2–3 modelos).
- [ ] Ajustar chunk, k e híbrido até a recuperação passar de 90%.
- [ ] Piloto interno com feedback 👍/👎 e logs.
- [ ] Só então: permissões, guardrails, monitoramento e escala.
