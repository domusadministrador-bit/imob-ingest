# Comandos do Imob. A integração contínua roda só `make ci`.
# Nenhum alvo faz requisição à Caixa nem apaga arquivos de dados/.

DB_URL=postgresql://imob:imob@localhost:54320/imob?sslmode=disable

# Ferramentas com versão fixa, rodadas com `go run` (nada para instalar).
MIGRATE=go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
MOCKERY=go run github.com/vektra/mockery/v3@v3.9.1

# Arquivos produzidos por `make generate`. Ficam no git.
GENERATED=':(glob)**/mocks_test.go' web/openapi.json

# Banco e serviços

postgres:
	docker compose up -d --wait db

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

# Migrações (golang-migrate)

migrateup:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose up

migrateup1:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose up 1

migratedown:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose down

migratedown1:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose down 1

new_migration:
	$(MIGRATE) create -ext sql -dir db/migration -seq $(name)

# Código gerado

mock:
	$(MOCKERY)

openapi:
	go run ./cmd/app openapi > web/openapi.json

generate: mock openapi

generate-check: generate
	git diff --exit-code -- $(GENERATED)
	@test -z "$$(git status --porcelain -- $(GENERATED))" || { git status --short -- $(GENERATED); exit 1; }

# Go

fmt:
	gofmt -w $$(git ls-files '*.go')

fmt-check:
	@test -z "$$(gofmt -l $$(git ls-files '*.go'))" || { gofmt -l $$(git ls-files '*.go'); exit 1; }

vet:
	go vet ./...

test:
	go test -race -count=1 ./...

test-short:
	go test -short -count=1 ./...

server:
	go run ./cmd/app api

coletor:
	go build -o bin/coletor ./cmd/coletor

ci: fmt-check vet generate-check test

.PHONY: postgres up down logs migrateup migrateup1 migratedown migratedown1 new_migration \
	mock openapi generate generate-check fmt fmt-check vet test test-short server coletor ci
