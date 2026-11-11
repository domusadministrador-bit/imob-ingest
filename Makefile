# Porta de entrada única do projeto. A integração contínua só chama `make ci`.
#
# Nenhum alvo daqui faz requisição à Caixa nem apaga arquivos de dados/.
# Rodar o coletor e o probe contra o site real são tarefas humanas (docs/01-estado.md).

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help

GO      ?= go
GOFILES  = $(shell git ls-files --cached --others --exclude-standard '*.go')
APP      = $(GO) run ./cmd/app

# O .env, se existir, vale para os alvos que rodam o binário localmente.
ifneq (,$(wildcard .env))
include .env
export $(shell sed -n 's/^\([A-Z_][A-Z0-9_]*\)=.*/\1/p' .env)
endif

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

# ---------------------------------------------------------------- Banco

.PHONY: migrate-up
migrate-up: ## Aplica as migrações pendentes (DATABASE_URL)
	$(APP) migrate up

.PHONY: migrate-down
migrate-down: ## Desfaz a última migração (DATABASE_URL)
	$(APP) migrate down

.PHONY: migrate-status
migrate-status: ## Situação das migrações (DATABASE_URL)
	$(APP) migrate status

.PHONY: migrate-new
migrate-new: ## Cria uma migração vazia: make migrate-new name=descricao
	@test -n "$(name)" || { echo "informe name=descricao_em_snake_case"; exit 1; }
	@last=$$(ls db/migrations/*.sql | sed -E 's|.*/0*([0-9]+)_.*|\1|' | sort -n | tail -1); \
	file=$$(printf 'db/migrations/%05d_%s.sql' $$((last + 1)) "$(name)"); \
	printf -- '-- +goose Up\n\n-- +goose Down\n' > "$$file"; \
	echo "criada: $$file"

# ---------------------------------------------------------------- Docker Compose

.PHONY: up
up: ## Sobe todos os serviços em segundo plano
	docker compose up -d --build

.PHONY: down
down: ## Para os serviços (mantém o volume do banco)
	docker compose down

.PHONY: logs
logs: ## Acompanha os logs dos serviços
	docker compose logs -f

.PHONY: db-up
db-up: ## Sobe só o banco, para rodar o binário fora do Docker
	docker compose up -d --wait db

# ---------------------------------------------------------------- Agregado

.PHONY: ci
ci: fmt-check vet test ## O que a integração contínua roda
