# Fine-tuning — provider `mock`, embeddings `ollama`

_Gerado em 2026-12-02 15:58_

```
$ go run ./cmd/finetune validate
```

48 exemplos · por rótulo: map[cancelamento:12 cobranca:12 entrega:12 tecnico:12] · treino=32 teste=16
dataset OK ✅

```
$ go run ./cmd/finetune train -embed ollama
```

treinado com ollama/embeddinggemma-2:270m em 528ms · perda: época 1 = 1.5396 → época 200 = 0.0313
acurácia no teste: 87.5% (14/16) · modelo salvo em data/classifier.model.json

Matriz de confusão — classificador (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento |
|---|---|---|---|---|
| cobranca | 3 | 0 | 0 | 1 |
| entrega | 0 | 3 | 0 | 1 |
| tecnico | 0 | 0 | 4 | 0 |
| cancelamento | 0 | 0 | 0 | 4 |


```
$ go run ./cmd/finetune compare -provider mock -embed ollama
```

## Fine-tuning vs Prompting — LLM `mock`, embeddings `ollama/embeddinggemma-2:270m`, treino=32 teste=16

| Abordagem | Acurácia | Tempo |
|---|---|---|
| LLM zero-shot | 31.2% (5/16) | 1ms |
| LLM few-shot (8 exemplos) | 6.2% (1/16) | 1ms |
| Classificador treinado (embeddings + softmax) | 87.5% (14/16) | 773ms |

Matriz de confusão — LLM zero-shot (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento | desconhecido |
|---|---|---|---|---|---|
| cobranca | 2 | 0 | 0 | 0 | 2 |
| entrega | 0 | 0 | 0 | 0 | 4 |
| tecnico | 0 | 0 | 1 | 0 | 3 |
| cancelamento | 0 | 0 | 0 | 2 | 2 |

Matriz de confusão — LLM few-shot (8 exemplos) (linhas = real, colunas = previsto)

| real \ prev | cobranca | entrega | tecnico | cancelamento | desconhecido |
|---|---|---|---|---|---|
| cobranca | 1 | 0 | 0 | 0 | 3 |
| entrega | 0 | 0 | 0 | 0 | 4 |
| tecnico | 0 | 0 | 0 | 0 | 4 |
| cancelamento | 0 | 0 | 0 | 0 | 4 |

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
