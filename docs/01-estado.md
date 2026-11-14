# Estado do projeto

**Atualize este arquivo ao fim de cada sessão de trabalho.** Ele é a memória do projeto: qualquer pessoa ou IA que chegar começa por aqui.

Última atualização: 14/11/2026

**Este repositório é o serviço de dados do Imob** (coleta, processamento e API de leitura). O app (telas, contas, clientes, salvos, avisos) é outro projeto, em TypeScript com Better Auth, com banco próprio no mesmo servidor Postgres.

## Onde estamos

| Etapa | Entrega | Status |
| --- | --- | --- |
| 0 | Coletor, viabilidade, fundação | **Código pronto; primeira coleta real feita (14/11/2026, 27 UFs, sem bloqueio). Falta o teste de 7 dias no servidor (H2)** |
| 1 | Catálogo | **Código pronto; ativos = soma das listas (0% de diferença na carga de 14/11). Falta o critério de 7 dias de coleta no servidor (depois de H2)** |
| 2 | Local e busca | **Critérios do lado dos dados atendidos:** 72,1% dos imóveis com pino (meta 70%), lista em cerca de 20 ms com a base real. As telas passaram para o app |
| 3 | Ficha | Não iniciada |
| 4 | Contas, salvos, alertas, compartilhamento | **Do app** (outro projeto). Daqui, só a API que o app usa: detalhe, consulta por IDs e feed de eventos |
| 5 | Relógio da Caixa | Não iniciada |
| 6 | Endurecimento e beta aberto | Não iniciada |

## O que existe

Todo o trabalho fica no ramo `dev` (GitHub `vitortizi/imob`). Os ramos `etapa-0` e `etapa-1` ficaram para trás. Comandos no `Makefile` (resumo em `AGENTS.md`, seção 7).

- **Coletor mínimo** (`cmd/coletor`): baixa a lista das 27 UFs para `dados/bruto/`. Para ao primeiro sinal de bloqueio, inclusive HTML no lugar da lista, HTTP 403 e 429. **Ainda não executado contra o site da Caixa.** `internal/caixa` é domínio puro (validação, bloqueio, `Classify`); a requisição fica em `internal/caixa/http`.
- **Binário `app`** (`cmd/app`): subcomandos `api`, `worker`, `probe`, `import` e `openapi`.
- **Banco:** migrações do golang-migrate em `db/migration`: extensões, `immutable_unaccent`, `collection_runs`, `source_files`, `probe_requests`, as tabelas do River, os 5.571 municípios do IBGE (`cities`), o catálogo (`listings`, `listing_history`, `listing_events`) e a localização (colunas `lat`, `lon`, `geo_*`, `building_key` em `listings`; fila `geocode_jobs`). Consultas do sqlc em `db/query`, código gerado em `db/sqlc`.
- **Módulos:** `health` (saúde do sistema; exemplo de referência das camadas), `probe` (teste de viabilidade), `botinfo` (identidade do robô e página `/robo`), `catalog` (Etapa 1), `geo` e `search` (Etapa 2).
- **Catálogo** (`internal/catalog`):
  - leitor da lista (`ParseList`), conferido contra as 27 listas reais de 10/11/2026;
  - comparação entre dias com as regras de `04-dados-caixa.md`, seção 4, e as do plano da Etapa 1 (carga inicial, truncado, ausente, removido, reaparecido, mudança de UF);
  - `app import`: aplica os arquivos de `dados/bruto/` em ordem; dá o mesmo estado que a coleta ao vivo (testado);
  - coleta diária no worker (`collect_daily`, 04:30 de Brasília), com disjuntor e limite de 2 tentativas por UF por dia. **Desligada por padrão** (`COLLECT_ENABLED`); só liga com `deploy/compose.server.yaml`;
  - avisos à equipe por e-mail (bloqueio; UF com falha dois dias seguidos), pelo Mailpit no desenvolvimento;
  - admin em `/admin` (senha em `ADMIN_PASSWORD`): situação por UF, reprocessar, contagens por modalidade, modalidades desconhecidas.
