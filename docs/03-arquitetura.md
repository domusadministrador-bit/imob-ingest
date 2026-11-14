# Arquitetura do serviço de dados

10/11/2026, revista em 14/11/2026 · acompanha o [PRD](02-prd.md)

## 1. Visão geral

O Imob tem duas partes, em projetos separados:

- **Serviço de dados (este repositório):** coleta e processa fontes públicas (hoje, a lista de imóveis da Caixa; outras fontes virão) e serve os dados por uma API de leitura. Go, PostgreSQL com PostGIS.
- **App (outro projeto):** telas, contas, clientes, imóveis salvos e avisos. TypeScript, com Better Auth. Consome a API deste serviço e tem banco próprio.

```
  App (outro projeto, TypeScript) ── HTTP ──▶ app api (Go)
     banco imob_app                            /api/v1/*   JSON (OpenAPI 3.1)
                                               /robo, /admin, /healthz, /readyz
                                                    │
                                                    ▼
                                  PostgreSQL + PostGIS + pg_trgm + unaccent
                                     banco de ingestão; fila de tarefas (River)
                                         │                         │
                                         ▼                         ▼
                                app worker (Go)            geocoder (Python, lote)
                                 coleta, comparação,        lê e grava a tabela
                                 localização, avisos         geocode_jobs
                                 à equipe
                                         │
                                         ▼
                                Caixa (lista por UF)
```

Princípios:

- **Dois bancos no mesmo servidor Postgres.** O banco de ingestão é deste serviço; o banco do app (`imob_app`) é do outro projeto. Cada um com seu usuário; nenhum enxerga o outro. O app guarda só o `id` do imóvel e lê os dados atuais pela API. Passar para servidores separados é só trocar a conexão.
- **O banco de ingestão é reconstruível.** Com os arquivos de `dados/bruto/`, o `app import` refaz o catálogo. Dados de usuário nunca entram aqui.
- **Um binário Go, vários modos:** `app api`, `app worker`, `app import`, `app probe`. Mesmo código, mesmo banco.
- **O Postgres é a única peça com estado.** Fila e cache ficam nele. Sem Redis.
- **Serviços internos conversam por tabela.** O geocodificador em Python só lê e grava `geocode_jobs`.
- **A API funciona com a Caixa fora do ar.** Tudo que é lento ou externo roda no worker.
- **Sem IA e sem serviço pago por uso** no MVP.

## 2. Stack

| Item | Escolha | Motivo |
| --- | --- | --- |
| Linguagem | Go (estável atual) | Preferência dos fundadores; binário único |
| HTTP | `net/http` com os padrões de rota do Go 1.22+ | Sem dependência |
| Contrato de API | huma v2 → OpenAPI 3.1 em `api/openapi.json` | O app gera o cliente TypeScript a partir dele |
| Banco | PostgreSQL + PostGIS + `pg_trgm` + `unaccent` | Busca, mapa, cruzamento espacial e fila no mesmo lugar |
| Acesso a dados | pgx v5 + sqlc; migrações com golang-migrate | SQL explícito; migração é arquivo SQL de ida e de volta, sem código próprio |
| Fila | River, versão aberta | Tarefas periódicas, retentativas e tarefas únicas |
| Localização | `geocodebr` (Ipea, sobre o cadastro de endereços do Censo 2022), em contêiner Python de lote | Gratuito, resultado pode ser guardado, devolve precisão, setor censitário e contagem de endereços |
| E-mail | SMTP (`internal/platform/mail`), só para avisos à equipe; Mailpit no desenvolvimento | |
| Proxy | Caddy | HTTPS automático |
| Observabilidade | `slog` em JSON, `/healthz`, `/readyz` | |
| Infra | Docker Compose numa VPS | |

**Versões:** confirme a versão estável de cada dependência ao instalar e registre em `docs/01-estado.md`. Não fixe versões de memória.

**Não usar:** geocodificação do Google (os termos limitam o cache de coordenadas e proíbem exibir em mapa de terceiros); runners do GitHub como coletor; proxies.

### Plano B da localização

O `geocodebr` em Python é uma versão inicial (0.2.0, de 01/10/2026). Se ele falhar ou travar:

