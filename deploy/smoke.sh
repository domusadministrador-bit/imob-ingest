#!/bin/sh
# Sobe o docker compose e confere que tudo responde. Uso: make smoke
set -eu

api="http://127.0.0.1:${HOST_API_PORT:-8080}"
mailpit="http://127.0.0.1:${HOST_MAILPIT_PORT:-8025}"

docker compose up -d --build --wait db api worker mailpit

check() { # nome, url, trecho esperado na resposta
	if curl -fsS "$2" | grep -q "$3"; then
		echo "ok      $1"
	else
		echo "FALHOU  $1 ($2 sem \"$3\")"
		exit 1
	fi
}

check "sonda de prontidão"   "$api/readyz"         "ok"
check "API /api/v1/health"   "$api/api/v1/health"  '"database":"ok"'
check "SPA"                  "$api/"               'id="root"'
check "página /robo"         "$api/robo"           "ImobBot"
check "Mailpit"              "$mailpit/"           "Mailpit"

for _ in $(seq 1 30); do
	if docker compose logs worker 2>/dev/null | grep -q '"msg":"heartbeat"'; then
		echo "ok      tarefa heartbeat no worker"
		exit 0
	fi
	sleep 1
done
echo "FALHOU  o worker não executou a tarefa heartbeat em 30 s"
exit 1