- **Localização** (`internal/geo` e `workers-py/geocode`):
  - endereço da lista separado em logradouro (abreviações expandidas), número e complemento; "S/N" fica sem número;
  - `building_key` (município, logradouro e número) para todo imóvel com número;
  - tarefa `geo_sync` no worker, a cada 2 minutos: põe na fila os imóveis novos ou com endereço alterado e aplica os resultados (precisão, raio, endereço encontrado, setor censitário, contagem de endereços);
  - contêiner Python com o geocodebr 0.2.0, no perfil `geo` do Compose; só lê e grava `geocode_jobs`. Testes com `make geocoder-test`;
  - página `/admin/geo`: imóveis ativos por precisão e UF, parte com pino (meta de 70%) e a fila do geocodificador.
- **API de dados** (`internal/search`), só leitura, com token de serviço (`API_TOKEN`):
  - busca: `GET /api/v1/listings` (filtros, três ordenações, cursor para "carregar mais") e `GET /api/v1/places?q=` (cidades e bairros por trigramas, sem acento). p95 de cerca de 20 ms;
  - mapa: `GET /api/v1/tiles/listings/{z}/{x}/{y}`, tiles vetoriais gerados pelo PostGIS (grupos de longe, imóveis de perto), até uns 4 KB e 1 a 30 ms por tile com a base real;
  - para o app: `GET /api/v1/listings/{id}` e `GET /api/v1/listings/batch?ids=` (qualquer situação na lista, até 100 por vez), `GET /api/v1/listings/{id}/history` e o feed `GET /api/v1/events?cursor=`.
- **API:** as rotas acima, mais `GET /api/v1/health`, `/healthz`, `/readyz`, `/robo` e o admin (`/admin`, `/admin/geo`). Só leitura. Contrato OpenAPI 3.1 em `api/openapi.json`, gerado por `make openapi`; o app gera o cliente a partir dele.
- **Worker:** River com o sinal de vida `heartbeat` (confere a saúde a cada 5 minutos), a `geo_sync` e, quando ligada, a coleta diária.
- **Docker Compose:** `docker compose up` sobe `db`, `migrate`, `api`, `worker` e `mailpit`; o `probe` e o `geocoder` ficam em perfis à parte. Conferido num clone limpo, sem `.env`, com `make smoke`.
- **Testes:** `make ci` roda gofmt, go vet, a conferência do código gerado e os testes Go (com Postgres real em contêiner e o teste de arquitetura). Sem Node: não há front aqui.
- Integração contínua em `.github/workflows/ci.yml`: só manual (aba Actions → ci → Run workflow), para não gastar minutos do GitHub Actions. No dia a dia, `make ci` local.

## Próximo passo

1. **H1 feito em 14/11/2026** (ver Registro). Para repetir o teste local: rodar o coletor **uma vez**, no terminal. Não há agendamento local: a coleta diária fica só no servidor, feita pelo worker (`collect_daily`, 04:30), sem cron do sistema.

   ```
   make coletor
   BOT_CONTACT=SEU_EMAIL bin/coletor
   ```

   Conferir as 27 pastas em `dados/bruto/` e anotar aqui a data. Saída com código 2 é bloqueio: não rodar de novo antes de 24 horas.

2. **(humana) H2:** no servidor candidato, com o repositório e um `.env` com `BOT_CONTACT` e `PROBE_SOURCE_IP` (o IP público do servidor):

   ```
   docker compose --profile probe run --rm probe                # uma passada pelas 27 UFs
   docker compose --profile probe run --rm probe probe report   # relatório em Markdown
   ```

   Agendar a primeira linha uma vez por dia, de madrugada, por 7 dias, e colar o relatório aqui com a decisão sobre o servidor. O probe sai com código 2 diante de bloqueio e se recusa a rodar por 24 horas. Não force.

