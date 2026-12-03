# 02 — Fine-tuning (ajuste fino)

**Problema:** o modelo não segue o formato/tom/classificação desejados.
**Solução:** treinar com exemplos rotulados. Este projeto cobre o ciclo inteiro:

1. **Dataset** — `data/tickets.jsonl` (48 tickets de suporte, 4 categorias) + validação (vazios, duplicados, rótulos, balanceamento) e split estratificado.
2. **Export** — JSONL no formato da OpenAI (chat SFT), do Gemini/Vertex e `Modelfile` do Ollama. A saída ensinada é JSON `{"categoria", "resposta"}` no tom da marca.
3. **Treino real e local** — regressão logística softmax em Go puro sobre embeddings congelados (*linear probing*: ajusta só a "última camada").
4. **Fine-tuning remoto** — `submit-openai` envia o dataset e cria um job real (custa dinheiro).
5. **Comparação** — zero-shot × few-shot × modelo customizado × classificador treinado, com acurácia e matriz de confusão.

> O `ollama-create` cria um modelo com system prompt + exemplos embutidos; **não altera pesos**. É a forma barata de "especializar" localmente e serve de baseline para um fine-tuning de verdade.

## Rodar

```bash
go run ./cmd/finetune validate
go run ./cmd/finetune export -format openai -out data/out/openai.jsonl   # ou gemini | ollama
go run ./cmd/finetune train -embed ollama
go run ./cmd/finetune predict -embed ollama "o boleto não abre"
go run ./cmd/finetune ollama-create -name novatech-suporte && ollama run novatech-suporte "Meu pedido não chegou"
go run ./cmd/finetune compare -provider ollama -embed ollama -custom novatech-suporte
# fine-tuning real na OpenAI:
OPENAI_API_KEY=... go run ./cmd/finetune submit-openai
go run ./cmd/finetune status-openai -job ftjob-...
go run ./cmd/finetune compare -provider openai -model ft:gpt-4o-mini-...:novatech
```

Flags úteis: `-epochs`, `-lr`, `-test 0.3`, `-seed`, `-shots 8`.
