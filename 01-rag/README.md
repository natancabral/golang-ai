# 01, RAG (retrieval-augmented generation)

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

A language model only knows what was in its training data. Ask it about your company's refund policy and it will not say "I don't know"; it will produce something that sounds right. RAG is the simplest reliable fix for this: before answering, the system searches your own documents, picks the passages that matter and puts them in the prompt, with an instruction to answer only from that material and cite where it came from.

This project does exactly that over the policies of a fictional Brazilian electronics store called NovaTech. The documents in `data/docs` describe refunds, shipping, warranty, customer service hours and a loyalty program, with specific numbers that no model could know in advance. That makes it easy to see when the model is reading and when it is guessing.

## What happened when we ran it

With a small local model (`qwen2.5:1.5b`) and local embeddings (`embeddinggemma-2:270m`), we asked ten questions with known answers, first without RAG and then with it. Without RAG the model got 2 right. It said the extended warranty costs R$ 199.90 (it is 9% of the product price), that free shipping to the Northeast starts at R$ 100 (it is R$ 499) and that the warranty covers drops (it does not). With RAG it got all 10 right, and the search step found the correct document in the top three results every time.

## Using it

```bash
cd 01-rag
go test ./...                                         # offline, no models needed

go run ./cmd/rag ingest -embed ollama                 # split and embed the documents
go run ./cmd/rag search -embed ollama "frete grátis nordeste"
go run ./cmd/rag ask -provider ollama -embed ollama -show-context "Quanto custa a garantia NovaCare?"
go run ./cmd/rag ask -provider ollama -embed ollama -no-rag "Quanto custa a garantia NovaCare?"
go run ./cmd/rag eval -provider ollama -embed ollama  # ten questions, with and without RAG
```

`search` shows what the retrieval finds without calling a model, which is the first thing to check when an answer is wrong. `ask -no-rag` asks the same question with no context, so you can watch the model make things up. `eval` runs the whole question set both ways and prints a table.

The same commands work with hosted models, for example `-provider anthropic -embed ollama` or `-provider openai -embed openai`. You can also change how the documents are cut with `-chunk` and `-overlap`, how many passages go into the prompt with `-k`, and mix keyword matching into the vector search with `-hybrid 0.3`.

To use your own documents, put `.md` or `.txt` files in a folder and pass `-docs your-folder -index your-folder/index.json` to every command. PDFs and Word files need to be converted to text first, with tools such as `pdftotext` or `pandoc`. Write a few questions with expected answers in the same format as `data/eval.jsonl` and run `eval -eval-file` so you have a number to improve against.

## How it works

Indexing happens once. Each document is split into chunks of whole sentences, about sixty words each, and the last sentences of one chunk are repeated at the start of the next so that a fact sitting on the boundary is never cut in half. Each chunk is turned into a vector and saved to `data/index.json`. The first version of this project cut text by word count, and the model would sometimes receive "...up to 21" in one chunk and "days" in the next; splitting by sentence fixed that.

At question time the question is embedded too, the chunks closest to it by cosine similarity are selected, and the prompt is assembled as the rules, then a CONTEXT block with each chunk labeled like `[garantia.md#0]`, then the question. The rules tell the model to use only the context, to cite the label of the passage it used and to say it does not know when the answer is not there. That last instruction is what turns hallucinations into honest "I don't know" answers.

The code lives in `rag/rag.go` (chunking, indexing, search and prompt), `rag/eval.go` (the evaluation) and `cmd/rag/main.go` (the command line). Model and embedding providers come from `internal/llm`.

## Making it better

Always measure before and after a change; the `eval` command exists for that. If the right document does not show up in the results, the problem is retrieval, and the usual levers are a better embedding model, a larger `-k` or hybrid search. Hybrid search helps a lot with codes, product names and acronyms, which embeddings handle poorly. If the right passage is retrieved but the answer is still wrong, the problem is the model or the prompt, and a larger model or stricter instructions usually solve it.

A few improvements are not implemented here and make good next steps. Re-ranking retrieves twenty passages and asks a model to pick the best three. Query rewriting turns a follow-up like "and for the Northeast?" into a full question before searching, which matters as soon as there is conversation history. Metadata filters restrict the search by product, date or the user's permissions. A real vector database, such as the one in project 07, becomes necessary once you reach tens of thousands of chunks. Finally, the evaluation here only checks for keywords, so it accepted "No, the warranty covers drops" as correct because it contains "no". A second model acting as judge, asking whether each answer is supported by the cited passage, gives a much more honest number.

## Using it in a company

RAG is the most common first AI project in companies because the value is immediate and the risk is low. Customer support bots answer from the official FAQ and policies. Internal assistants answer HR and IT questions from the employee handbook. Sales teams query product sheets and price tables. Legal and compliance teams search contracts and regulations and get the exact clause back. Engineering teams ask questions about runbooks and architecture notes.

In production the pipeline usually looks like this: a scheduled job pulls documents from wherever they live (Drive, Confluence, SharePoint, a database), extracts text, splits it, computes embeddings and stores them in a vector database together with metadata such as the source, the date and who is allowed to read it. The chat service then runs input guardrails, rewrites the question if needed, searches with a permission filter, re-ranks, calls the model, checks the output and returns the answer with links to the sources. Every question, the passages used, the answer and the user's thumbs up or down are logged.

Some problems show up in almost every real deployment. Permissions must be enforced in the search itself, otherwise the assistant will happily quote a document the user is not allowed to open. Old versions of a policy left in the index produce contradictory answers, so documents need an effective date and old versions need to be removed. Personal data should not be indexed without a reason and a legal basis. Context tokens dominate the cost, so chunk size and `k` directly affect the bill. And RAG only answers what is written; if the policy is ambiguous, so is the answer.

A realistic way to start is to pick one use case with documents that are already organized, collect thirty to fifty real questions with their correct answers, run this project on them with two or three models, tune chunking and search until retrieval is above 90%, and then run an internal pilot with feedback and logs before thinking about scale.

## Requirements and running

Go 1.22 or newer is the only requirement for building and running the tests; the module has no external dependencies. For real answers you need Ollama with `qwen2.5:1.5b` and `embeddinggemma-2:270m` pulled (about 1.3 GB of disk and 8 GB of RAM recommended), or an API key for Anthropic, OpenAI or Google. From this folder, `go test ./...` runs the tests and `go run ./cmd/rag` lists the available commands.