3. **Etapa 1: código pronto.** O que falta depende de pessoas:
   - Com os arquivos de H1, rodar `make import` e conferir que os imóveis `active` batem com a soma das listas do dia, com até 2% de diferença. Anotar aqui.
   - Depois de H2, subir no servidor, **nesta ordem**: copiar `dados/bruto/` para o servidor sem apagar nada no destino (nunca `rsync --delete`); rodar `app import` no servidor; só então subir com `docker compose -f compose.yaml -f deploy/compose.server.yaml up -d --build`, que liga a coleta diária no worker. Se o import vier depois, os arquivos já coletados ficam "mais antigos que o último aplicado" e são ignorados.
   - Com 7 dias seguidos de coleta das 27 UFs sem intervenção, a Etapa 1 fecha.
4. **Etapa 2: código pronto.** Com os arquivos de H1 importados:
   - `docker compose --profile geo up -d` e esperar a fila esvaziar em `/admin/geo`;
   - anotar aqui a parte com pino (número, número aproximado ou rua) no total e por UF. Abaixo de 70%, registrar o número real, ajustar a meta do PRD e seguir;
   - medir memória e tempo do lote (`docker stats` durante a passada) e investigar `contagem_cnefe` em prédios conhecidos (pontos em "A verificar").
5. A Etapa 0 só fecha com os critérios de aceite dela (arquivos das 27 UFs em 5 dias, relatório do teste e decisão do servidor). A Etapa 3 (ficha) espera um plano aprovado pelo Vitor.

## Registro

