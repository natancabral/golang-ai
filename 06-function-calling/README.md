# 06, Function calling

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

Function calling, also called tool use, is how a language model talks to your system. You describe your functions to the model, each with a name, a description and a JSON Schema for its arguments. When a question needs one of them, the model does not answer in prose; it replies with a structured request such as `{"name": "get_order_status", "args": {"order_id": "NT-1002"}}`. Your code checks that request, runs the function, and sends the result back so the model can write the final answer.

The important point is that the model never executes anything. Your code does, which means your code decides what is allowed, validates every argument and keeps a record of every call. The model only suggests.

This project builds that cycle around a small in-memory order database for the fictional NovaTech store, with four functions: look up an order, cancel an order, list the orders of a customer and calculate shipping for a postal code and weight. Every call is validated against its JSON Schema before it runs, business rules live in the code (an order that has already shipped cannot be cancelled), and when the model sends invalid arguments the error goes back to it with a request to fix them.

## What happened when we ran it

Five questions, run against the local model (`qwen2.5:1.5b`): an order status, a shipping quote, a cancellation with a reason, a customer's orders, and an unrelated question about the capital of France that should not trigger any function. In the first run the model got 4 of 5. For the shipping question it said it needed more data instead of calling the function. The fix was a single sentence in the function's description, "use it whenever someone asks how much shipping costs", after which it got 5 of 5, including converting "2,5 kg" into the number 2.5 and choosing the right value ("arrependimento") from the list of allowed cancellation reasons. The description of a function is part of the prompt, and it deserves the same care.

## Using it

```bash
cd 06-function-calling
go test ./...

go run ./cmd/funccall schemas -format openai        # the same functions in each provider's format
go run ./cmd/funccall schemas -format anthropic
go run ./cmd/funccall schemas -format gemini
go run ./cmd/funccall call calculate_shipping '{"cep":"123","weight_kg":50}'
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1003, me arrependi"
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1004"
go run ./cmd/funccall bench -provider ollama
```

`schemas` prints how the same function is declared for OpenAI, Anthropic, Gemini and Ollama, which differ in small but annoying ways. `call` runs a function without any model, which is handy for seeing the validator at work: the example above fails because the postal code has the wrong format and the weight is above the 30 kg limit. `ask` shows each call the model made and what happened to it. The second `ask` example is refused by a business rule, because that order is already in transit. `bench` runs the five questions and prints a table.

To add your own function, register it in `fc/store.go`:

```go
r.Register(Function{
    Name:        "get_invoice",
    Description: "Fetches a copy of the payment slip for an order. Use it when the customer asks for a slip or an invoice.",
    Parameters: obj(map[string]any{
        "order_id": map[string]any{"type": "string", "pattern": `^NT-\d{4}$`},
    }, "order_id"),
    Handler: func(ctx context.Context, a map[string]any) (any, error) { /* call your system */ },
})
```

## How it works

`fc/schema.go` is a small JSON Schema validator covering type, required fields, enum, pattern, minimum and maximum, minimum length and `additionalProperties: false`. It also converts values that models often get slightly wrong, such as a number sent as the string "2,5", when the conversion is safe. `fc/registry.go` holds the registry, the dispatcher that refuses unknown functions and invalid arguments, and the loop that runs question, call, validation, execution and answer. `fc/store.go` holds the order database and the functions. `fc/bench.go` holds the benchmark.

The self-correction loop is simple and effective. If the model asks for `get_order_status` with `order_id: "1002"`, validation fails because the pattern requires `NT-` followed by four digits. Instead of crashing, the system sends back "order_id does not match ^NT-\d{4}$, fix the parameters and try again", and on the next round the model sends `NT-1002`. One of the tests checks exactly this.

## Making it better

Write descriptions that say when to use each function, not just what it does; that alone moved the result from 4 to 5 out of 5. Make schemas as strict as you can, with enums, patterns and limits, because the model gets more right when the options are narrow and the validator catches the rest. When there are dozens of functions, select the relevant ones for each question first, by category or by embedding similarity, instead of sending all of them every time. Make functions that change data idempotent, since models sometimes repeat a call. The loop already accepts several calls in the same reply, which is useful for independent lookups. And extend the benchmark with real questions, including the awkward ones: wrong IDs, orders that do not exist, requests that should be refused.

## Using it in a company

The typical uses are the everyday questions that require a system lookup or action: order status, a copy of a payment slip, tracking, scheduling an exchange in customer service; stock and price checks or creating a quote in the ERP for sales; vacation balance and pay slips in HR; service status, password reset with verification, and opening a ticket in IT.

It helps to understand how this relates to the neighbouring projects. Function calling is the mechanism by which a model asks for a call. MCP (project 05) is a standard way to publish tools so that many applications can use them. An agent (project 04) is a loop that uses tools over several steps. In practice they combine: an agent uses function calling to call tools that a team published through MCP.

On security, never trust the identifiers the model sends. The handler must check that the logged-in user is allowed to see or cancel that specific order. Irreversible actions need explicit confirmation from the user. Every call should be logged with the function, the arguments, the result and the user, and the number of calls per conversation should be limited. A good way to start is to list the five most common questions that need data from a system, create one function for each with a strict schema, add validation, authorization and logging to all of them, and run the benchmark with real questions on two or three models.

## Requirements and running

Go 1.22 or newer, with no external dependencies. The `schemas` and `call` commands need nothing else; `ask` and `bench` need Ollama with `qwen2.5:1.5b` or an API key for Anthropic, OpenAI or Google. From this folder, `go test ./...` runs the tests and `go run ./cmd/funccall` lists the commands.