1. usar a versão em R do mesmo pacote, no mesmo desenho de contêiner em lote;
2. consultar direto os arquivos do cadastro de endereços com DuckDB;
3. em último caso, centro do município, com precisão `city`.

O resto do sistema não muda, porque só conhece a tabela `geocode_jobs`.

## 3. Estrutura do repositório

```
/cmd/coletor/main.go          coletor mínimo da Etapa 0: baixa e guarda os arquivos brutos
/cmd/app/main.go              subcomandos: api | worker | probe | import | openapi
/internal/caixa/              formato da lista, validação e detecção de bloqueio (domínio); http/ faz a requisição
/internal/platform/           config, clock, db (+ dbtest), log, httpx, mail
/internal/health/             saúde do sistema: /api/v1/health, /healthz, /readyz e a tarefa heartbeat
/internal/probe/              teste de viabilidade de 7 dias (app probe)
/internal/botinfo/            identidade do robô, User-Agent e página /robo
/internal/catalog/            leitor da lista, comparação entre dias, coleta, importador, admin;
                              postgres/, files/ (dados/bruto), jobs/ (River), http/ (página /admin)
/internal/geo/                normalização de endereço, tarefas de localização, precisão, /admin/geo
/internal/search/             API de leitura: filtros, mapa, lugares
/internal/layers/             (planejado, Etapa 3) camadas oficiais de risco: carga e cruzamento
/internal/building/           (planejado, Etapa 3) Radar do Prédio
/internal/clock/              (planejado, Etapa 5) Relógio da Caixa: sobrevivência, preço de saída, ondas
/internal/sheet/              (planejado, Etapa 3) ficha: regras, custo total, resumo
/api/openapi.json             contrato da API, gerado por `make openapi`
/db/migration/                golang-migrate: NNNNNN_nome.up.sql e .down.sql
/db/query/                    consultas SQL do sqlc
/db/sqlc/                     código gerado pelo sqlc (um pacote só, com a interface Querier)
/rules/                       (planejado, Etapa 3) regras e textos em YAML, versionados
/workers-py/geocode/          contêiner Python
/deploy/                      compose.yaml, compose.server.yaml, Dockerfile, smoke.sh (Caddyfile e backup na Etapa 6)
/dados/bruto/                 arquivos baixados pelo coletor (fora do controle de versão)
/docs/
```

Regra de dependência: `platform` não importa módulo de domínio. O adaptador `postgres/` de cada módulo usa `db/sqlc` e converte as linhas para os tipos do domínio. Módulos de domínio não importam uns aos outros; quando um precisa do outro, depende de uma interface pequena declarada em quem consome.

## 4. Nomes

Código, tabelas e rotas em inglês. Interface e documentação em português.

| Português | No código |
| --- | --- |
| Imóvel | `listing` |
| Coleta | `collection_run` |
| Evento | `listing_event` |
| Modalidade | `sale_mode`: `direct_online`, `online`, `sfi_auction`, `open_bid`, `other` |
| Camada oficial | `layer` |
| Prédio (endereço agrupado) | `building` |
| Grupo de imóveis parecidos | `cohort` |
| Onda de corte | `price_wave` |
| Ponto de atenção | `finding` |
| Ficha | `sheet` |

## 5. Modelo de dados

Só as colunas que definem o desenho.

### 5.1 Catálogo

**`collection_runs`** — `id`, `uf`, `started_at`, `finished_at`, `status` (`ok`, `unchanged`, `failed`, `blocked`), `http_status`, `bytes`, `file_sha256`, `list_generated_on`, `rows`, `error`, `is_initial_load`.

**`source_files`** — `sha256`, `uf`, `list_generated_on`, `path` (relativo à pasta de dados), `bytes`, `rows`, `collected_at`, `applied_at`. O arquivo bruto de cada coleta aceita. **Nunca apagar:** é a matéria-prima do Relógio.

**`listings`**

