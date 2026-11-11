# Porta de entrada única do projeto. A integração contínua só chama `make ci`.
#
# Nenhum alvo daqui faz requisição à Caixa nem apaga arquivos de dados/.
# Rodar o coletor e o probe contra o site real são tarefas humanas (docs/01-estado.md).

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help

GO      ?= go
GOFILES  = $(shell git ls-files --cached --others --exclude-standard '*.go')

.PHONY: help
help: ## Lista os alvos
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------- Go

.PHONY: fmt
fmt: ## Formata o código Go
	gofmt -w $(GOFILES)

.PHONY: fmt-check
fmt-check: ## Falha se algum arquivo Go não estiver formatado
	@out="$$(gofmt -l $(GOFILES))"; \
	if [ -n "$$out" ]; then echo "Arquivos sem gofmt:"; echo "$$out"; exit 1; fi

.PHONY: vet
vet: ## go vet
	$(GO) vet ./...

.PHONY: test
test: ## Todos os testes, inclusive os de integração (precisa de Docker)
	$(GO) test -race -count=1 ./...

.PHONY: test-short
test-short: ## Só os testes unitários, sem Docker
	$(GO) test -short -count=1 ./...

# ---------------------------------------------------------------- Agregado

.PHONY: ci
ci: fmt-check vet test ## O que a integração contínua roda
