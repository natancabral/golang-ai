# Guia — Prompt Engineering

## 1. O que é, em uma frase

Prompt engineering é **escrever a instrução certa** para extrair respostas melhores do mesmo modelo, sem treinar nada. É a primeira e mais barata alavanca de qualidade.

## 2. Resultado neste projeto (Ollama `qwen2.5:1.5b`, 16 tarefas com gabarito)

| Técnica | Matemática | Sentimento | Total | Tokens saída/tarefa | Tempo |
|---|---|---|---|---|---|
| zero-shot | 0/8 | 7/8 | 44% | 3 | 6 s |
| few-shot | 0/8 | 6/8 | 38% | 5 | 7 s |
| role/system | 0/8 | 7/8 | 44% | 3 | 6 s |
| **chain-of-thought** | **5/8** | 6/8 | **69%** | 106 | 47 s |
| json estruturado | 4/8 | 6/8 | 62% | 71 | 31 s |
| self-consistency (5×) | 5/8 | 5/8 | 62% | 490 | 3 min 18 s |

Leituras:

- Em problemas com várias etapas, **pedir o raciocínio** sai de 0/8 para 5/8. O modelo precisa de "espaço para pensar".
- O JSON estruturado também ajuda porque o campo `raciocinio` funciona como um CoT.
- Few-shot não ajudou em matemática: os exemplos mostram a resposta, não o caminho.
- Self-consistency custou **~5× mais** e não ganhou do CoT simples neste modelo — técnica cara precisa provar valor.
- Para tarefas simples (sentimento), zero-shot já basta; CoT só adiciona custo.

## 3. Como usar

```bash
cd 03-prompt-engineering
go test ./...

go run ./cmd/prompteng list                                        # técnicas disponíveis
go run ./cmd/prompteng show -technique chain-of-thought -kind math # veja o prompt exato
go run ./cmd/prompteng run -provider ollama -technique few-shot -kind sentiment "Chegou rápido, mas quebrado."
go run ./cmd/prompteng compare -provider ollama -v                 # tabela completa + detalhes
go run ./cmd/prompteng compare -provider anthropic -kind math      # compare modelos
go run ./cmd/prompteng compare -provider ollama -technique self-consistency
```

### Suas tarefas

Adicione linhas a `data/tasks.jsonl` (`{"kind","input","answer"}`). Para um tipo novo (ex.: `extracao`), adicione a instrução em `instructions`, exemplos em `shots` e a regra de extração em `Parse` ([prompt/prompt.go](prompt/prompt.go)).

## 4. Como funciona

Cada técnica é um par de **templates** (`text/template`) + configuração (`JSON`, `Temperature`, `Samples`). O avaliador renderiza, chama o modelo, **extrai a resposta** (`Resposta: X`, JSON `answer` ou último número) e compara com o gabarito (números com tolerância).

Parsing é metade do trabalho: pedir "na última linha escreva `Resposta: <x>`" é o que torna o CoT avaliável e utilizável por código.

## 5. Como melhorar prompts (checklist prático)

1. **Seja específico**: público, formato, tamanho, idioma, o que fazer quando não souber.
2. **Separe instruções de dados** com delimitadores (`<<< >>>`, XML) — também ajuda contra prompt injection.
3. **Dê exemplos que mostram o caminho**, não só a resposta (few-shot + CoT).
4. **Peça saída estruturada** (JSON) quando outro sistema vai consumir.
5. **Peça raciocínio** em tarefas de várias etapas; omita em tarefas triviais (custo).
6. **Temperatura 0** para tarefas determinísticas; >0 só para criatividade ou votação.
7. **Versione prompts** como código e rode o `compare` a cada mudança — prompts regridem.
8. **Teste em mais de um modelo**: o que funciona num modelo grande pode falhar no pequeno.

Experimentos sugeridos com este projeto:

- Crie a técnica "few-shot + CoT" (exemplos com raciocínio) e veja se supera o CoT puro.
- Rode `compare` com `-provider anthropic|openai|gemini` e monte a tabela custo × acerto.
- Aumente `Samples` do self-consistency para 3 e para 9.

## 6. Como aplicar em empresas

### Onde rende mais

- Atendimento: respostas padronizadas, tom de marca, "diga que não sabe".
- Extração de dados de e-mails/documentos para JSON.
- Classificação e triagem (antes de pensar em fine-tuning).
- Geração de relatórios e resumos com estrutura fixa.

### Processo

1. **Biblioteca de prompts versionada** (Git), com dono e changelog.
2. **Conjunto de avaliação** por prompt (30–100 casos reais) — o `tasks.jsonl` desta pasta é o modelo.
3. **Avaliação automática no CI**: rodar o `compare` antes de publicar uma mudança de prompt.
4. **A/B em produção** com métricas de negócio (resolução, satisfação, custo).
5. **Custo**: técnicas que geram mais tokens (CoT, self-consistency) multiplicam a conta; meça tokens por chamada.

### Riscos

- Prompt não é segurança: instruções podem ser burladas (veja o projeto 08).
- Prompts longos ficam caros e frágeis; quando passar de algumas páginas, considere RAG ou fine-tuning.
- Mudança de versão do modelo pode quebrar prompts — mantenha a avaliação rodando.
