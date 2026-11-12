"""Geocodificador em lote do Imob.

Pega tarefas pendentes em geocode_jobs, roda o geocodebr (Ipea, sobre o cadastro de
endereços do Censo 2022) e grava o resultado completo na própria tarefa. O worker Go
aplica o resultado em listings. Não tem HTTP: conversa só pela tabela
(docs/03-arquitetura.md, seção 1).
"""

import json
import logging
import math
import os
import time

import psycopg

log = logging.getLogger("geocode")

BATCH = int(os.environ.get("GEOCODE_BATCH", "2000"))
IDLE_SECONDS = int(os.environ.get("GEOCODE_IDLE_SECONDS", "60"))
CACHE_DIR = os.environ.get("GEOCODE_CACHE_DIR", "/cache")

# Campos do resultado do geocodebr guardados na tarefa (docs/04-dados-caixa.md, 6.1).
RESULT_FIELDS = ("lat", "lon", "precisao", "desvio_metros", "endereco_encontrado",
                 "cod_setor", "contagem_cnefe", "tipo_resultado")

CLAIM = """
UPDATE geocode_jobs SET status = 'running', attempts = attempts + 1, updated_at = now()
WHERE listing_id IN (
    SELECT listing_id FROM geocode_jobs
    WHERE status = 'pending'
    ORDER BY queued_at
    LIMIT %s
    FOR UPDATE SKIP LOCKED
)
RETURNING listing_id::text, input
"""

FINISH = """
UPDATE geocode_jobs SET status = 'done', result = %s, error = NULL, updated_at = now()
WHERE listing_id = %s AND status = 'running'
"""

FAIL = """
UPDATE geocode_jobs SET status = 'failed', error = %s, updated_at = now()
WHERE listing_id = ANY(%s) AND status = 'running'
"""


def build_frame(rows):
    """Monta a tabela de entrada do geocodebr a partir das tarefas (id, input)."""
    import polars as pl

    return pl.DataFrame(
        {
            "id": [r[0] for r in rows],
            "logradouro": [r[1].get("logradouro") or None for r in rows],
            "numero": [r[1].get("numero") for r in rows],
            "localidade": [r[1].get("localidade") or None for r in rows],
            "municipio": [r[1].get("municipio") or None for r in rows],
            "estado": [r[1].get("estado") or None for r in rows],
        },
        schema={"id": pl.Utf8, "logradouro": pl.Utf8, "numero": pl.Int64, "localidade": pl.Utf8,
                "municipio": pl.Utf8, "estado": pl.Utf8},
    )


def to_result(row):
    """Guarda só os campos usados; NaN vira nulo para caber em JSON."""
    out = {}
    for field in RESULT_FIELDS:
        value = row.get(field)
        if isinstance(value, float) and math.isnan(value):
            value = None
        out[field] = value
    return out


def geocode_rows(rows):
    """Roda o geocodebr e devolve {id da tarefa: resultado}. Endereço que o geocodebr não
    devolve fica com resultado vazio: o worker Go grava precisão none."""
    import polars as pl
    from geocodebr import definir_campos, geocode

    campos = definir_campos(logradouro="logradouro", numero="numero", localidade="localidade",
                            municipio="municipio", estado="estado")
    table = geocode(enderecos=build_frame(rows), campos_endereco=campos, resultado_completo=True,
                    resolver_empates=True, verboso=False)
    results = {r[0]: {} for r in rows}
    for row in pl.from_arrow(table).iter_rows(named=True):
        results[row["id"]] = to_result(row)
    return results


def run_batch(conn):
    with conn.transaction():
        rows = conn.execute(CLAIM, (BATCH,)).fetchall()
    if not rows:
        return 0
    started = time.monotonic()
    try:
        results = geocode_rows(rows)
    except Exception as exc:  # o lote inteiro falha; o worker Go grava precisão none
        log.exception("falha no geocodebr; %d tarefas marcadas como falhas", len(rows))
        with conn.transaction():
            conn.execute(FAIL, (str(exc)[:500], [r[0] for r in rows]))
        return len(rows)
    with conn.transaction():
        with conn.cursor() as cur:
            cur.executemany(FINISH, [(json.dumps(res), job_id) for job_id, res in results.items()])
    log.info("lote de %d endereços localizado em %.1f s", len(rows), time.monotonic() - started)
    return len(rows)


def main():
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s: %(message)s")
    from geocodebr import definir_pasta_cache

    definir_pasta_cache(CACHE_DIR, verboso=False)
    dsn = os.environ["DATABASE_URL"]
    log.info("geocodificador no ar; lotes de até %d, cache em %s", BATCH, CACHE_DIR)
    while True:
        try:
            with psycopg.connect(dsn) as conn:
                while run_batch(conn):
                    pass
        except psycopg.OperationalError:
            log.exception("banco indisponível; nova tentativa em %d s", IDLE_SECONDS)
        time.sleep(IDLE_SECONDS)


if __name__ == "__main__":
    main()