| Data | O que aconteceu |
| --- | --- |
| 10/11/2026 | Documentação do MVP e coletor mínimo criados. Primeira coleta real: pendente |
| 11/11/2026 | Etapa 0, tarefas 2 a 9: Makefile, CI, configuração, migrações, API com huma, River, probe, página `/robo`, SPA e Docker Compose. `make ci` e `make smoke` passam; `docker compose up` conferido num clone limpo. O coletor passou a tratar HTML genérico, 403 e 429 como bloqueio |
| 11/11/2026 | PRD, arquitetura e etapas atualizados: imobiliárias entram no MVP (Etapa 4). Não afeta as Etapas 0 a 3 |
| 11/11/2026 | Etapa 1 (código): leitor da lista, comparação entre dias, municípios do IBGE, importador, coleta no worker, avisos por e-mail e admin. A lista real de 10/11/2026 das 27 UFs (22.317 imóveis, lida de um espelho público só como referência) passou inteira pelo leitor; 1.219 de 1.230 cidades casam com o IBGE. Carga inicial de 9 mil imóveis em menos de meio segundo. `make ci` e `make smoke` passam |
| 11/11/2026 | Etapa 2 (código): endereço normalizado, chave do prédio, fila e aplicação da localização, geocodificador em lote com o geocodebr, `GET /listings`, `/listings/map` e `/places`, tela de busca com lista e mapa, `/admin/geo`. Geocodebr conferido de ponta a ponta com 5 imóveis de Araruama. `make ci` e `make smoke` passam |
| 11/11/2026 | Front refeito com shadcn/ui e mapcn; layout com lista, mapa e filtros à direita; começo da Etapa 4: login por código, organização pessoal, salvos com Row Level Security e teste de isolamento, telas de entrar e de salvos. `make ci` e `make smoke` passam |
| 14/11/2026 | Divisão do projeto: este repositório vira só o serviço de dados (ingestão e API de leitura). Removidos daqui o login, as contas, os salvos, a sessão, a migração 000006 (nunca foi para produção) e a SPA; o contrato da API passou para `api/openapi.json`. O banco local do Compose estava vazio quando foi religado |
| 14/11/2026 | API para o app: detalhe e lote por IDs (qualquer situação na lista), histórico, feed de mudanças com cursor e token de serviço. `make ci` e `make smoke` passam |
| 14/11/2026 | **Primeira coleta real (H1):** o coletor baixou as 27 UFs a partir da rede da equipe, sem falha nem bloqueio (lista de 13/11/2026, 23.769 imóveis, 8,5 MB). `app import` aplicou os 27 arquivos em menos de 2 s: 23.769 ativos, igual à soma das listas; nenhuma linha ignorada nem modalidade desconhecida; 4 cidades sem código do IBGE (distritos no lugar da cidade, como Alexandra-PR e São Luiz do Tapajós-PA) |
| 14/11/2026 | **Localização com dados reais:** 23.769 endereços em 12 lotes de 2.000, de 6 a 8 s cada (cerca de 80 s no total), com o cadastro já em cache; memória observada de até 340 MB. Precisão: número 30,8%, número aproximado 25,8%, rua 15,5%, bairro 19,3%, cidade 8,5%, sem local 0,1%. **Com pino: 72,1% (meta de 70% atingida)**, de 36,9% em AL a 92,1% em MS (RJ 82,1%, SP 79,4%, GO 52,4%). Raio mediano: rua 185 m, bairro 1,1 km, cidade 12 km. 17.818 imóveis com chave do prédio |
| 14/11/2026 | `contagem_cnefe` (`address_count`) com precisão de número: apartamentos têm mediana de 212 endereços no número (90% até 500); casas, 1. Ou seja, num prédio é o número de unidades cadastradas no endereço. Com precisão de bairro ou cidade, a contagem é da área, não serve para o prédio |
| 14/11/2026 | API com a base real: lista em cerca de 20 ms; mapa com 23.738 pontos (17.128 pinos) em 100 ms e 6,6 MB sem compressão; mapa de uma UF em 15 ms |
| 14/11/2026 | Mapa em tiles vetoriais do PostGIS (`/tiles/listings/{z}/{x}/{y}`), no lugar do GeoJSON de 6,6 MB; coluna `geom` com índice espacial (migração 000006). Com a base real: tiles de até 4 KB, 1 a 30 ms |
| 14/11/2026 | Busca de lugares: com semelhança parecida, cidade vem antes de bairro (ordem decidida no domínio, `rankPlaces`). "sao joze" passou a trazer São José (SC) em 1º; "santa maria" traz as cidades do RS e do RN antes dos bairros. O texto da Caixa não foi alterado: nomes que vêm entre parênteses no bairro ("SETOR MEIRELES (SANTA MARIA)") continuam como estão |
| 14/11/2026 | API: `city` e `district` voltam a sair como a Caixa publicou; nomes formatados em `city_label` e `district_label`; `city_ibge` na lista, no detalhe e nas sugestões de lugares |

## Decisões

