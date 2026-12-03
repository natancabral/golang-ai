# golang-ai

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

This repository is a hands-on tour of the ideas that most modern AI applications are built on. Instead of describing RAG, fine-tuning, agents and the rest in the abstract, each idea gets its own small Go project that you can run, break, measure and adapt. Every project ships with sample data, a command line tool, unit tests that run offline, and an evaluation command that prints numbers you can compare across models.

The projects are independent Go modules. Each folder has its own `go.mod`, uses only the standard library, and can be copied out of the repository and used on its own. They share the same small LLM client (in `internal/llm`), duplicated in every module on purpose so that none of them depends on another.

## The eight projects

**01, RAG (retrieval-augmented generation).** Language models do not know your company's documents, and when asked about them they tend to invent plausible answers. RAG fixes this by searching your documents first and handing the relevant passages to the model together with the question. The project indexes a set of policy documents for a fictional store, retrieves the best passages and asks the model to answer only from them, citing the source. [Read more](01-rag/README.md)

**02, Fine-tuning.** Sometimes the problem is not missing knowledge but behavior: the model does not classify things the way you want, or does not answer in the right format or tone. The project takes a labeled dataset of support tickets, validates it, exports it in the formats used by OpenAI, Gemini and Ollama, and also trains a real classifier locally in pure Go so you can compare it with prompting. [Read more](02-fine-tuning/README.md)

**03, Prompt engineering.** Before training anything, it pays to ask better. The project implements six prompting techniques as templates (zero-shot, few-shot, role prompting, chain-of-thought, structured JSON output and self-consistency) and scores each one against a set of tasks with known answers. [Read more](03-prompt-engineering/README.md)

**04, AI agents.** An agent is a model running in a loop: it decides which tool to use, looks at the result and decides what to do next until the goal is reached. The project includes a calculator, a clock, sandboxed file access, note search and an HTTP tool restricted to an allowlist, plus a benchmark of six goals. [Read more](04-ai-agents/README.md)

**05, MCP (Model Context Protocol).** MCP is an open standard for connecting models to data and tools. You write a server once and any compatible application can use it. The project implements the protocol from scratch, ships an example server that exposes orders, documents and a prompt template, and a host that connects any model to it. The server also works with Claude Code and Claude Desktop. [Read more](05-mcp/README.md)

**06, Function calling.** This is the mechanism that lets a model say "call this function with these arguments" in structured JSON. The project defines functions over a small order database, validates every call against its JSON Schema, enforces business rules in code and sends validation errors back to the model so it can correct itself. [Read more](06-function-calling/README.md)

**07, Embeddings and vector databases.** Embeddings turn text into vectors whose distance reflects meaning, and vector databases search millions of them quickly. The project implements exact search, an HNSW index written from scratch and a client for a real Qdrant server, all behind the same interface, plus a benchmark of recall against latency. [Read more](07-embeddings-vectordb/README.md)

**08, Guardrails.** Anything you put in front of real users needs checks before and after the model. The project detects prompt injection and jailbreak attempts, masks personal data such as Brazilian CPF numbers and credit cards before they reach the model, keeps the conversation on topic, and detects leaks of the system prompt in the output. It is evaluated on a set of attacks it was written against and on a separate set it has never seen. [Read more](08-guardrails/README.md)

## How the pieces fit together

In a real product these ideas are rarely used alone. A typical support assistant puts guardrails in front of everything, uses an agent to decide what to do, calls internal systems through function calling or MCP servers, and answers policy questions with RAG on top of a vector database. Prompts are versioned and evaluated like code, and fine-tuning comes in later, once there is enough data to justify it.

```
user -> guardrails (08) -> agent (04) -> function calling (06) -> internal systems
                                      -> MCP servers (05)       -> CRM, orders, documents
                                      -> RAG (01)               -> vector database (07)
prompts evaluated like code (03), specialized models when needed (02)
```

## Choosing a model

Every command accepts `-provider` and `-model`, or the environment variables `LLM_PROVIDER` and `LLM_MODEL`. Embeddings are chosen separately with `-embed` or `EMBED_PROVIDER`.