| Coluna | Tipo | Observação |
| --- | --- | --- |
| `id` | uuid | ID público |
| `caixa_id` | text, único | Número do imóvel, tirado do link |
| `uf`, `city`, `district`, `address` | text | Como vêm na lista |
| `city_ibge` | int | Código do município |
| `price_cents`, `appraisal_cents` | bigint | Valor mínimo de venda e avaliação |
| `discount_bp` | int | Centésimos de ponto percentual: 60,39% = 6039 |
| `accepts_financing` | bool | |
| `description` | text | |
| `property_type` | text | `house`, `apartment`, `land`, `commercial`, `other` |
| `area_total_dm2`, `area_private_dm2`, `area_land_dm2` | bigint | Em dm² (52,01 m² = 5201). Nulo quando zero ou ausente |
| `bedrooms`, `parking_spots` | int | |
| `sale_mode` | text | |
| `sale_mode_text` | text | O texto da modalidade como veio |
| `extra` | jsonb | Colunas da lista que o leitor não conhece |
| `source_url` | text | |
| `first_seen_on`, `last_seen_on` | date | Datas de geração da lista |
| `from_initial_load` | bool | Já estava na lista na primeira coleta da UF |
| `status` | text | `active`, `missing`, `removed` |
| `removed_on` | date | |
| `lat`, `lon` | double precision | SIRGAS 2000, como o geocodebr devolve |
| `geom` | geometry(Point, 4326), gerada de `lat` e `lon` | Índice espacial (GiST) para os tiles e os cruzamentos; diferença de menos de 1 m entre SIRGAS 2000 e WGS 84 |
| `geo_precision` | text | `number`, `number_approx`, `street`, `district`, `city`, `none` |
| `geo_radius_m` | int | |
| `geo_matched_address` | text | Endereço encontrado no cadastro |
| `geo_found` | bool | Falso quando o cadastro não confirma nem a rua |
| `census_sector` | text | Código do setor censitário |
| `address_count` | int | Endereços no mesmo número, segundo o cadastro |
| `building_key` | text | Município, logradouro normalizado e número (`3304557\|RUA X\|106`); nulo quando não há número |
| `missing_since` | date | Data da primeira ausência; vira `removed_on` na segunda |
| `hidden` | bool | |

A busca de cidade e bairro (`GET /places`) usa índices GIN de trigramas sobre `lower(immutable_unaccent(city))` e `district`.

**`cities`** — `ibge_code`, `uf`, `name`. Os 5.571 municípios do IBGE, carregados por migração.

**`listing_history`** — `listing_id`, `list_generated_on`, `price_cents`, `discount_bp`, `sale_mode`. Uma linha por mudança e na primeira aparição.

**`listing_events`** — `listing_id`, `kind` (`new`, `price_down`, `price_up`, `mode_changed`, `missing`, `removed`, `returned`), `detail` (jsonb), `list_generated_on`, `from_initial_load`.

**`geocode_jobs`** — `listing_id`, `input` (jsonb), `input_hash`, `status` (`pending`, `running`, `done`, `failed`), `result` (jsonb), `error`, `attempts`, `queued_at`, `applied_at`. O worker Go cria e aplica; o contêiner Python só pega `pending` e grava o resultado. Mudança que não altera o endereço (mesmo `input_hash`) não volta para a fila.

### 5.2 Raio-X e Radar

**`layers`** — `id`, `code` (`sgb_risk`, `rs_flood_2024`), `name`, `source_name`, `source_url`, `license`, `loaded_on`.

**`layer_areas`** — `layer_id`, `geom` (multipolígono), `kind` (por exemplo `landslide`, `flood`), `degree` (`high`, `very_high`), `mapped_year`, `city_ibge`, `ref_url`, `attrs` (jsonb).

**`layer_coverage`** — `layer_id`, `city_ibge`. Quais municípios têm mapeamento. Sem linha aqui, a ficha diz "sem mapeamento".

**`listing_layers`** — `listing_id`, `layer_area_id`, `relation` (`inside`, `near`), `distance_m`.

**`buildings`** — `building_key`, `city_ibge`, `street`, `number`, `address_count`, `active_listings`, `ever_listings`, `returned_listings`, `computed_on`.

### 5.3 Relógio

