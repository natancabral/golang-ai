# Fine-tuning — provider `ollama`, embeddings `ollama`

_Gerado em 2026-12-02 15:59_

```
$ go run ./cmd/finetune validate
```

48 exemplos · por rótulo: map[cancelamento:12 cobranca:12 entrega:12 tecnico:12] · treino=32 teste=16
dataset OK ✅

```
$ go run ./cmd/finetune train -embed ollama
```

treinado com ollama/embeddinggemma-2:270m em 679ms · perda: época 1 = 1.5396 → época 200 = 0.0313
acurácia no teste: 87.5% (14/16) · modelo salvo em data/classifier.model.json

Matriz de confusão — classificador (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento |
|---|---|---|---|---|
| cobranca | 3 | 0 | 0 | 1 |
| entrega | 0 | 3 | 0 | 1 |
| tecnico | 0 | 0 | 4 | 0 |
| cancelamento | 0 | 0 | 0 | 4 |


```
$ go run ./cmd/finetune ollama-create -name novatech-suporte
```

modelo "novatech-suporte" criado a partir de qwen2.5:1.5b com 8 exemplos.
Teste: ollama run novatech-suporte "Meu pedido não chegou"

```
$ go run ./cmd/finetune compare -provider ollama -embed ollama -custom novatech-suporte
```

## Fine-tuning vs Prompting — LLM `ollama/qwen2.5:1.5b`, embeddings `ollama/embeddinggemma-2:270m`, treino=32 teste=16

| Abordagem | Acurácia | Tempo |
|---|---|---|
| LLM zero-shot | 81.2% (13/16) | 3.834s |
| LLM few-shot (8 exemplos) | 93.8% (15/16) | 4.365s |
| Ollama customizado (novatech-suporte) | 93.8% (15/16) | 12.97s |
| Classificador treinado (embeddings + softmax) | 87.5% (14/16) | 981ms |

Matriz de confusão — LLM zero-shot (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento | desconhecido |
|---|---|---|---|---|---|
| cobranca | 4 | 0 | 0 | 0 | 0 |
| entrega | 0 | 4 | 0 | 0 | 0 |
| tecnico | 0 | 0 | 2 | 0 | 2 |
| cancelamento | 0 | 0 | 0 | 3 | 1 |

Matriz de confusão — LLM few-shot (8 exemplos) (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento |
|---|---|---|---|---|
| cobranca | 4 | 0 | 0 | 0 |
| entrega | 0 | 3 | 1 | 0 |
| tecnico | 0 | 0 | 4 | 0 |
| cancelamento | 0 | 0 | 0 | 4 |

Matriz de confusão — Ollama customizado (novatech-suporte) (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento |
|---|---|---|---|---|
| cobranca | 4 | 0 | 0 | 0 |
| entrega | 0 | 3 | 1 | 0 |
| tecnico | 0 | 0 | 4 | 0 |
| cancelamento | 0 | 0 | 0 | 4 |

Matriz de confusão — Classificador treinado (embeddings + softmax) (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento |
|---|---|---|---|---|
| cobranca | 3 | 0 | 0 | 1 |
| entrega | 0 | 3 | 0 | 1 |
| tecnico | 0 | 0 | 4 | 0 |
| cancelamento | 0 | 0 | 0 | 4 |


```
$ go run ./cmd/finetune export -format openai -out data/out/openai.jsonl
```

escrito data/out/openai.jsonl (19376 bytes)
