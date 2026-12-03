PROJECTS := $(sort $(wildcard 0*-*))
PROVIDER ?= mock

.PHONY: test test-all vet run-all bench clean

test-all test: ## testes unitários de todos os módulos (offline)
	@for p in $(PROJECTS); do echo "== $$p"; (cd $$p && go test ./...) || exit 1; done

vet:
	@for p in $(PROJECTS); do (cd $$p && go vet ./... && test -z "$$(gofmt -l .)") || exit 1; done

run-all: ## make run-all PROVIDER=ollama|anthropic|openai|gemini|mock
	@scripts/run-all.sh $(PROVIDER)

bench: ## benchmarks Go do banco vetorial
	cd 07-embeddings-vectordb && go test -bench . -run ^$$ ./vector

integration: ## testes que exigem serviços externos (ex.: QDRANT_URL)
	cd 07-embeddings-vectordb && go test -run Qdrant -v ./vector

clean:
	rm -rf results/*/raw 0*/bin 0*/data/index*.json 0*/data/*.model.json 02-fine-tuning/data/out