**`cohort_stats`** — `cohort_key`, `uf`, `city_ibge` (nulo quando o grupo é a UF), `property_type`, `sale_mode`, `window_start`, `window_end`, `n_listings`, `n_exits`, `median_days_to_exit`, `days_ci_low`, `days_ci_high`, `exit_discount_p25`, `exit_discount_p50`, `exit_discount_p75`, `wait_risk` (jsonb por faixa de desconto), `enough_data` (bool), `computed_on`.

**`price_waves`** — `uf`, `list_generated_on`, `drops`, `median_drop_pct`.

### 5.4 Ficha

**`area_stats`** — `uf`, `city_ibge`, `district`, `property_type`, `n`, `median_price_m2`, `p25`, `p75`, `computed_on`.

**`sheets`** — `listing_id`, `version`, `rules_version`, `summary`, `computed_at`, `is_current`.

**`findings`** — `sheet_id`, `axis`, `rule_id`, `level`, `params` (jsonb), `source` (jsonb: nome, data, link), `todo_id`, `order`.

### 5.5 Coleta e viabilidade

**`probe_requests`** — registro do teste de viabilidade: `requested_at`, `uf`, `url`, `source_ip`, `http_status`, `bytes`, `content_type`, `blocked`, `valid`, `latency_ms`, `error`.

### 5.6 Fora deste banco

Usuários, organizações, clientes, imóveis salvos, notas, buscas salvas, avisos e links compartilhados são do app, no banco `imob_app`, em outro projeto. As personas (pessoa que compra para si; investidor que compra para clientes, com os imóveis de cada cliente separados) e o isolamento entre organizações são assunto do app.

## 6. API de dados

Prefixo `/api/v1`. O contrato real é o OpenAPI gerado (`api/openapi.json`). Só leitura: quem escreve no banco é o worker.

| Grupo | Rotas |
| --- | --- |
| Busca | `GET /listings` (ativos, com filtros, ordenação e cursor: "carregar mais") · `GET /places?q=` (cidades e bairros) |
| Mapa | `GET /tiles/listings/{z}/{x}/{y}` (tile vetorial, Mapbox Vector Tile, com os filtros da busca). Abaixo do zoom 12, camada `clusters` (imóveis somados numa grade de 16 × 16 células por tile, com `count`); a partir do 12, camada `listings` (um ponto por imóvel, com a precisão e `exact`) |
| Imóveis | `GET /listings/{id}` e `GET /listings/batch?ids=` (até 100), em qualquer situação na lista (ativo, ausente ou fora), com endereço, descrição, áreas e dados da localização · `GET /listings/{id}/history` (preço, desconto e modalidade a cada mudança, e os eventos) |
| Mudanças | `GET /events?cursor=` (feed de eventos: novo, preço caiu ou subiu, mudou de modalidade, faltou, saiu da lista, voltou), para o app avisar os usuários sem ler este banco. Cursor opaco; o evento entra no feed um minuto depois de gravado, para uma aplicação de arquivo ainda aberta não deixar buraco. A carga inicial de cada UF não gera eventos |
| Ficha (Etapa 3) | `GET /listings/{id}/sheet` |
| Relógio (Etapa 5) | `GET /listings/{id}/clock` · `GET /price-waves?uf=` |
| Sistema | `GET /health` (feito) |

Fora da API: `GET /healthz`, `GET /readyz`, `GET /robo` (identidade do robô, exigida pela regra 1) e o admin da ingestão em HTML: `GET /admin` (coleta), `POST /admin/collection/{uf}/retry` e `GET /admin/geo` (qualidade da localização), com a senha do navegador (`ADMIN_PASSWORD`; vazia, o admin não existe) e conferência de `Origin`.

Regras:

