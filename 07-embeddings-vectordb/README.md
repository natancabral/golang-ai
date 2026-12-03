# 07 — Embeddings e Bancos Vetoriais

**Embeddings** transformam texto em vetores cujo ângulo representa o significado; **bancos vetoriais** guardam e buscam esses vetores por similaridade.

- [vector/store.go](vector/store.go): interface `Store` + `Flat` (busca exata com top-k).
- [vector/hnsw.go](vector/hnsw.go): **HNSW** implementado do zero (camadas, busca gulosa, `ef`, heurística de seleção de vizinhos do artigo) — o algoritmo do Qdrant/pgvector/Weaviate.
- [vector/qdrant.go](vector/qdrant.go): o mesmo `Store` sobre um **Qdrant** real (REST), com filtro por payload.
- Filtros por metadados, persistência em JSON, benchmark de recall × latência.

## Rodar

```bash
go run ./cmd/vectordb similarity -embed ollama "fone sem fio" "headphone bluetooth" "cafeteira" "máquina de café"
go run ./cmd/vectordb search -embed ollama -backend hnsw "algo para ouvir música enquanto corro"
go run ./cmd/vectordb search -embed ollama -category casa "quero mais segurança em casa"
go run ./cmd/vectordb bench -n 50000 -dim 256 -efs 8,16,32,64,128
go test -bench . ./vector

# Qdrant (Docker):
docker run -d -p 6333:6333 qdrant/qdrant
go run ./cmd/vectordb search -backend qdrant -embed ollama "presente para gamer"
QDRANT_URL=http://localhost:6333 go test -run Qdrant -v ./vector
```

Compare embeddings trocando `-embed mock|ollama|openai|gemini` (o mock é só hashing de palavras: não entende sinônimos).
