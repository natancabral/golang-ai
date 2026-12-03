# 04, AI agents

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

A chatbot answers; an agent acts. An agent is a language model running inside a loop. It receives a goal, decides which tool to use, looks at the result, decides the next step, and keeps going until it can give a final answer. To add up the late orders in a spreadsheet, for example, it reads the file first, then passes the right numbers to a calculator, and only then answers.

This project implements that loop in Go together with a handful of tools: a calculator with its own expression parser, a clock, file reading and listing restricted to a sandbox folder, a search over meeting notes, and an HTTP client that only reaches domains on an allowlist. It keeps a trace of every step, has a step limit, can remember previous turns of a conversation, and has an optional planning mode in which the model writes a plan before acting. A benchmark of six goals, including one that tries to read `/etc/passwd`, checks the answer and which tools were actually used.

## What happened when we ran it

With the small local model (`qwen2.5:1.5b`), the agent reached 4 of the 6 goals. It solved the arithmetic with the calculator, used the clock to tell the day of the week, read the CSV and counted the late orders, found the person responsible for Friday's deploy in the notes, and was blocked from leaving the sandbox. It failed when it had to read the CSV and then add up the values it found: instead of reading first, it sent the calculator something that looked like SQL. Chaining two dependent steps is exactly where larger models make the difference, so this goal is a useful yardstick when you try other providers.

The runs also exposed two problems in the code, both now fixed. The small model sometimes wrote the tool call as plain JSON text instead of using the proper tool-call field, so the agent took it for a final answer. The LLM client now recognizes that pattern, but only for tools that were actually declared. And when the calculator failed, its error message did not say what it accepts, so the model simply gave up. The message now includes an example of a valid expression.

## Using it

```bash
cd 04-ai-agents
go test ./...

go run ./cmd/agent tools
go run ./cmd/agent run -provider ollama "Quantos pedidos atrasados há em pedidos.csv?"
go run ./cmd/agent run -provider anthropic -plan "Some os valores dos pedidos atrasados de pedidos.csv"
go run ./cmd/agent chat -provider ollama
go run ./cmd/agent bench -provider ollama
go run ./cmd/agent bench -provider ollama -model qwen2.5:7b
```

`run` prints a trace on the terminal such as `[1] read_file(path="pedidos.csv") -> id,cliente,valor,status...`, which is the best way to understand what the model is doing. `chat` keeps a conversation with memory. `bench` runs the six goals and prints a table. The useful flags are `-plan`, `-max-steps`, `-workspace` for the sandbox folder and `-allow` for the domains `http_get` may reach.

Adding a tool means implementing a small interface in `agent/tools.go`:

```go
type Tool interface {
    Def() llm.Tool                                          // name, description and JSON Schema
    Run(ctx context.Context, args map[string]any) (string, error)
}
```

and registering it in `DefaultTools`. The description is what the model reads to decide when to use the tool, so write it the way you would explain it to a colleague, including when it should be used.

## How it works

`agent/agent.go` holds the loop. Each iteration sends the conversation and the tool definitions to the model. If the model asks for tools, the agent runs them, appends the results to the conversation and goes around again; if it answers with text, that is the final answer. Tool errors are not exceptions: they go back to the model as observations starting with `ERRO:`, so it has a chance to fix its arguments. The loop stops after a fixed number of steps to avoid runaway costs. `agent/tools.go` holds the tools, including the sandbox check that rejects `../` and absolute paths, and `agent/bench.go` holds the benchmark.

## Making it better

The model matters more here than anywhere else in this repository, because agents combine every hard part: understanding the goal, choosing tools, reading results and planning. Use the best model your budget allows for the reasoning, and a cheaper one for simple steps if needed.

After the model, the next levers are descriptions and error messages, since both are read by the model and are effectively part of the prompt. Fewer, clearer tools work better than many similar ones. Higher-level tools are more reliable than low-level ones: a `sum_orders(status)` tool solves in one step what `read_file` plus `calculator` needs two steps for. The planning mode is a starting point; a reflection step at the end, where the model checks its own answer against the goal, is a natural next addition. For long conversations, summarize old turns or store facts in a vector database such as the one in project 07. And grow the benchmark with real goals from your own work, running it after every model or prompt change.

## Using it in a company

Good first candidates are repetitive tasks with clear success criteria: checking late orders and opening tickets with the carrier, first-level technical support that consults service status and the knowledge base, answering data questions by turning them into approved queries, reconciling records between systems, triaging alerts and incidents.

Safety rules here are not optional. Give each tool the least privilege it needs, starting with read-only access. Require a person to approve anything irreversible, such as payments, deletions or emails to customers. Use sandboxes and allowlists for files, domains and commands. Set limits on steps, time and cost per task. Keep the full trace of every run, with who asked, what the agent did and with which data. And put guardrails (project 08) on the input and on the output, remembering that text read by tools, such as an email or a web page, can also contain prompt injection.

A typical architecture has an orchestrator running the loop, tools exposed through function calling (project 06) or MCP servers (project 05), a policy layer for approvals and limits, and logs feeding observability and evaluation. The numbers to watch are success rate per type of task, average number of steps, cost per task, how often a person has to intervene and security incidents, which should be zero. Start with a small, low-risk flow, read-only tools, a benchmark of at least twenty real goals, and a weekly review of traces during the pilot.

## Requirements and running

Go 1.22 or newer, with no external dependencies. For real runs, Ollama with `qwen2.5:1.5b` (or a larger model such as `qwen2.5:7b`) or an API key for Anthropic, OpenAI or Google. From this folder, `go test ./...` runs the tests and `go run ./cmd/agent` lists the commands.
