# 07, Embeddings and vector databases

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

An embedding model turns a piece of text into a list of numbers, a vector, arranged so that texts with similar meaning end up close to each other. "Wireless earphones" and "bluetooth headphones" share almost no words, yet their vectors point in nearly the same direction. That is what lets software search by meaning instead of by exact words, and it is the engine behind RAG, semantic search, recommendations and duplicate detection.

Once you have vectors, you need to find the closest ones quickly. Comparing a query with every stored vector works for a few thousand items but gets slow with millions. Vector databases solve this with approximate indexes, and the most widely used one is HNSW, a graph in layers. The upper layers have few nodes and long links, good for crossing the space quickly; the bottom layer has every node and short links, good for precision. A search starts at the top, moves greedily towards the query, and finishes with a careful local search at the bottom.

This project has three implementations behind the same interface: an exact search that compares against everything, an HNSW index written from scratch, and a client for a real Qdrant server. It supports metadata filters and saving to disk, and comes with a semantic search demo over a small product catalogue and a benchmark that measures how many true neighbours each index finds (recall) and how long each search takes.

## What happened when we ran it

With the local embedding model (`embeddinggemma-2:270m`), "fone de ouvido sem fio" and "headphone bluetooth" scored 0.93 similarity, as did "cafeteira elétrica" and "máquina de café", while earphones against coffee machines stayed around 0.80. Searching the catalogue for "something to listen to music while I run" returned the sports earphones resistant to sweat first, although the two texts share no meaningful word. A search for "more security at home" restricted to the home category returned the security camera first, then the robot vacuum and the digital lock.

On 20,000 random vectors with 128 dimensions, exact search took between 1 and 1.8 milliseconds per query. HNSW with `efSearch` set to 64 found exactly the same five nearest neighbours in every query while taking about 0.15 milliseconds, between seven and ten times faster. With `efSearch` at 16 it was faster still and found 95.5% of them. The price is building time (five to eight seconds) and the extra memory used by the graph.

The first version of the index reached only 86% recall on clustered data, because each new node simply linked to its nearest neighbours, and dense clusters ended up isolated from each other. Switching to the neighbour selection heuristic from the original HNSW paper fixed it: a candidate is only linked if it is closer to the new node than to any neighbour already chosen, which spreads the links in different directions. With that change recall went to 100%.

## Using it

```bash
cd 07-embeddings-vectordb
go test ./...
go test -bench . -run '^$' ./vector

go run ./cmd/vectordb similarity -embed ollama "fone sem fio" "headphone bluetooth" "cafeteira" "máquina de café"
go run ./cmd/vectordb search -embed ollama "algo para ouvir música enquanto corro"
go run ./cmd/vectordb search -embed ollama -backend hnsw -k 3 "presente para gamer"
go run ./cmd/vectordb search -embed ollama -category casa "quero mais segurança"
go run ./cmd/vectordb bench -n 100000 -dim 256 -efs 16,64,256 -m 32
```

`similarity` prints a matrix of similarities between any texts you give it, which is the quickest way to build intuition about a given embedding model. `search` embeds the catalogue once, caches it, and searches it with the chosen backend and optional category filter. `bench` generates random clustered vectors and compares exact search with HNSW at several `efSearch` values.

To use Qdrant instead of the in-memory index, start a server with Docker and pass `-backend qdrant`:

```bash
docker run -d -p 6333:6333 qdrant/qdrant
go run ./cmd/vectordb search -backend qdrant -embed ollama "presente para gamer"
QDRANT_URL=http://localhost:6333 go test -run Qdrant -v ./vector
```

You can switch embedding models with `-embed mock`, `ollama`, `openai` or `gemini`. The mock only hashes words, so it has no idea that two different words can mean the same thing; comparing it with a real model makes the value of embeddings very concrete.

## How it works

`vector/store.go` defines the `Store` interface (insert or update, search with filter, count) and the exact search, which keeps only the best k results while scanning instead of sorting everything. `vector/hnsw.go` is the HNSW graph. Its three parameters are `M`, the number of links per node (more links, better recall, more memory); `efConstruction`, how hard it searches while building; and `efSearch`, how hard it searches when answering, which is the knob that trades speed for quality. Filters are applied after an enlarged search, and when too few results survive the filter, the code falls back to an exact search over the filtered items. `vector/qdrant.go` implements the same interface over Qdrant's REST API, with cosine distance and metadata stored as payload. All vectors are normalized, so cosine similarity is just a dot product.

## Making it better

The choice of embedding model matters more than anything else. Test two or three on your own data, and for Portuguese or other non-English text make sure they are multilingual. Always use the same model to index and to query; mixing them makes the distances meaningless, which is why this project caches the catalogue separately for each model. Tune `efSearch` until recall is good enough, measuring with data similar to yours. Hybrid search, mixing vectors with keyword scoring, helps with codes, names and acronyms.

Several improvements are left as exercises. Quantization stores each number in one byte instead of four and cuts memory by about four times. The HNSW graph is rebuilt from the saved items at start-up; saving the graph itself would make start-up instant. And the index does not support deleting or replacing a vector, which Qdrant does.

## Using it in a company

The most common uses are semantic search on an online store or intranet, the retrieval step of a RAG system (project 01), "similar products" recommendations, finding duplicate tickets or customer records by looking for pairs above a similarity threshold, cheap classification with a classifier on top of embeddings (project 02), and anomaly detection by flagging items far from every cluster.

Choosing a database depends mostly on volume and on what you already run. If you already use PostgreSQL and expect up to a few million vectors, pgvector keeps everything in one place with transactions and SQL. For tens of millions of vectors, rich filters and horizontal scaling, dedicated engines such as Qdrant, Weaviate or Milvus fit better. Managed services such as Pinecone remove the operational work. An in-memory index like the one in this project is fine for prototypes, a few thousand items or edge devices.

Some operational facts are worth planning for. Generating embeddings costs money per token, or CPU and GPU time if done locally, so only reprocess what changed. Memory is roughly the number of vectors times the dimensions times four bytes, plus the graph: a million vectors of 768 dimensions take about 3 GB. Changing the embedding model means reindexing everything, so version your indexes. And store permission metadata so that searches can be filtered per customer or per user from the start.

## Requirements and running

Go 1.22 or newer, with no external dependencies. The benchmark and the tests need nothing else. Semantic search needs an embedding model: Ollama with `embeddinggemma-2:270m`, or an OpenAI or Gemini key; the mock works offline but does not understand synonyms. Qdrant is optional and needs Docker. From this folder, `go test ./...` runs the tests and `go run ./cmd/vectordb` lists the commands.