- Dinheiro em centavos inteiros. Erros no formato RFC 9457.
- **Texto da fonte sem mudança, tratado à parte.** `city` e `district` saem exatamente como vêm na lista da Caixa; `city_label` e `district_label` são os nomes para mostrar (nome oficial do IBGE quando a cidade casa; senão, maiúsculas e minúsculas ajustadas); `city_ibge` é o código do município, o campo comum para juntar fontes. Os filtros `city` e `district` usam o texto da fonte.
- Localização sempre com a precisão; `exact` só para `number`, `number_approx` e `street` (regra 8).
- O mapa sai em **tiles vetoriais gerados pelo PostGIS** (`ST_AsMVT`): o app baixa só os tiles da tela, e o detalhe acompanha o zoom. Cada fonte de dados futura (outras fontes de imóveis, áreas de risco) vira uma camada do mesmo jeito. Com a base real, cada tile tem até uns 4 KB e sai em 1 a 30 ms, com `Cache-Control: public, max-age=300`. Como as rotas exigem o token de serviço, o navegador não chama a API direto: o servidor do app repassa os tiles.
- `GET /listings` pagina por cursor opaco (chave da ordenação + `id`), nunca por deslocamento.
- **Token de serviço:** as rotas de dados exigem `Authorization: Bearer <API_TOKEN>`. Ficam abertos `/api/v1/health`, o OpenAPI e a documentação. Sem `API_TOKEN` (só no desenvolvimento), a API fica aberta; em produção ele é obrigatório, com pelo menos 32 caracteres. O app acessa pela rede interna.

## 7. Tarefas do worker

| Tarefa | Quando | O que faz |
| --- | --- | --- |
| `collect_daily` | Diária, às 04:30 de Brasília, só com `COLLECT_ENABLED` | Para cada UF, em sequência e com intervalo: baixa, valida, guarda o arquivo e aplica ao catálogo (compara com o estado atual; grava histórico e eventos) |
| `collect_uf` | Pelo "reprocessar" do admin | O mesmo, para uma UF, respeitando o limite de tentativas do dia |
| `geo_sync` | A cada 2 minutos e ao subir o worker | Cria tarefas em `geocode_jobs` para imóveis novos ou com endereço alterado (e grava `building_key`), aplica em `listings` os resultados prontos e devolve para a fila tarefas presas |
| `layers_cross` | Após `geo_sync` | Cruza os pontos com as camadas oficiais |
| `buildings_build` | Diária | Recalcula o Radar do Prédio |
| `area_stats` | Diária | Estatísticas de preço por m² |
| `clock_build` | Diária | Sobrevivência, preço de saída, risco de esperar, ondas |
| `sheet_build` | Após qualquer um dos anteriores ou mudança de regras | Recalcula a ficha |
| `backup` | Diária | `pg_dump` do banco de ingestão e arquivos brutos para armazenamento externo |
| `restore_check` | Semanal | Restaura o último backup num banco temporário |

Todas as tarefas que tocam a Caixa passam por um **disjuntor**: ao detectar bloqueio, ele abre por 24 horas, nenhuma coleta roda e o admin mostra o alerta. Ele considera os bloqueios da coleta (`collection_runs`), do probe (`probe_requests`) e do coletor mínimo (`bloqueado-ate.txt`), porque todos saem do mesmo IP. As duas tarefas ficam na fila `caixa`, com um trabalhador só, uma tentativa no River (as repetições são do caso de uso) e cancelamento diante de bloqueio.

## 8. Implantação

- **Local:** `docker compose up`. Serviços: `db`, `migrate` (aplica as migrações e termina), `api`, `worker`, `mailpit`. O `geocoder` fica no perfil `geo` (`docker compose --profile geo up`), porque a primeira execução baixa 1,1 GB do cadastro de endereços; no servidor, `COMPOSE_PROFILES=geo` no `.env`. O `probe` fica num perfil à parte (`docker compose --profile probe run --rm probe`).
- **Produção:** o mesmo Compose com `deploy/compose.server.yaml`, que liga a coleta e monta a pasta `dados/bruto` do host no worker, mais `caddy` (Etapa 6). Uma VPS, com o app na mesma máquina e o banco dele (`imob_app`) no mesmo servidor Postgres.
- **Servidor:** só é escolhido depois do teste de viabilidade, porque há relato de IP de datacenter bloqueado pela Caixa. Candidatos com IP brasileiro: Magalu Cloud, Hostinger Brasil, Locaweb. Preços não verificados.
- **Dimensão inicial:** 2 a 4 vCPU, 4 a 8 GB de RAM. O geocodificador precisa de 2 a 4 GB só durante o lote (estimativa).
- **Custo mensal estimado:** R$ 150 a 250.
- **Segredos:** variáveis de ambiente no servidor, fora do repositório. `.env.example` completo e comentado.