| Provider | Value | Credential | Default model | Embeddings |
|---|---|---|---|---|
| Offline mock | `mock` (default) | none | deterministic | word hashing |
| Ollama (local) | `ollama` | none, optional `OLLAMA_HOST` | `qwen2.5:1.5b` | `embeddinggemma-2:270m` |
| Anthropic Claude | `anthropic` | `ANTHROPIC_API_KEY` | `claude-sonnet-5-5` | not available, use another |
| OpenAI GPT | `openai` | `OPENAI_API_KEY` | `gpt-4o-mini` | `text-embedding-3-small` |
| Google Gemini | `gemini` | `GEMINI_API_KEY` | `gemini-2.5-flash` | `gemini-embedding-001` |

The mock lets you run every command and every test without network access or API keys. Its answers are simple heuristics, so it is useful for exploring the code, not for judging quality.

## What the numbers look like

These results come from a small local model (`qwen2.5:1.5b`, about 1 GB) running on an ordinary laptop. A small model makes the effect of each technique easy to see. The complete output of every command is in [results/ollama](results/ollama).

With RAG the model answered 10 of 10 policy questions correctly. Without it, it got 2 right and invented prices and deadlines for the rest. In the fine-tuning project, a classifier trained in under a second reached 87.5% accuracy and ran four times faster than asking the model, which scored 81% zero-shot and 94% with a few examples. Chain-of-thought prompting took the model from 0 to 5 correct answers out of 8 on multi-step math problems, while self-consistency cost five times more without doing better. The agent completed 4 of its 6 goals; it fails when it has to read a file and then calculate with what it read, which is where larger models make the difference. Function calling picked the right function with valid arguments in 5 of 5 cases. The HNSW index found the same neighbors as exact search while being roughly 7 to 10 times faster on 20,000 vectors. The guardrails blocked 75% of attacks they had never seen using rules alone and 88% with a second model acting as judge, without blocking any legitimate message.

To compare against larger models, run the same suite with another provider:

```bash
ANTHROPIC_API_KEY=... make run-all PROVIDER=anthropic
OPENAI_API_KEY=...    make run-all PROVIDER=openai
GEMINI_API_KEY=...    make run-all PROVIDER=gemini
```

Each run writes one Markdown file per project to `results/<provider>/`, so results from different models can be read side by side.

## Requirements

The only hard requirement is **Go 1.22 or newer**. With Go alone you can build everything, run all unit tests and use every command with the offline mock.

To get real answers you need either Ollama running locally or an API key for Anthropic, OpenAI or Google. For the local setup used in the results above, plan for about 2 GB of free disk space and 8 GB of RAM; no GPU is required. Docker is optional and only used to run Qdrant for the vector database project. `make` is convenient but not required, since every target is a plain shell loop over the project folders.

The code was developed and tested on Linux with Go 1.26 and should work the same on macOS and Windows.

## Installation

Clone the repository and check that Go is available:

```bash
git clone https://github.com/natancabral/golang-ai.git
cd golang-ai
go version
```

There are no dependencies to download; every module uses only the standard library.

For local models, install Ollama from https://ollama.com and pull the two models used by default:

```bash
ollama pull qwen2.5:1.5b
ollama pull embeddinggemma-2:270m
```

For hosted models, export the key of the provider you want to use, for example `export ANTHROPIC_API_KEY=...`.

## Running

Run all unit tests (offline, takes a few seconds):

```bash
make test
```

Run every demo and evaluation and save the results:

```bash
make run-all                      # offline mock, about 30 seconds
make run-all PROVIDER=ollama      # local models, roughly 15 to 20 minutes on a laptop
```

You can limit the run to some projects or switch models:

```bash
ONLY="01 06" scripts/run-all.sh ollama
LLM_MODEL=qwen2.5:7b scripts/run-all.sh ollama
```

Or go into any project folder and use its command directly. The sample data (a fictional Brazilian electronics store) is in Portuguese, so questions work best in Portuguese too:

```bash
cd 01-rag
go run ./cmd/rag ask -provider ollama -embed ollama "Em quantos dias posso pedir reembolso?"
```

Each project's README explains its commands, how it works, how to improve it and how to apply it in a company.
