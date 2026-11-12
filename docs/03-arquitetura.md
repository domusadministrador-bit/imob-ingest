# Arquitetura do MVP

10/11/2026 · acompanha o [PRD](02-prd.md)

## 1. Visão geral

```
  Navegador ── HTTPS ──▶ Caddy (TLS)
                           │
                           ▼
                  app api (Go)
                   /api/v1/*    JSON (OpenAPI 3.1)
                   /s/{token}   HTML público com prévia
                   /*           SPA Vite embutida
                           │
                           ▼
            PostgreSQL + PostGIS + pg_trgm + unaccent
              dados, fila de tarefas (River), sessões
                 │                         │
                 ▼                         ▼
        app worker (Go)            geocoder (Python, lote)
         coleta, comparação,        lê e grava a tabela
         regras, estatísticas,      geocode_jobs
         e-mails
                 │
                 ▼
     Caixa (lista por UF) · provedor de e-mail
```

Princípios:

- **Um binário Go, dois modos:** `app api` e `app worker`. Mesmo código, mesmo banco.
- **O Postgres é a única peça com estado.** Fila, sessões e cache ficam nele. Sem Redis.
- **Serviços conversam por tabela, não por HTTP.** O geocodificador em Python só lê e grava `geocode_jobs`.
- **O site funciona com a Caixa fora do ar.** Tudo que é lento ou externo roda no worker.
- **Sem IA e sem serviço pago por uso** no MVP.

## 2. Stack

| Item | Escolha | Motivo |
| --- | --- | --- |
| Backend | Go (estável atual) | Preferência dos fundadores; binário único |
| HTTP | `net/http` com os padrões de rota do Go 1.22+ | Sem dependência |
| Contrato de API | huma v2 → OpenAPI 3.1 → `openapi-typescript` + `openapi-fetch` | Os tipos do Go viram os tipos do front |
| Banco | PostgreSQL + PostGIS + `pg_trgm` + `unaccent` | Busca, mapa, cruzamento espacial e fila no mesmo lugar |
| Acesso a dados | pgx v5 + sqlc; migrações com golang-migrate | SQL explícito; migração é arquivo SQL de ida e de volta, sem código próprio |
| Fila | River, versão aberta | Tarefas periódicas, retentativas e tarefas únicas |
| Login | Código de 6 dígitos por e-mail + Google (`x/oauth2` + `coreos/go-oidc`); sessões `alexedwards/scs` no Postgres | Poucas peças; dados no próprio banco |
| Front | Vite + React + TypeScript; TanStack Router e TanStack Query | Preferência dos fundadores; filtros tipados na URL |
| Interface | Tailwind + shadcn/ui | |
| Mapa | MapLibre GL JS com os componentes do mapcn (copiados pelo shadcn para `web/src/components/ui/map.tsx`); fonte GeoJSON com agrupamento nativo; mapa base gratuito da OpenFreeMap, claro e escuro (a URL fica em `MapView.tsx`) | 24 mil pontos cabem num arquivo de 1 a 2 MB comprimido (estimativa) |
| Mapa base | OpenFreeMap; a URL do estilo é configuração | Gratuito. Não tem garantia de disponibilidade: se falhar, trocar por Protomaps |
| Localização | `geocodebr` (Ipea, sobre o cadastro de endereços do Censo 2022), em contêiner Python de lote | Gratuito, resultado pode ser guardado, devolve precisão, setor censitário e contagem de endereços |
| Vista da rua | Google Maps Embed (panorama) e Street View Metadata (data da imagem) | Gratuitos e sem limite, segundo a tabela de preços do Google de 10/2026. Exigem chave |
| E-mail | Interface `mail.Sender`; Resend no início | O plano gratuito limita a 100 e-mails por dia; ao passar disso, trocar por Amazon SES |
| Proxy | Caddy | HTTPS automático |
| Observabilidade | `slog` em JSON, `/healthz`, `/readyz`, Sentry | |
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
/cmd/coletor/main.go          coletor mínimo da Etapa 0: baixa e guarda os arquivos brutos (já existe)
/cmd/app/main.go              subcomandos: api | worker | probe | import | openapi
/internal/caixa/              formato da lista, validação e detecção de bloqueio (domínio); http/ faz a requisição
/internal/platform/           config, clock, db (+ dbtest), log, httpx, mail, random, session (scs), webui
/internal/health/             saúde do sistema: /api/v1/health, /healthz, /readyz e a tarefa heartbeat
/internal/probe/              teste de viabilidade de 7 dias (app probe)
/internal/botinfo/            identidade do robô, User-Agent e página /robo
/internal/catalog/            leitor da lista, comparação entre dias, coleta, importador, admin;
                              postgres/, files/ (dados/bruto), jobs/ (River), http/ (página /admin)
