# Guia — Fine-tuning (Ajuste Fino)

## 1. O que é, em uma frase

Fine-tuning é **ensinar um comportamento com exemplos**: você mostra centenas de pares "entrada → saída ideal" e o modelo ajusta seus pesos para reproduzir aquele formato, tom ou classificação.

> Regra de ouro: **fine-tuning ensina forma, RAG ensina fatos.** Para o modelo "saber" a política de reembolso, use RAG. Para ele sempre responder em JSON, no tom da marca, classificando tickets do seu jeito, use fine-tuning.

## 2. Resultado neste projeto (Ollama local, 16 tickets de teste)

| Abordagem | Acurácia | Tempo | Observação |
|---|---|---|---|
| LLM zero-shot | 81% | 3,8 s | só a lista de categorias |
| LLM few-shot (8 exemplos) | 94% | 4,4 s | exemplos no prompt |
| Modelo customizado no Ollama | 94% | 13 s | system + exemplos embutidos |
| **Classificador treinado** (embeddings + softmax) | 87,5% | **1,0 s** | treinado em Go em < 1 s, sem GPU |

Leitura: com poucos exemplos (32), few-shot já resolve. O classificador treinado é **4× mais rápido e praticamente sem custo por chamada** — é o que escala quando o volume cresce e o dataset aumenta.

## 3. Como usar (passo a passo)

```bash
cd 02-fine-tuning
go test ./...                                            # offline

# 1) Valide o dataset (vazios, duplicados, rótulos, balanceamento)
go run ./cmd/finetune validate

# 2) Treine localmente o classificador e veja a matriz de confusão
go run ./cmd/finetune train -embed ollama
go run ./cmd/finetune predict -embed ollama "meu boleto não abre"

# 3) Compare todas as abordagens
go run ./cmd/finetune ollama-create -name novatech-suporte
go run ./cmd/finetune compare -provider ollama -embed ollama -custom novatech-suporte

# 4) Exporte para fine-tuning nos provedores
go run ./cmd/finetune export -format openai -out data/out/openai.jsonl
go run ./cmd/finetune export -format gemini -out data/out/gemini.jsonl
go run ./cmd/finetune export -format ollama -out data/out/Modelfile

# 5) Fine-tuning real na OpenAI (pago)
export OPENAI_API_KEY=...
go run ./cmd/finetune submit-openai -base-model gpt-4o-mini-2024-07-18
go run ./cmd/finetune status-openai -job ftjob-XXXX
go run ./cmd/finetune compare -provider openai -model ft:gpt-4o-mini-2024-07-18:sua-org::XXXX -embed openai
```

### Usando seus dados

Substitua `data/tickets.jsonl` por linhas `{"text": "...", "label": "..."}` e ajuste `Labels`, `LabelDescriptions` e `BrandReply` em [finetune/dataset.go](finetune/dataset.go). Rode `validate` antes de tudo.

## 4. Como funciona por dentro

| Arquivo | O que faz |
|---|---|
| [finetune/dataset.go](finetune/dataset.go) | carga, validação, split estratificado (mesma proporção de cada rótulo no treino e no teste) |
| [finetune/export.go](finetune/export.go) | formatos OpenAI (chat SFT), Gemini/Vertex e `Modelfile` |
| [finetune/classifier.go](finetune/classifier.go) | regressão logística softmax com SGD e regularização L2 |
| [finetune/llmclassify.go](finetune/llmclassify.go) | classificação por LLM (zero/few-shot), parser e matriz de confusão |
| [finetune/remote.go](finetune/remote.go) | upload + job na OpenAI, `/api/create` no Ollama |

**Classificador treinado = "linear probing"**: o modelo de embeddings fica congelado (ele já "entende" o texto) e treinamos só uma camada final que mapeia vetor → categoria. É o fine-tuning mais barato que existe e roda em CPU.

**`ollama-create` não muda pesos**: ele embute system prompt + exemplos no modelo. É útil como baseline e para padronizar o comportamento local, mas não é fine-tuning de verdade.

## 5. Como melhorar

1. **Mais dados, melhores dados**: 50–100 exemplos por classe já mudam muito; exemplos reais > inventados. Revise rótulos ambíguos — a matriz de confusão mostra onde o modelo confunde (ex.: `cobranca` × `cancelamento` em "quero o dinheiro de volta").
2. **Embeddings melhores** para o classificador: `-embed openai` ou `-embed gemini`.
3. **Hiperparâmetros**: `-epochs`, `-lr`, `-test`. Use `-seed` diferentes para ver a variância.
4. **Limiar de confiança**: `predict` devolve a probabilidade; abaixo de ~60%, encaminhe para humano.
5. **Fine-tuning real** quando: (a) few-shot não basta, (b) o prompt ficou enorme e caro, (c) você precisa de um formato muito rígido, (d) quer usar um modelo menor e mais barato com a qualidade de um maior.
6. **LoRA/QLoRA local** (fora do Go): exporte o JSONL e treine com Unsloth/Axolotl em um modelo aberto; depois importe no Ollama com `FROM ./modelo.gguf`.

## 6. Como aplicar em empresas

### Quando usar cada coisa

| Necessidade | Primeiro tente | Depois |
|---|---|---|
| Classificar tickets, e-mails, notas | few-shot | classificador sobre embeddings → fine-tuning |
| Responder no tom da marca | system prompt + exemplos | fine-tuning de estilo |
| Extrair campos de documentos | JSON estruturado (projeto 03) | fine-tuning de formato |
| Saber fatos da empresa | **RAG** (projeto 01) | — fine-tuning **não** é para isso |

### Casos de uso

- **Triagem de atendimento**: classificar e rotear tickets para a fila certa (é o exemplo deste projeto).
- **Moderação/compliance**: marcar textos que violam políticas internas.
- **Extração de dados**: notas fiscais, contratos, laudos → JSON padronizado.
- **Padronização de respostas**: SAC sempre no mesmo tom e estrutura.

### Processo recomendado

1. Defina rótulos claros com exemplos e contraexemplos (guia de rotulagem).
2. Colete dados reais e **anonimize** (projeto 08 mascara CPF/e-mail/cartão).
3. Separe um conjunto de teste que **nunca** entra no treino.
4. Meça o baseline (zero/few-shot) — muitas vezes é suficiente.
5. Treine, compare no mesmo teste e só promova se ganhar com margem.
6. Monitore em produção: acurácia por amostragem, drift (novos tipos de ticket), e re-treine periodicamente.

### Custos e riscos

- **Custo de treino** é pequeno; o caro é **curar dados**.
- Modelo fine-tunado fica "preso" a uma versão base: ao trocar de modelo, re-treine.
- Overfitting: 100% no treino e ruim no teste = dados de menos ou repetitivos.
- LGPD: dados de clientes no treino precisam de base legal; prefira anonimizar.

### Checklist

- [ ] 30+ exemplos por categoria, validados (`validate`).
- [ ] Baseline zero/few-shot medido.
- [ ] Classificador local treinado e comparado (`compare`).
- [ ] Decisão documentada: prompt, classificador ou fine-tuning remoto.
- [ ] Limiar de confiança + fallback humano.
