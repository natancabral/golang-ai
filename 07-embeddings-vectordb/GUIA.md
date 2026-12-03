# Guia — Embeddings e Bancos Vetoriais

## 1. O que é, em uma frase

**Embedding** transforma um texto em uma lista de números (um vetor) em que textos de significado parecido ficam próximos; **banco vetorial** guarda milhões desses vetores e encontra os mais próximos de uma consulta em milissegundos.

Resultado real (embeddinggemma via Ollama):

|  | fone sem fio | headphone bluetooth | cafeteira elétrica | máquina de café |
|---|---|---|---|---|
| fone sem fio | 1.00 | **0.93** | 0.82 | 0.80 |
| cafeteira elétrica | 0.82 | 0.75 | 1.00 | **0.93** |

"Fone sem fio" e "headphone bluetooth" quase não compartilham palavras, mas têm similaridade 0,93. É isso que busca por palavra-chave não consegue.

Busca semântica no catálogo: "algo para ouvir música enquanto corro" → **Fone esportivo resistente ao suor para corrida** (0,79), sem nenhuma palavra em comum além de "para".

## 2. Benchmark do HNSW (20.000 vetores, 128 dimensões, recall@5)

| Índice | Latência por busca | Buscas/s | Recall |
|---|---|---|---|
| Flat (exato) | 1,0–1,8 ms | ~600–950 | 100% |
| HNSW efSearch=16 | 0,06–0,10 ms | ~10–15 mil | 95,5% |
| HNSW efSearch=32 | 0,10–0,13 ms | ~8–10 mil | 99,3% |
| **HNSW efSearch=64** | **0,14–0,18 ms** | **~6–7 mil** | **100%** |

O HNSW é ~7–10× mais rápido com o mesmo resultado; a diferença cresce com o volume (busca exata é O(n)). O preço é o tempo de construção (~5–8 s) e memória extra para o grafo.

Lição dos testes: a primeira versão (vizinhos = os M mais próximos) tinha só 86% de recall em dados agrupados. A **heurística de seleção de vizinhos do artigo original** (só ligar a um vizinho se ele não estiver "atrás" de outro já escolhido) levou a 100%.

## 3. Como usar

```bash
cd 07-embeddings-vectordb
go test ./...
go test -bench . -run '^$' ./vector

go run ./cmd/vectordb similarity -embed ollama "texto 1" "texto 2" "texto 3"
go run ./cmd/vectordb search -embed ollama "algo para ouvir música enquanto corro"
go run ./cmd/vectordb search -embed ollama -backend hnsw -k 3 "presente para gamer"
go run ./cmd/vectordb search -embed ollama -category casa "quero mais segurança"   # filtro por metadado
go run ./cmd/vectordb bench -n 100000 -dim 256 -efs 16,64,256 -m 32

# Qdrant real:
docker run -d -p 6333:6333 qdrant/qdrant
go run ./cmd/vectordb search -backend qdrant -embed ollama "presente para gamer"
QDRANT_URL=http://localhost:6333 go test -run Qdrant -v ./vector
```

Trocar o modelo de embeddings: `-embed mock|ollama|openai|gemini`, `-embed-model ...`. O `mock` usa hashing de palavras — rápido e offline, mas **não entende sinônimos** (ótimo para ver a diferença).

## 4. Como funciona

- [vector/store.go](vector/store.go): interface `Store` (Upsert, Search com filtro, Len) e `Flat`, que mantém só os k melhores durante a varredura.
- [vector/hnsw.go](vector/hnsw.go): grafo em camadas. Camadas altas têm poucos nós e saltos longos; a camada 0 tem todos. A busca desce gulosamente e faz uma busca em largura limitada por `ef` na base.
  - `M`: ligações por nó (mais = melhor recall, mais memória).
  - `efConstruction`: qualidade do grafo na construção.
  - `efSearch`: qualidade × velocidade na consulta (o botão mais importante).
  - Filtro: amplia `ef` e filtra depois; se sobrar pouco, cai para busca exata nos filtrados.
- [vector/qdrant.go](vector/qdrant.go): o mesmo `Store` falando REST com o Qdrant (coleção com distância cosseno, payload como metadado, filtro `must/match`).
- Vetores são normalizados, então cosseno = produto interno.

## 5. Como melhorar

1. **Escolha do modelo de embeddings** é o que mais pesa: teste 2–3 no seu dado (multilíngue para português).
2. **Mesmo modelo** para indexar e consultar — misturar invalida as distâncias (o projeto separa o cache por embedder por isso).
3. **Ajuste `efSearch`** até o recall atender; meça com o `bench` em dados parecidos com os seus.
4. **Quantização** (float32 → int8) reduz a memória em 4×; implementar é um ótimo exercício.
5. **Busca híbrida** (vetor + BM25) para códigos, nomes próprios e siglas.
6. **Persistência do grafo** (hoje o HNSW é reconstruído a partir dos itens salvos).
7. **Remoção/atualização** de vetores no HNSW (hoje não suportada; o Qdrant suporta).

## 6. Como aplicar em empresas

### Casos de uso

| Caso | Como |
|---|---|
| Busca semântica no e-commerce/intranet | embedding do catálogo/documentos + busca |
| Motor do RAG (projeto 01) | chunks dos documentos no banco vetorial |
| Recomendação ("produtos parecidos") | vizinhos do vetor do produto |
| Deduplicação de tickets/cadastros | pares com similaridade > limiar |
| Classificação barata | embeddings + classificador (projeto 02) |
| Detecção de anomalias | itens longe de todos os clusters |

### Qual banco usar

| Opção | Quando |
|---|---|
| **pgvector** (Postgres) | já usa Postgres, até alguns milhões de vetores, quer transações e SQL |
| **Qdrant / Weaviate / Milvus** | dezenas de milhões+, filtros ricos, escala horizontal |
| **Pinecone** (gerenciado) | não quer operar infraestrutura |
| Em memória (como `Flat`/`HNSW` daqui) | protótipos, poucos milhares de itens, edge |

### Custos e operação

- Gerar embeddings custa por token (ou GPU/CPU se local); só reprocesse o que mudou.
- Memória ≈ nº de vetores × dimensões × 4 bytes (+ grafo). 1 milhão × 768 dims ≈ 3 GB.
- Trocar de modelo de embeddings = reindexar tudo. Planeje versões de índice.
- Guarde metadados de permissão para filtrar na busca (multi-tenant, ACL).

### Checklist

- [ ] Comparar 2–3 modelos de embeddings com perguntas reais (recall no top-k).
- [ ] Definir metadados de filtro (tenant, categoria, data, permissão).
- [ ] Escolher o banco pelo volume e pela infraestrutura existente.
- [ ] Medir recall × latência com `efSearch` e fixar o valor.
