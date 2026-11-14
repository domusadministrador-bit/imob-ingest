# Comandos do Imob. A integração contínua roda só `make ci`.
# Nenhum alvo faz requisição à Caixa nem apaga arquivos de dados/.

DB_URL=postgresql://imob:imob@localhost:54320/imob?sslmode=disable

# Ferramentas com versão fixa, rodadas com `go run` (nada para instalar).
MIGRATE=go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
SQLC=CGO_ENABLED=0 go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
MOCKERY=go run github.com/vektra/mockery/v3@v3.9.1

# Arquivos produzidos por `make generate`. Ficam no git.
GENERATED=db/sqlc ':(glob)**/mocks_test.go' api/openapi.json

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

sqlc:
	$(SQLC) generate

mock:
	$(MOCKERY)

# Contrato da API de dados. Quem consome (o app) gera o cliente a partir deste arquivo.
openapi:
	go run ./cmd/app openapi > api/openapi.json

generate: sqlc mock openapi

generate-check: generate
	git diff --exit-code -- $(GENERATED)
	@test -z "$$(git ls-files --others --exclude-standard -- $(GENERATED))" || \
		{ echo "arquivos gerados fora do git:"; git ls-files --others --exclude-standard -- $(GENERATED); exit 1; }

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

# Aplica ao catálogo os arquivos de dados/bruto/ ainda não aplicados (DATA_DIR, DATABASE_URL)
import:
	go run ./cmd/app import

# Geocodificador (workers-py/geocode): testes dentro da imagem, sem baixar o cadastro
geocoder-test:
	docker build -q -t imob-geocoder workers-py/geocode
	docker run --rm imob-geocoder python -m pytest -q

build:
	go build -o bin/app ./cmd/app

smoke:
	deploy/smoke.sh

ci: fmt-check vet generate-check test

.PHONY: postgres up down logs migrateup migrateup1 migratedown migratedown1 new_migration \
	sqlc mock openapi generate generate-check fmt fmt-check vet test test-short server coletor import \
	geocoder-test build smoke ci
