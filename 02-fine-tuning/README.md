# 02, Fine-tuning

English | [Português](README.pt-BR.md) | [Español](README.es.md) | [Français](README.fr.md)

Fine-tuning means teaching a model a behavior by showing it examples. You collect pairs of "input" and "ideal output", and the training process adjusts the model so it reproduces that pattern: a classification scheme, a response format, a tone of voice. The rule worth remembering is that fine-tuning teaches form and RAG teaches facts. If you want the model to know your refund policy, use RAG. If you want it to always answer in JSON, in your brand's voice, sorting tickets the way your support team does, that is a job for fine-tuning.

This project walks through the whole cycle with 48 support tickets from the fictional NovaTech store, labeled in four categories: billing (`cobranca`), delivery (`entrega`), technical (`tecnico`) and cancellation (`cancelamento`). It validates the dataset, exports it in the formats used by OpenAI, Gemini and Ollama, can submit a real training job to OpenAI, and also trains a small classifier locally in pure Go so that you can compare every option on the same test set without spending anything.

## What happened when we ran it

The dataset was split into 32 tickets for training and 16 for testing, keeping the same proportion of each category in both. Asking the local model (`qwen2.5:1.5b`) with only the list of categories got 81% right. Adding eight examples to the prompt raised it to 94%. A custom Ollama model with the same examples built in also reached 94%. The classifier trained locally on top of embeddings reached 87.5%, trained in under a second, and classified the whole test set in one second instead of four.

With only 32 examples, putting a few of them in the prompt is already enough, which is a common and useful conclusion: try the cheap option first. The trained classifier becomes attractive as volume grows, because once trained it costs almost nothing per call and gets better as you add data.

## Using it

```bash
cd 02-fine-tuning
go test ./...

go run ./cmd/finetune validate                            # empty texts, duplicates, labels, balance
go run ./cmd/finetune train -embed ollama                 # train the local classifier, show the confusion matrix
go run ./cmd/finetune predict -embed ollama "meu boleto não abre"
go run ./cmd/finetune ollama-create -name novatech-suporte
go run ./cmd/finetune compare -provider ollama -embed ollama -custom novatech-suporte
```

To prepare a real fine-tuning job, export the training set in the format of your provider:

```bash
go run ./cmd/finetune export -format openai -out data/out/openai.jsonl
go run ./cmd/finetune export -format gemini -out data/out/gemini.jsonl
go run ./cmd/finetune export -format ollama -out data/out/Modelfile
```

And to actually train on OpenAI (this costs money):

```bash
export OPENAI_API_KEY=...
go run ./cmd/finetune submit-openai -base-model gpt-4o-mini-2024-07-18
go run ./cmd/finetune status-openai -job ftjob-XXXX
go run ./cmd/finetune compare -provider openai -model ft:gpt-4o-mini-2024-07-18:your-org::XXXX -embed openai
```

To use your own data, replace `data/tickets.jsonl` with lines such as `{"text": "...", "label": "..."}` and adjust the label list, the label descriptions and the brand replies in `finetune/dataset.go`. Run `validate` before anything else. Useful flags are `-epochs`, `-lr`, `-test` (the share kept for testing), `-seed` and `-shots`.

## How it works

`finetune/dataset.go` loads and validates the data and performs the stratified split. `finetune/export.go` writes the provider formats; the output the model is taught to produce is a JSON object with the category and a short reply in the brand's tone, so the same dataset teaches both classification and style. `finetune/classifier.go` is a multinomial logistic regression trained with gradient descent and L2 regularization. `finetune/llmclassify.go` asks a model for the category, parses the answer and builds the confusion matrix, and `finetune/remote.go` talks to the OpenAI fine-tuning API and to Ollama.

The local classifier is the cheapest form of fine-tuning there is, often called linear probing. The embedding model stays frozen, since it already understands the text, and only a final layer that maps a vector to a category is trained. It runs on any CPU.

One thing worth being clear about: `ollama-create` does not change any weights. It builds a model that carries the system prompt and the examples with it. That is useful to standardize behavior locally and as a baseline, but it is not real fine-tuning.

## Making it better

The biggest gains come from data. Fifty to a hundred real examples per category change the results much more than any parameter, and examples taken from real tickets beat invented ones. Read the confusion matrix: it shows exactly which categories get mixed up, and the cause is often ambiguous labeling, such as "I want my money back" sitting between billing and cancellation. Write down a labeling guide with examples and counterexamples for those borderline cases.

Better embeddings (`-embed openai` or `-embed gemini`) usually help the classifier. Use the confidence returned by `predict` and send anything below about 60% to a person. Run with different `-seed` values to see how much the accuracy varies; with small datasets the variation is larger than it seems.

Real fine-tuning is worth it when examples in the prompt are no longer enough, when the prompt has become long and expensive, when the output format must be very strict, or when you want a smaller, cheaper model to behave like a larger one. For open models, the exported JSONL can be used with LoRA tools such as Unsloth or Axolotl, and the result can be loaded back into Ollama.

## Using it in a company

The typical uses are ticket and email triage, moderation and compliance flags, extracting fields from invoices and contracts into a fixed JSON format, and standardizing the tone of customer replies. For knowledge about the company, use RAG instead; a fine-tuned model does not reliably memorize facts and becomes outdated the moment a policy changes.

A sensible process starts with clear labels and a labeling guide, then real data with personal information removed (project 08 masks CPF numbers, emails and cards), then a test set that never goes into training. Measure the zero-shot and few-shot baseline first, because it is often good enough. Train, compare on the same test set and only promote the new model if it wins clearly. In production, sample predictions to check accuracy, watch for new kinds of tickets that the model has never seen, and retrain periodically.

Training itself is cheap; curating data is where the cost is. A fine-tuned model is tied to its base model, so switching providers means training again. Perfect accuracy on the training data with poor results on the test set means overfitting, usually from too little or too repetitive data. And customer data used for training needs a legal basis under data protection laws such as LGPD or GDPR, which is another reason to anonymize first.

## Requirements and running

Go 1.22 or newer, with no external dependencies. The local classifier needs an embedding model (Ollama with `embeddinggemma-2:270m`, or an OpenAI or Gemini key); the mock embedder also works for experimenting. Comparisons with a language model need Ollama with `qwen2.5:1.5b` or an API key. Submitting a real job requires an OpenAI key and has a cost. From this folder, `go test ./...` runs the tests and `go run ./cmd/finetune` lists the commands.
