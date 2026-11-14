# Imagem do binário app (api, worker, probe e import).
# Construída pelo docker compose a partir da raiz do repositório.

# Go
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app ./cmd/app

# Execução
FROM alpine:3.24
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 imob
COPY --from=build /out/app /usr/local/bin/app
USER imob
EXPOSE 8080
ENTRYPOINT ["app"]
CMD ["api"]
