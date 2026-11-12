#!/bin/sh
# Sobe o docker compose e confere que tudo responde. Uso: make smoke
set -eu

api="http://127.0.0.1:${HOST_API_PORT:-8080}"
mailpit="http://127.0.0.1:${HOST_MAILPIT_PORT:-8025}"

# O admin só existe com senha; o smoke usa uma senha própria se o .env não tiver.
export ADMIN_PASSWORD="${ADMIN_PASSWORD:-smoke-admin}"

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
check "API /api/v1/listings" "$api/api/v1/listings" '"items"'
check "API do mapa"          "$api/api/v1/listings/map" '"FeatureCollection"'
check "SPA"                  "$api/"               'id="root"'
check "página /robo"         "$api/robo"           "ImobBot"
check "Mailpit"              "$mailpit/"           "Mailpit"

if curl -fsS -u "admin:$ADMIN_PASSWORD" "$api/admin" | grep -q "Coleta da lista da Caixa"; then
	echo "ok      admin da coleta"
else
	echo "FALHOU  admin da coleta ($api/admin)"
	exit 1
fi
if curl -fsS -u "admin:$ADMIN_PASSWORD" "$api/admin/geo" | grep -q "Qualidade da localização"; then
	echo "ok      admin da localização"
else
	echo "FALHOU  admin da localização ($api/admin/geo)"
	exit 1
fi
if docker compose logs worker 2>/dev/null | grep -q "coleta diária desligada"; then
	echo "ok      coleta desligada no worker"
else
	echo "FALHOU  o worker não confirmou a coleta desligada"
	exit 1
fi

for _ in $(seq 1 30); do
	if docker compose logs worker 2>/dev/null | grep -q '"msg":"heartbeat"'; then
		echo "ok      tarefa heartbeat no worker"
		exit 0
	fi
	sleep 1
done
echo "FALHOU  o worker não executou a tarefa heartbeat em 30 s"
exit 1