| Data | Decisão | Motivo |
| --- | --- | --- |
| 10/10/2026 | Só Caixa, todas as UFs | Lista pública única; profundidade em vez de amplitude |
| 09/11/2026 | Go no backend, Vite no front | Preferência dos fundadores |
| 09/11/2026 | Primeira prospecção: quem compra sozinho e já usa um agregador | Decisão dos fundadores |
| 10/11/2026 | A plataforma só informa. Não vende, não intermedeia | Decisão dos fundadores |
| 10/11/2026 | MVP com quatro diferenciais: Raio-X do Endereço, Radar do Prédio, Relógio da Caixa, custo real e pontos de atenção | Não foram encontrados em concorrentes; saem de dados públicos; custo perto de zero |
| 10/11/2026 | MVP sem IA e sem leitura de matrícula ou edital | Leitura por IA já existe em vários concorrentes; a matrícula não pode ser coletada em volume. Um botão mede o interesse |
| 10/11/2026 | Localização com o cadastro de endereços do IBGE; Google só para a vista da rua | Gratuito e guardável; os termos do Google proíbem guardar coordenadas e exibi-las em outro mapa |
| 10/11/2026 | Fatos de risco só de fonte oficial, com ano e link; sem dado de criminalidade nem classificação de favela | Risco de estigma e de erro; sites dos EUA retiraram dados parecidos |
| 11/11/2026 | **Dois tipos de cliente no MVP: pessoa e imobiliária.** O tenant é a organização: todo cadastro cria uma organização pessoal; a imobiliária é uma organização de equipe, com convites e papéis. Substitui a decisão anterior de "conta individual, sem organizações" | Decisão dos fundadores |
| 11/11/2026 | Migrações com golang-migrate: arquivos `.up.sql` e `.down.sql`, alvos `migrateup`/`migratedown` no Makefile e a imagem oficial no Compose. Sai o goose e o subcomando `app migrate` | Mais simples, sem código de migração próprio; mesmo padrão de outros projetos da equipe |
| 11/11/2026 | sqlc num pacote só: `db/query` gera `db/sqlc`, com a interface `Querier`. O adaptador `postgres/` de cada módulo converte as linhas para o domínio | Menos configuração; a separação entre banco e domínio continua no adaptador |
| 11/11/2026 | Tabelas do River como migração do golang-migrate, geradas por `river migrate-get` | Um único sistema de migração |
| 11/11/2026 | HTML no lugar da lista com HTTP 200, HTTP 403 e HTTP 429 contam como bloqueio | Na dúvida, parar: perder um dia custa menos que insistir |
| 11/11/2026 | Probe: uma passada por dia, sem nova tentativa; dia no horário de Brasília; taxa = pares válidos ÷ (dias × 27), com UF não sondada contando como inválida; IP de origem informado em `PROBE_SOURCE_IP` | Mede o pior caso e impede que um bloqueio no meio da passada melhore o resultado |
| 11/11/2026 | TypeScript 5.9.3 no front, e não o 7 | O openapi-typescript só aceita TypeScript 5 |
| 11/11/2026 | Leitor da lista (`ParseList`) no domínio de `catalog`, não em `caixa` | `catalog` é o único que usa; em `caixa`, a composição teria de copiar uns 25 campos, porque um módulo não importa outro |
| 11/11/2026 | Uma tarefa diária de coleta, num laço igual ao do probe, que aplica cada arquivo logo depois de guardar; `collect_uf` só para o reprocessar | O River não espaça tarefas nem para as outras depois de um bloqueio; intervalo, parada e limite ficam num laço testável |
| 11/11/2026 | Municípios do IBGE por migração (`000003_cities`), sem `app seed` | Dado de referência fixo: sem subcomando nem passo manual |
| 11/11/2026 | Admin da coleta em HTML em `/admin`, fora da API, com a senha do navegador | Uma página como a `/robo`, sem tela na SPA; na Etapa 4 passa para trás do `is_staff` |
| 11/11/2026 | Desconto em centésimos de ponto percentual (`discount_bp`) e áreas em dm² (`area_*_dm2`), como inteiros | Comparação exata e tipo simples no Go e no sqlc |
| 11/11/2026 | Coleta no worker desligada por padrão; no Compose de desenvolvimento fica fixa em desligada, e só `deploy/compose.server.yaml` liga | O `docker compose up` de desenvolvimento nunca pode baixar a lista da Caixa |
| 11/11/2026 | Avisos por e-mail só para bloqueio e UF com falha dois dias seguidos; arquivo truncado e modalidade desconhecida ficam no admin | É o que a tarefa 9 pede; menos ruído |
| 11/11/2026 | Limitação conhecida: uma carga inicial truncada gera eventos `new` falsos no dia seguinte | A carga inicial não tem arquivo anterior para comparar; aceitável, e o admin mostra o tamanho de cada arquivo |
| 11/11/2026 | geocodebr 0.2.0 com polars fixado em 1.44.2 | O polars 2.0 saiu cinco dias depois do geocodebr 0.2.0; a combinação nova não foi testada pelo Ipea |
| 11/11/2026 | Geocodificador no perfil `geo` do Compose (no servidor, `COMPOSE_PROFILES=geo`) | A primeira execução baixa 1,1 GB; um `docker compose up` simples não deve fazer isso |
| 11/11/2026 | Um ramo só, `dev`, para todo o trabalho; cada commit sobe nele | Pedido do Vitor |
| 11/11/2026 | Localização em colunas `lat` e `lon`, sem coluna `geometry`; a geometria é montada na consulta quando precisar | Pontos só servem para filtro por retângulo e mapa até a Etapa 3; índice comum resolve e o tipo fica simples no Go e no sqlc |
| 11/11/2026 | Mapa montado na hora em `GET /listings/map`, com cache de 5 minutos e `ETag`, sem a tarefa `map_snapshot` | Cerca de 70 ms com 25 mil imóveis; uma tarefa a menos e o mapa nunca fica atrás da lista |
| 11/11/2026 | Uma tarefa `geo_sync` no lugar de `geocode_enqueue` e `geocode_apply` | As duas rodam no mesmo ritmo e sobre a mesma tabela; um laço só é mais simples de testar |
| 11/11/2026 | Pino só para precisão `number`, `number_approx` e `street` (CEP conta como rua); `district` e `city` viram círculo com o raio informado pelo geocodebr | Regra 8 do AGENTS.md: precisão declarada, nunca pino exato para local impreciso |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* Mapa base da OpenFreeMap (estilos `positron` e `dark`), com a URL no código (`MapView.tsx`) | Gratuito, sem chave nem conta; se falhar, troca-se a URL |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* Front com shadcn/ui (estilo `radix-nova`, Radix, ícones Lucide, fonte Geist) e o mapa do mapcn por cima do MapLibre. Cor da marca: azul (sky-700 no claro, sky-400 no escuro); tema segue o sistema | Pedido do Vitor: a primeira tela estava feia. O shadcn já estava na stack; o mapcn é MIT, copiado para o projeto, e usa o mesmo MapLibre |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* O mapcn usa os estilos da CARTO por padrão; aqui eles são trocados pela OpenFreeMap, e o worker do MapLibre vem do próprio build, não do unpkg | A CARTO passou a exigir chave de API (conta externa: decisão humana); sem dependência de CDN em produção |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* As camadas dos imóveis (grupos, pinos e círculos de incerteza) continuam nossas (`ListingLayers.tsx`), ligadas ao mapa do mapcn por `useMap()` | O agrupamento do mapcn desenha todo ponto igual; a regra 8 exige círculo do tamanho da incerteza para bairro e cidade |
| 11/11/2026 | Admin da localização em `/admin/geo`, HTML como o `/admin`, em vez de `GET /api/v1/admin/geo-quality` | Mesmo padrão da página da coleta; sem tela na SPA |
| 14/11/2026 | **Este repositório é só o serviço de dados**: coleta, processamento e API de leitura em Go. O app (telas, contas, clientes, salvos, avisos) é outro projeto, em TypeScript com Better Auth, e consome a API | Pedido do Vitor. O Go fica no que faz bem; o Better Auth já traz login por código, Google e organizações. Mais fontes de dados virão para cá |
| 14/11/2026 | **Dois bancos no mesmo servidor Postgres:** o de ingestão (deste serviço, com PostGIS e River) e o `imob_app` (do app, Postgres simples). Cada um com seu usuário; o app lê os dados só pela API e guarda apenas o `id` do imóvel | Dados públicos e reconstruíveis separados de dados pessoais; backups diferentes; a API vira o único contrato. Servidores separados só se a carga pedir (é só trocar a conexão) |
| 14/11/2026 | O banco de ingestão continua em PostgreSQL com PostGIS, sem trocar de motor | Volume pequeno (uns 22 mil imóveis ativos); medido p95 de 20 ms na lista e 70 ms no mapa. PostGIS, trigramas e a fila River dependem dele. Se o histórico pesar nas estatísticas, exporta-se para DuckDB |
| 14/11/2026 | Feed `GET /events` com cursor opaco e atraso de um minuto; sem expor o número interno do evento | A ordem interna não vira identificador público. O atraso evita que o app pule um evento de uma aplicação de arquivo ainda aberta |
| 14/11/2026 | Token de serviço único (`API_TOKEN`, Bearer) nas rotas de dados; obrigatório em produção | Um consumidor só (o app), pela rede interna. Chaves por cliente só se surgirem outros consumidores |
| 14/11/2026 | Sem coleta diária local: o agendamento fica só no servidor, pelo worker (`collect_daily`). Localmente, o coletor roda só à mão, para testes | Decisão do Vitor. Consequência aceita: o histórico de preços começa quando o servidor subir; dias antes disso não voltam |
| 14/11/2026 | **Mapa em tiles vetoriais (Mapbox Vector Tile) gerados pelo PostGIS e servidos pela API em Go.** Abaixo do zoom 12, grupos numa grade; a partir do 12, imóveis um a um. Sai o `GET /listings/map` (GeoJSON) | Decisão do Vitor, sobre a recomendação: carregar conforme a tela e o zoom, e servir do mesmo jeito as próximas fontes de dados (outras fontes de imóveis, áreas de risco). PostGIS é o banco geográfico padrão; não precisa de outro. Substitui a decisão de 11/11 de servir o mapa montado na hora em GeoJSON e a de guardar só lat/lon |
| 14/11/2026 | Lista com "carregar mais" (cursor), sem páginas numeradas nem total | Decisão do Vitor: listagem infinita |
| 14/11/2026 | **Os dados da Caixa ficam como a Caixa publicou.** Nada é corrigido nem reescrito no banco; só se conserta o que é erro nosso (leitura, ordenação, regras). A formatação de nomes para mostrar (maiúsculas, nome do IBGE com acento) fica só na saída da API | Decisão do Vitor |
| 14/11/2026 | Na API, o texto da fonte sai sem mudança e o que é nosso sai em campo à parte (`*_label`); o código do município no IBGE (`city_ibge`) é o campo comum entre fontes. Quando entrar a segunda fonte de dados, os filtros de cidade passam a usar `city_ibge` | Recomendação aceita pelo Vitor: rastreabilidade (conferir com o anúncio palavra por palavra), regras de formatação refeitas a partir do original e várias fontes juntas por um código oficial |
| 14/11/2026 | Personas revistas: pessoa que compra para si e investidor que compra para clientes, com os imóveis de cada cliente separados. Detalhar depois, no app | Decisão do Vitor |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* **Etapa 4 começa** pelo login e pelos salvos, antes de as etapas anteriores fecharem | Pedido do Vitor: salvar imóveis, e só com conta ("o sistema só funciona as coisas logado"). O Dashboard fica para uma conversa futura |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* Row Level Security com `SET LOCAL ROLE imob_app` dentro das transações de organização, e não um usuário de banco separado para a aplicação | O usuário do Compose é superusuário (ignora RLS). Trocar de papel só nas operações de organização isola os dados sem mudar coleta, busca e River; o papel não tem senha nem login |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* Salvar é `PUT /saved/{listing_id}` (idempotente), no lugar de `POST /saved` | Repetir não duplica; o front não precisa saber se já estava salvo |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* Código de login guardado como SHA-256 de e-mail + código | O código vale 15 minutos, uma vez, com 5 tentativas; o e-mail no hash impede valores repetidos entre pessoas |
| 11/11/2026 | *(substituída em 14/11: passou para o app)* Login com Google fica para depois | Precisa de chave no Google Cloud (conta externa: tarefa humana) |
| 11/11/2026 | **Etapa 2 começa** antes de as Etapas 0 e 1 passarem nos critérios de aceite | Pedido do Vitor ("pode seguir com código"). Os critérios pendentes dependem de H1 e H2, que levam dias |
| 11/11/2026 | **Exceção à ordem das etapas:** a Etapa 1 começa antes de a Etapa 0 passar nos critérios de aceite. A coleta pelo worker só vai para o servidor depois da decisão do teste de 7 dias | A coleta (H1) e o teste (H2) levam dias e o código da Etapa 1 não depende do resultado deles. Decisão da equipe |