/internal/geo/                normalização de endereço, tarefas de localização, precisão
/internal/search/             filtros, busca tolerante
/internal/layers/             camadas oficiais de risco: carga e cruzamento
/internal/building/           Radar do Prédio
/internal/clock/              Relógio da Caixa: sobrevivência, preço de saída, ondas
/internal/sheet/              ficha: regras, custo total, resumo
/internal/accounts/           login por código no e-mail (Google depois), conta e organização pessoal; a sessão fica em platform/session
/internal/orgs/               organizações (pessoa e imobiliária), membros, papéis, convites
/internal/saved/              imóveis salvos, preço-alvo, notas
/internal/alerts/             buscas salvas, e-mail diário
/internal/share/              links públicos e HTML com prévia
/internal/admin/
/db/migration/                golang-migrate: NNNNNN_nome.up.sql e .down.sql
/db/query/                    consultas SQL do sqlc
/db/sqlc/                     código gerado pelo sqlc (um pacote só, com a interface Querier)
/rules/                       regras e textos em YAML, versionados
/web/                         SPA Vite
/workers-py/geocode/          contêiner Python
/deploy/                      compose.yaml, Caddyfile, backup
/dados/bruto/                 arquivos baixados pelo coletor (fora do controle de versão)
/docs/
```

Regra de dependência: `platform` não importa módulo de domínio. O adaptador `postgres/` de cada módulo usa `db/sqlc` e converte as linhas para os tipos do domínio. Módulos de domínio não importam uns aos outros; quando um precisa do outro, depende de uma interface pequena declarada em quem consome.

### Como front e back conversam

- **Local:** `docker compose up` sobe banco, api, worker e Mailpit; o geocoder entra com `--profile geo`. O `vite dev` roda na porta 5173 com proxy de `/api` para a api. Mesma origem, sem CORS.
- **Produção:** o binário serve `/api/v1/*`, a página pública `/s/{token}` em `html/template` (o WhatsApp lê a prévia sem executar JavaScript) e a SPA embutida com `embed`.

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
| Organização (pessoa ou imobiliária) | `org`, com `kind`: `personal` ou `agency` |
| Membro e papel | `membership`, com `role`: `owner`, `admin`, `member` |
| Convite | `invite` |
| Imóvel salvo | `saved_listing` |
| Busca salva | `saved_search` |
| Link compartilhável | `share_link` |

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
| `lat`, `lon` | double precision | SIRGAS 2000, como o geocodebr devolve. A geometria PostGIS é montada na consulta quando precisar (cruzamento da Etapa 3) |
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

### 5.5 Conta e organizações

São dois tipos de cliente, pessoa e imobiliária, e um modelo só: **o tenant é a organização**. Todo cadastro cria uma organização `personal` de um membro. Uma imobiliária é uma organização `agency` com vários membros. Um usuário pode pertencer a várias organizações e a sessão guarda qual está ativa.

**`users`** — `id`, `email` (único), `name`, `google_sub`, `is_staff`.

**`orgs`** — `id`, `kind` (`personal`, `agency`), `name`, `creci` (opcional), `city`, `uf`, `created_by`.

**`memberships`** — `org_id`, `user_id`, `role` (`owner`, `admin`, `member`). Toda organização tem pelo menos um `owner`.

**`invites`** — `org_id`, `email`, `role`, `token_hash`, `invited_by`, `expires_at` (7 dias), `accepted_at`.

As tabelas abaixo, de `saved_listings` a `events`, pertencem à organização e têm `org_id`.

**`login_codes`** — `email`, `code_hash`, `expires_at`, `used_at`, `attempts`. Validade de 15 minutos, uso único.

**`sessions`** — tabela do `scs` (formato do `pgxstore`: `token`, `data`, `expiry`). Cookie `imob_sessao`: `HttpOnly`, `SameSite=Lax`, `Secure` fora do desenvolvimento, 30 dias.

**`saved_listings`** — `org_id`, `listing_id`, `status` (`watching`, `analyzing`, `bid_sent`, `bought`, `discarded`), `target_price_cents`, `cost_overrides` (jsonb), `added_by`, `assignee_id` (responsável, opcional).

**`saved_notes`** — `org_id`, `saved_listing_id`, `author_id`, `body`, `created_at`.

**`saved_searches`** — `org_id`, `user_id` (quem recebe o alerta), `name`, `filters` (jsonb), `alert_enabled`, `last_run_at`.

**`notifications`** — `org_id`, `user_id`, `kind`, `listing_id`, `payload`, `created_at`, `read_at`, `emailed_at`. Mudança em imóvel salvo avisa o responsável; sem responsável, todos os membros.

**`share_links`** — `org_id`, `created_by`, `token` (aleatório, 128 bits ou mais), `listing_id`, `revoked_at`, `views`.

**`intents`** — `user_id` (opcional), `kind` (`pro_plan`, `read_registry`), `listing_id`, `created_at`.

**`events`** — `org_id`, `user_id`, `name`, `props`, `created_at`. Sem IP. Retenção de 12 meses.

**`probe_requests`** — registro do teste de viabilidade: `requested_at`, `uf`, `url`, `source_ip`, `http_status`, `bytes`, `content_type`, `blocked`, `valid`, `latency_ms`, `error`.

### 5.6 Isolamento

- Toda consulta a tabela de organização recebe o `org_id` por um tipo de escopo obrigatório na assinatura da função (em `internal/saved`, `saved.Scope`). Não existe consulta "sem escopo" nesses pacotes. O escopo sai da sessão e, a cada pedido, confere que o usuário ainda é membro: quem é removido perde o acesso na hora.
- Row Level Security ativa nas tabelas de organização, com `FORCE ROW LEVEL SECURITY` e uma política por `current_setting('app.org_id')`. Cada operação de organização roda numa transação com `SET LOCAL ROLE imob_app` e `SET LOCAL app.org_id`. O papel `imob_app` (criado na migração, sem login) não é superusuário nem tem `BYPASSRLS`, então a política vale mesmo que uma consulta esqueça o filtro; sem `app.org_id`, a consulta falha. O resto do sistema (coleta, busca, River) segue com o usuário dono das tabelas.
- As rotas de organização levam a marca `x-org-scoped` no OpenAPI. Um teste (`cmd/app/isolation_test.go`) exige um caso para cada rota marcada: membro da organização A tentando ver ou alterar o que é da B recebe 404, e sem login, 401. Rota nova marcada sem caso quebra o teste. Quando houver papéis além de dono, entra o caso de membro comum contra ação de administrador.
- Papéis: `owner` faz tudo, inclusive excluir a organização; `admin` gerencia membros e convites; `member` usa imóveis salvos, notas e buscas.

## 6. API (rascunho)

Prefixo `/api/v1`. O contrato real é o OpenAPI gerado.

| Grupo | Rotas |
| --- | --- |
| Catálogo | `GET /listings` · `GET /listings/map` · `GET /listings/{id}` · `GET /listings/{id}/history` · `GET /listings/{id}/sheet` |
| Busca | `GET /places?q=` |
| Relógio | `GET /listings/{id}/clock` · `GET /price-waves?uf=` |
| Conta | `POST /auth/code/request` · `POST /auth/code/verify` · `POST /auth/logout` · `GET /me` (feitos) · `GET /auth/google/start` · `GET /auth/google/callback` |
| Organizações | `GET /orgs` · `POST /orgs` (cria imobiliária) · `POST /orgs/{id}/activate` · `GET /orgs/{id}/members` · `PATCH/DELETE /orgs/{id}/members/{userId}` · `GET/POST /orgs/{id}/invites` · `DELETE /orgs/{id}/invites/{inviteId}` · `POST /invites/accept` |
| Salvos | `GET /saved` · `PUT/DELETE /saved/{listing_id}` (feitos) · `PATCH /saved/{listing_id}` · `GET/POST /saved/{listing_id}/notes` |
| Alertas | `GET/POST /saved-searches` · `PATCH/DELETE /saved-searches/{id}` · `GET /notifications` · `POST /notifications/read` |
| Compartilhar | `POST /listings/{id}/share-links` · `DELETE /share-links/{id}` |
| Medição | `POST /intent` |
| Admin | `PATCH /admin/listings/{id}` (ocultar imóvel; ainda não feito). A coleta e a qualidade da localização são páginas HTML fora da API (abaixo) |

Fora da API: `GET /s/{token}`, `GET /healthz`, `GET /readyz`, `GET /robo`, e o admin em HTML: `GET /admin` (coleta), `POST /admin/collection/{uf}/retry` e `GET /admin/geo` (qualidade da localização: precisão por UF e fila do geocodificador), com a senha do navegador (`ADMIN_PASSWORD`; vazia, o admin não existe) e conferência de `Origin`. Na Etapa 4 o admin passa para trás do `is_staff`.

Regras:

- Leitura do catálogo e da ficha não exige login. Limite de requisições por IP.
- Escrita exige sessão. Verificação de `Origin`; cookie `SameSite=Lax`, `HttpOnly`, `Secure`.
- `POST /auth/code/request` responde igual para e-mail existente e inexistente.
- O ID de sessão é renovado no login.
- Dinheiro em centavos inteiros. Erros no formato RFC 9457.
- `GET /listings/map` é montado na hora (cerca de 70 ms com 25 mil imóveis) e servido com `Cache-Control: public, max-age=300` e `ETag`. Não há tarefa `map_snapshot`.
- `GET /listings` pagina por cursor opaco (chave da ordenação + `id`), nunca por deslocamento.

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
| `notify_changes` | Após a aplicação de um arquivo | Avisos para imóveis salvos, incluindo preço-alvo atingido |
| `saved_search_run` | Diária | Avisos de imóveis novos por busca salva |
| `daily_digest` | Diária, de manhã | Um e-mail por usuário |
| `backup` | Diária | `pg_dump` e arquivos brutos para armazenamento externo |
| `restore_check` | Semanal | Restaura o último backup num banco temporário |

Todas as tarefas que tocam a Caixa passam por um **disjuntor**: ao detectar bloqueio, ele abre por 24 horas, nenhuma coleta roda e o admin mostra o alerta. Ele considera os bloqueios da coleta (`collection_runs`), do probe (`probe_requests`) e do coletor mínimo (`bloqueado-ate.txt`), porque todos saem do mesmo IP. As duas tarefas ficam na fila `caixa`, com um trabalhador só, uma tentativa no River (as repetições são do caso de uso) e cancelamento diante de bloqueio.

## 8. Implantação

- **Local:** `docker compose up`. Serviços: `db`, `migrate` (aplica as migrações e termina), `api`, `worker`, `mailpit`. O `geocoder` fica no perfil `geo` (`docker compose --profile geo up`), porque a primeira execução baixa 1,1 GB do cadastro de endereços; no servidor, `COMPOSE_PROFILES=geo` no `.env`. O `probe` fica num perfil à parte (`docker compose --profile probe run --rm probe`).
- **Produção:** o mesmo Compose com `deploy/compose.server.yaml`, que liga a coleta e monta a pasta `dados/bruto` do host no worker, mais `caddy` (Etapa 6). Uma VPS.
- **Servidor:** só é escolhido depois do teste de viabilidade, porque há relato de IP de datacenter bloqueado pela Caixa. Candidatos com IP brasileiro: Magalu Cloud, Hostinger Brasil, Locaweb. Preços não verificados.
- **Dimensão inicial:** 2 a 4 vCPU, 4 a 8 GB de RAM. O geocodificador precisa de 2 a 4 GB só durante o lote (estimativa).
- **Custo mensal estimado:** R$ 150 a 250.
- **Segredos:** variáveis de ambiente no servidor, fora do repositório. `.env.example` completo e comentado.
- **E-mail:** SPF, DKIM e DMARC configurados antes do primeiro envio a usuário.
