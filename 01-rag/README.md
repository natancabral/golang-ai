# 01 — RAG (Retrieval-Augmented Generation)

**Problema:** o modelo não conhece dados privados/atualizados e alucina.
**Solução:** recuperar trechos relevantes de uma base própria e colocá-los no prompt.

```
documentos ──chunking──► chunks ──embeddings──► índice (vetores)
pergunta ──embedding──► busca top-k (cosseno [+ palavra-chave]) ──► prompt com CONTEXTO ──► LLM ──► resposta com [fonte]
```

Base de exemplo: políticas fictícias da "NovaTech Store" em `data/docs/` (fatos que nenhum LLM conhece).

## Rodar

```bash
go run ./cmd/rag ingest -embed ollama
go run ./cmd/rag search -embed ollama "frete grátis nordeste"
go run ./cmd/rag ask -provider ollama -embed ollama -show-context "Quanto custa a garantia NovaCare?"
go run ./cmd/rag ask -provider ollama -embed ollama -no-rag "Quanto custa a garantia NovaCare?"   # compare a alucinação
go run ./cmd/rag eval -provider ollama -embed ollama            # 10 perguntas, com vs sem RAG
```

## Formas de testar

| Variável | Flag | Efeito |
|---|---|---|
| provedor | `-provider mock\|ollama\|anthropic\|openai\|gemini` | LLM que gera a resposta |
| embeddings | `-embed mock\|ollama\|openai\|gemini` | qualidade da recuperação |
| chunk | `-chunk 60 -overlap 15` | tamanho/sobreposição dos pedaços (por frases) |
| top-k | `-k 3` | quantos trechos entram no contexto |
| híbrido | `-hybrid 0.3` | mistura busca vetorial com palavra-chave |

`go test ./...` roda offline (mock). Código: [rag/rag.go](rag/rag.go), [rag/eval.go](rag/eval.go).