## A verificar

Não trate estes pontos como fato. Quando verificar, mova para o Registro com o resultado.

| Ponto | Quando | Como |
| --- | --- | --- |
| O IP do servidor baixa a lista todos os dias? | Etapa 0 | Teste de 7 dias |
| HTTP 403 ou 429 da Caixa é sempre bloqueio, ou aparece por instabilidade? | Primeiras coletas | Se aparecer, anotar o contexto e decidir com a equipe antes de mudar a regra |
| A Caixa repete um ID em duas UFs ou publica dois arquivos com a mesma data? | Primeiros dias de coleta no servidor (na primeira coleta, nenhum ID repetido) | O leitor conta IDs repetidos; o importador registra arquivos da mesma data ignorados |
| Setorização de risco: download em lote, formato, municípios cobertos | Etapa 3 | Ler a documentação do Serviço Geológico |
| Licença dos arquivos da mancha de 2024 | Etapa 3 | Ler os registros no Zenodo |
| Termos do Google para o painel embutido e a consulta de data | Etapa 3 | Ler os termos; advogado |
| Qual a regra de dívidas em cada modalidade (as fontes da Caixa divergem) | Etapa 3 | Conferir anúncios e cartilha vigentes |
| ITBI e custas de registro por cidade | Etapa 3 | Levantamento manual |
| Preços de servidores com IP brasileiro | Etapa 0 | Cotar |

