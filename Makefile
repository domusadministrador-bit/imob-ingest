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

# Geradores, com versão fixa. Rodam com `go run`, sem instalação global.
# Ao atualizar, registre a versão em docs/01-estado.md.
SQLC_VERSION    := v1.31.1
MOCKERY_VERSION := v3.9.1
# CGO_ENABLED=0 faz o sqlc usar o analisador em WASM e dispensa compilador C.
SQLC    = CGO_ENABLED=0 $(GO) run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
MOCKERY = $(GO) run github.com/vektra/mockery/v3@$(MOCKERY_VERSION)

# Tudo o que `make generate` produz. Fica commitado.
GENERATED = ':(glob)**/mocks_test.go' ':(glob)internal/**/sqlcgen/**' web/openapi.json \
            web/src/api/schema.d.ts web/src/routeTree.gen.ts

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

.PHONY: coletor
coletor: ## Compila o coletor em bin/coletor, para o agendamento diário
	$(GO) build -o bin/coletor ./cmd/coletor

.PHONY: run-api
run-api: ## Roda a API fora do Docker (precisa do banco: make db-up)
	$(APP) api

# ---------------------------------------------------------------- Código gerado

.PHONY: generate
generate: generate-mocks generate-openapi ## sqlc, mocks, OpenAPI e cliente TypeScript

.PHONY: generate-mocks
generate-mocks: ## Dublês das portas (mockery)
	$(MOCKERY)

.PHONY: generate-openapi
generate-openapi: ## Contrato OpenAPI em web/openapi.json
	@mkdir -p web
	$(APP) openapi > web/openapi.json.tmp
	@mv web/openapi.json.tmp web/openapi.json

# Compara o estado dos arquivos gerados antes e depois de gerar de novo. Numa cópia limpa
# (a CI) equivale a exigir que o commit traga o código gerado em dia.
GEN_STATE = { git diff --no-ext-diff -- $(GENERATED); \
              git ls-files --others --exclude-standard -z -- $(GENERATED) | xargs -0 -r sha256sum; } | sha256sum

.PHONY: generate-check
generate-check: ## Falha se o código gerado estiver desatualizado
	@before="$$($(GEN_STATE))"; \
	$(MAKE) --no-print-directory generate >/dev/null; \
	after="$$($(GEN_STATE))"; \
	if [ "$$before" != "$$after" ]; then \
		echo "Código gerado desatualizado. Rode 'make generate' e faça commit:"; \
		git status --short -- $(GENERATED); \
		exit 1; \
	fi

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
ci: fmt-check vet generate-check test ## O que a integração contínua roda
