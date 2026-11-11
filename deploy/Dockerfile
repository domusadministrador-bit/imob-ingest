# Imagem do binário app (api, worker e probe), com a SPA embutida.
# Construída pelo docker compose a partir da raiz do repositório.

# Front: gera internal/platform/webui/dist
FROM node:26-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Go
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/platform/webui/dist ./internal/platform/webui/dist
RUN CGO_ENABLED=0 go build -tags embedspa -o /out/app ./cmd/app

# Execução
FROM alpine:3.24
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 imob
COPY --from=build /out/app /usr/local/bin/app
USER imob
EXPOSE 8080
ENTRYPOINT ["app"]
CMD ["api"]