## Versões instaladas

Consultadas na fonte oficial ao instalar.

| Dependência | Versão | Data |
| --- | --- | --- |
| Go | 1.27.4 | 11/11/2026 |
| PostgreSQL / PostGIS | imagem `postgis/postgis:18-3.7` (PostgreSQL 18, PostGIS 3.7; só amd64) | 11/11/2026 |
| pgx | 5.13.0 | 11/11/2026 |
| golang-migrate | 4.20.1 (linha de comando e imagem `migrate/migrate`) | 11/11/2026 |
| sqlc | 1.31.1 | 11/11/2026 |
| mockery | 3.9.1 | 11/11/2026 |
| River | 0.51.2 | 11/11/2026 |
| huma | 2.40.0 | 11/11/2026 |
| testcontainers-go | 0.45.0 | 11/11/2026 |
| testify | 1.12.1 | 11/11/2026 |
| Mailpit | 1.33.1 | 11/11/2026 |
| geocodebr / polars / psycopg (imagem `python:3.13-slim`) | 0.2.0 / 1.44.2 / 3.3.8 | 11/11/2026 |

## Tarefas humanas

| # | Tarefa | Quando | Feito |
| --- | --- | --- | --- |
| H1 | Rodar o coletor uma vez para o teste de ponta a ponta (`make coletor`; ver "Próximo passo"). Sem agendamento local | Agora | [x] 14/11/2026, 27 UFs |
| H2 | Escolher o servidor candidato e rodar o teste de 7 dias (`docker compose --profile probe`; ver "Próximo passo") | Etapa 0 | [ ] |
| H9 | Criar o repositório remoto e dar o primeiro push; liga a integração contínua | Agora | [x] `vitortizi/imob` |
| H3 | Criar a chave do Google Maps **(app)** | Antes da tela da ficha | [ ] |
| H4 | Levantar ITBI e custas das cidades com mais imóveis | Etapa 3 | [ ] |
| H5 | Demonstrar a ficha a 5 prospects **(app)** | Fim da Etapa 3 | [ ] |
| H6 | Registrar o domínio; configurar o envio de e-mail **(app; aqui, só os avisos à equipe)** | Antes de abrir o login a usuários | [ ] |
| H10 | Criar o cliente OAuth do Google **(app)** | Quando o login com Google entrar | [ ] |
| H7 | Consulta com advogado: textos da ficha, termos, uso dos dados da Caixa | Até a Etapa 6 | [ ] |
| H8 | Escolher nome e domínio sem "Caixa" | Antes do beta aberto | [ ] |
