# 03, Prompt engineering

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

Prompt engineering is the practice of writing instructions that get better answers out of the same model, without training anything. It is the cheapest lever you have, and it is usually the first one worth pulling. It is also easy to do badly by intuition, which is why this project treats prompts the way you would treat code: each technique is a template, and each one is measured against tasks whose answers are known.

There are six techniques. Zero-shot gives only the instruction. Few-shot adds solved examples. Role prompting puts an expert persona in the system prompt. Chain-of-thought asks the model to reason step by step and write the final answer on a separate last line. Structured output asks for JSON with a reasoning field and an answer field. Self-consistency runs chain-of-thought five times with some randomness and takes a majority vote. The sixteen tasks in `data/tasks.jsonl` are eight multi-step math problems with small traps and eight sentiment classifications, some of them sarcastic.

## What happened when we ran it

With the small local model (`qwen2.5:1.5b`), zero-shot, few-shot and role prompting all got 0 of 8 math problems right. Chain-of-thought got 5 of 8, and so did self-consistency. Structured JSON got 4, largely because its reasoning field works as a chain of thought in disguise. On sentiment, the simple techniques were already at 7 of 8 and the elaborate ones did not help.

The lessons are typical. Problems with several steps need room to think, and asking for the reasoning is what gives the model that room. Few-shot examples that show only the answer do not teach the path to the answer. Self-consistency used about five times more tokens than plain chain-of-thought and took three minutes instead of forty seconds, without doing better on this model, so expensive techniques need to prove their value. And for simple tasks, extra reasoning only adds cost.

## Using it

```bash
cd 03-prompt-engineering
go test ./...

go run ./cmd/prompteng list                                          # available techniques
go run ./cmd/prompteng show -technique chain-of-thought -kind math   # print the exact prompt
go run ./cmd/prompteng run -provider ollama -technique few-shot -kind sentiment "Chegou rápido, mas quebrado."
go run ./cmd/prompteng compare -provider ollama -v                   # full table plus every answer
go run ./cmd/prompteng compare -provider anthropic -kind math
go run ./cmd/prompteng compare -provider ollama -technique self-consistency
```

`show` is the best place to start, because it prints exactly what each technique sends to the model. `compare` produces a table with the score per task type, the average number of tokens and the total time, so quality and cost can be weighed together.

To add your own tasks, append lines to `data/tasks.jsonl` with `kind`, `input` and `answer`. For a new kind of task, such as extracting fields from an email, add its instruction and examples in `prompt/prompt.go` and teach the `Parse` function how to read the answer.

## How it works

Each technique is a pair of Go `text/template` templates (system and user) plus a few settings: whether to ask for JSON, the temperature and the number of samples. The evaluator renders the prompt, calls the model, extracts the final answer and compares it to the expected one, with a small tolerance for numbers written as "39,80" or "39.8".

Extracting the answer is half the work. Asking the model to finish with a line like `Resposta: 85` is what makes chain-of-thought both measurable and usable by a program that needs only the number. The parser looks for that line first, then for a JSON `answer` field, then falls back to the last number in the text.

## Making it better

Be specific about who the answer is for, its format and length, its language and what to do when the information is missing. Separate instructions from data with clear delimiters, which also helps against prompt injection. Give examples that show the reasoning, not just the result. Ask for structured output whenever another program will read the answer. Ask for reasoning on multi-step tasks and leave it out on trivial ones. Use temperature zero for tasks with one right answer. Keep prompts in version control and rerun `compare` after every change, because prompts regress in ways that are hard to notice by reading them. And test with more than one model, since what works on a large model can fail on a small one.

Some experiments worth trying here: create a technique that combines few-shot with chain-of-thought, using examples that include the reasoning, and see whether it beats plain chain-of-thought; run `compare` with two or three providers and build a table of accuracy against cost; change the number of self-consistency samples to three and to nine.

## Using it in a company

Prompting is where most of the day-to-day quality work in AI products happens. It drives the tone and structure of customer support answers, extraction of data from emails and documents into JSON, classification and triage before anyone considers fine-tuning, and reports and summaries that must follow a fixed layout.

Teams that do this well keep a versioned library of prompts with an owner and a change history, maintain an evaluation set of thirty to a hundred real cases for each important prompt (`tasks.jsonl` is a small model of this), run that evaluation automatically before a prompt change is released, and run A/B tests in production against business metrics such as resolution rate and satisfaction. They also watch the number of tokens per call, since chain-of-thought and self-consistency multiply the bill.

Two warnings. A prompt is not a security boundary; instructions can be overridden by a determined user, which is what project 08 is about. And very long prompts become expensive and fragile; when a prompt grows to several pages, that is usually a sign that the knowledge belongs in RAG or the behavior belongs in fine-tuning. Model upgrades can also break prompts that used to work, which is one more reason to keep the evaluation running.

## Requirements and running

Go 1.22 or newer, with no external dependencies. For real results, Ollama with `qwen2.5:1.5b` or an API key for Anthropic, OpenAI or Google. A full `compare` on the local model takes around five minutes, most of it spent on self-consistency. From this folder, `go test ./...` runs the tests and `go run ./cmd/prompteng` lists the commands.
