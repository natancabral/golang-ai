# 05, MCP (Model Context Protocol)

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

Every AI application eventually needs to reach the company's data and systems: orders, customers, documents, monitoring. Without a standard, each application builds its own integration with each system, and the number of integrations grows as applications times systems. The Model Context Protocol is an open standard that solves this the same way USB did for devices. A team writes one MCP server for its system, and any compatible application (Claude Code, Claude Desktop, Cursor, VS Code, or an agent of your own) can use it.

An MCP server offers three kinds of things. Tools are functions the model can call. Resources are data the application can read, such as files. Prompts are reusable templates. Underneath, the protocol is JSON-RPC 2.0, and in its most common form the application starts the server as a subprocess and they exchange one JSON message per line over standard input and output.

This project implements the protocol from scratch in Go, without any library, so that you can see exactly what goes over the wire. It contains an example server for the fictional NovaTech store, with tools to look up an order, list late orders and get a (simulated) weather forecast, the store's internal documents as resources, and a prompt template for replying to customers. It also contains a host program that starts any MCP server, lists what it offers and connects its tools to any language model.

## What happened when we ran it

The server answered the handshake and every listing and call correctly, both through the host and with raw JSON typed into its standard input. With the local model, the question "what is the status of order NT-1004 and when should it have arrived?" led the model to call `get_order_status` through MCP and answer that the order from Fábio is late and should have arrived on 27 November 2026. The question "which orders are late and what is their total?" did not work with the small model: it asked the user for an order number instead of calling `list_late_orders`. Calling that tool directly returns the correct list, so the protocol and the server are fine; it is the model's limit, and larger models handle it.

## Using it

```bash
cd 05-mcp
go test ./...
go build -o bin/mcp-server ./cmd/mcp-server
go build -o bin/mcp-host   ./cmd/mcp-host

./bin/mcp-host inspect -server ./bin/mcp-server
./bin/mcp-host call    -server ./bin/mcp-server get_order_status '{"order_id":"NT-1002"}'
./bin/mcp-host read    -server ./bin/mcp-server file:///politicas.txt
./bin/mcp-host prompt  -server ./bin/mcp-server resposta_cliente '{"order_id":"NT-1002","tom":"formal"}'
./bin/mcp-host ask     -server ./bin/mcp-server -provider ollama "Qual o status do pedido NT-1004?"
```

You can also talk to the server without any client, which is the clearest way to understand the protocol:

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./bin/mcp-server
```

Passing `-v` to the server (`-server "./bin/mcp-server -v"`) logs each request to standard error.

To use the server from Claude Code, register it once:

```bash
claude mcp add novatech -- "$(pwd)/bin/mcp-server" -data "$(pwd)/data"
```

For Claude Desktop, add it to `claude_desktop_config.json`:

```json
{ "mcpServers": { "novatech": { "command": "/path/to/05-mcp/bin/mcp-server", "args": ["-data", "/path/to/05-mcp/data"] } } }
```

The host works with third-party servers as well, for example `./bin/mcp-host inspect -server "npx -y @modelcontextprotocol/server-filesystem /tmp"`.

## How it works

A session starts with `initialize`, in which client and server agree on the protocol version and the server declares what it supports. The client then sends `notifications/initialized`, which has no reply. From there the client can call `tools/list`, `tools/call`, `resources/list`, `resources/read`, `prompts/list` and `prompts/get`. In the `ask` command the host lists the tools, gives their definitions to the model, and whenever the model asks for one, forwards the call to the server and hands the result back to the model.

`mcp/protocol.go` defines the message types and error codes. `mcp/server.go` routes methods and checks required arguments. `mcp/client.go` is a client that can have several requests in flight at once and matches replies by id. `novatech/novatech.go` is where the example server's tools live, and the place to start if you want to build your own. `host/host.go` bridges MCP tools and the language model.

Two details are worth knowing. Standard output belongs to the protocol, so the server must never print logs there; they go to standard error. And business errors, such as an order that does not exist, come back as a normal result marked `isError`, so the model can react to them, while protocol errors such as an unknown method come back as JSON-RPC errors.

## Making it better

The obvious first step is to replace the JSON file in `novatech.go` with calls to your own database or API. Each tool needs a clear name, a description that says when to use it, and a JSON Schema for its arguments. Beyond that, the protocol has parts this project does not implement: the HTTP transport (streamable HTTP) for remote servers shared by many users, authentication with OAuth on that transport, change notifications, pagination and resource subscriptions. For production, the official Go SDK (`github.com/modelcontextprotocol/go-sdk`) covers all of that; this project is meant to show what happens underneath. The tests in `host/host_test.go` connect client and server through in-memory pipes, and the same approach works for testing every new tool.

## Using it in a company

The idea that makes MCP valuable in a company is to have one server per domain, maintained by the team that owns the system. The orders team publishes tools to look up status, tracking and cancellations; the CRM team publishes customer search and history; the platform team publishes logs, metrics and deployments; a documents server offers search over policies and manuals; a BI server offers pre-approved read-only queries. Every assistant and agent in the company can then use those systems without a new integration, and developers get the same tools inside Claude Code or their editor.

Security deserves the same care as any internal API. Servers should run with the least privilege possible, preferably read-only. Tools that change data should require confirmation in the host. Authentication should be per user rather than a shared administrator credential, and every `tools/call` should be logged. Third-party MCP servers run code on your machine and should be reviewed like any other dependency. And whatever a tool returns can contain prompt injection, so the guardrails from project 08 apply here too.

A practical start is to pick one system that people query often, expose three to five read-only tools with good descriptions, test them with `mcp-host inspect` and `call` and from Claude Code, and add authentication and auditing before opening the server to other teams.

## Requirements and running

Go 1.22 or newer, with no external dependencies. The server and the `inspect`, `call`, `read` and `prompt` commands need nothing else. The `ask` command needs Ollama with `qwen2.5:1.5b` or an API key. Using the server from Claude Code requires the Claude Code CLI. From this folder, `go test ./...` runs the tests and the build commands above produce both binaries in `bin/`.
