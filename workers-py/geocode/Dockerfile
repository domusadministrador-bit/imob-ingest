# Geocodificador em lote: lê geocode_jobs, roda o geocodebr e grava o resultado.
# Não abre porta nem tem HTTP: só conversa com o banco.
FROM python:3.13-slim

WORKDIR /app
COPY requirements.txt requirements-test.txt ./
RUN pip install --no-cache-dir -r requirements.txt -r requirements-test.txt

COPY geocode.py test_geocode.py ./
RUN useradd --uid 10001 --create-home geocode && mkdir -p /cache && chown geocode /cache
USER geocode

# Os dados do CNEFE baixados pelo geocodebr ficam aqui (volume no compose).
ENV GEOCODE_CACHE_DIR=/cache
CMD ["python", "-u", "geocode.py"]
