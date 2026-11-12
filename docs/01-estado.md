# Estado do projeto

**Atualize este arquivo ao fim de cada sessão de trabalho.** Ele é a memória do projeto: qualquer pessoa ou IA que chegar começa por aqui.

Última atualização: 11/11/2026

## Onde estamos

| Etapa | Entrega | Status |
| --- | --- | --- |
| 0 | Coletor, viabilidade, fundação | **Código pronto; aguardando a coleta diária (H1) e o teste de 7 dias (H2)** |
| 1 | Catálogo | **Código pronto no ramo `etapa-1`; faltam os critérios que dependem de H1 (conferência dos 2%) e de H2 (7 dias de coleta no servidor)** |
| 2 | Local e busca | **Em andamento** (exceção: começou antes de as Etapas 0 e 1 fecharem) |
| 3 | Ficha | Não iniciada |
| 4 | Contas de pessoa e de imobiliária, salvos, alertas, compartilhamento | Não iniciada |
| 5 | Relógio da Caixa | Não iniciada |
| 6 | Endurecimento e beta aberto | Não iniciada |

## O que existe

Todo o trabalho fica no ramo `dev` (GitHub `vitortizi/imob`), que reúne as Etapas 0 e 1. Os ramos `etapa-0` e `etapa-1` ficaram para trás. Comandos no `Makefile` (resumo em `AGENTS.md`, seção 7).

- **Coletor mínimo** (`cmd/coletor`): baixa a lista das 27 UFs para `dados/bruto/`. Para ao primeiro sinal de bloqueio, inclusive HTML no lugar da lista, HTTP 403 e 429. **Ainda não executado contra o site da Caixa.** `internal/caixa` é domínio puro (validação, bloqueio, `Classify`); a requisição fica em `internal/caixa/http`.
- **Binário `app`** (`cmd/app`): subcomandos `api`, `worker`, `probe`, `import` e `openapi`.
- **Banco:** migrações do golang-migrate em `db/migration`: extensões, `immutable_unaccent`, `collection_runs`, `source_files`, `probe_requests`, as tabelas do River, os 5.571 municípios do IBGE (`cities`) e o catálogo (`listings`, `listing_history`, `listing_events`). Consultas do sqlc em `db/query`, código gerado em `db/sqlc`.
- **Módulos:** `health` (saúde do sistema; exemplo de referência das camadas), `probe` (teste de viabilidade), `botinfo` (identidade do robô e página `/robo`) e `catalog` (Etapa 1, abaixo).
- **Catálogo** (`internal/catalog`):
  - leitor da lista (`ParseList`), conferido contra as 27 listas reais de 10/11/2026;
  - comparação entre dias com as regras de `04-dados-caixa.md`, seção 4, e as do plano da Etapa 1 (carga inicial, truncado, ausente, removido, reaparecido, mudança de UF);
  - `app import`: aplica os arquivos de `dados/bruto/` em ordem; dá o mesmo estado que a coleta ao vivo (testado);
  - coleta diária no worker (`collect_daily`, 04:30 de Brasília), com disjuntor e limite de 2 tentativas por UF por dia. **Desligada por padrão** (`COLLECT_ENABLED`); só liga com `deploy/compose.server.yaml`;
  - avisos à equipe por e-mail (bloqueio; UF com falha dois dias seguidos), pelo Mailpit no desenvolvimento;
  - admin em `/admin` (senha em `ADMIN_PASSWORD`): situação por UF, reprocessar, contagens por modalidade, modalidades desconhecidas.
- **API:** `GET /api/v1/health`, `/healthz`, `/readyz`, `/robo`. Contrato OpenAPI 3.1 em `web/openapi.json`.
- **Worker:** River com a tarefa de exemplo `heartbeat` e, quando ligada, a coleta diária.
- **SPA** (`web/`): uma página que mostra a resposta de `/api/v1/health`; embutida no binário por `make build`.
- **Docker Compose:** `docker compose up` sobe `db`, `migrate`, `api`, `worker` e `mailpit`; o `probe` fica num perfil à parte. Conferido num clone limpo, sem `.env`, com `make smoke`.
- **Testes:** `make ci` roda gofmt, go vet, a conferência do código gerado, os testes Go (com Postgres real em contêiner e o teste de arquitetura), tsc, vitest e o build do front.
- Integração contínua em `.github/workflows/ci.yml`: só manual (aba Actions → ci → Run workflow), para não gastar minutos do GitHub Actions. No dia a dia, `make ci` local.

## Próximo passo

1. **(humana, urgente) H1:** compilar o coletor, rodar uma vez e agendar a execução diária. Cada dia sem coleta é histórico perdido para o Relógio da Caixa.

   ```
   make coletor
   BOT_CONTACT=SEU_EMAIL bin/coletor
   ```

   Conferir as 27 pastas em `dados/bruto/` e anotar aqui a data da primeira coleta. No `cron`, agende o binário, não `go run`, para mudanças no código não interromperem a coleta:

   ```
   30 4 * * * cd /caminho/do/imob && BOT_CONTACT=SEU_EMAIL bin/coletor >> dados/coletor.log 2>&1
   ```

2. **(humana) H2:** no servidor candidato, com o repositório e um `.env` com `BOT_CONTACT` e `PROBE_SOURCE_IP` (o IP público do servidor):

   ```
   docker compose --profile probe run --rm probe                # uma passada pelas 27 UFs
   docker compose --profile probe run --rm probe probe report   # relatório em Markdown
   ```

   Agendar a primeira linha uma vez por dia, de madrugada, por 7 dias, e colar o relatório aqui com a decisão sobre o servidor. O probe sai com código 2 diante de bloqueio e se recusa a rodar por 24 horas. Não force.

3. **Etapa 1: código pronto** (ramo `etapa-1`). O que falta depende de pessoas:
   - Com os arquivos de H1, rodar `make import` e conferir que os imóveis `active` batem com a soma das listas do dia, com até 2% de diferença. Anotar aqui.
   - Depois de H2, a troca para o servidor, **nesta ordem**: desligar o cron do coletor (dois IPs no mesmo dia ferem a política de coleta); copiar `dados/bruto/` para o servidor sem apagar nada no destino (nunca `rsync --delete`); rodar `app import` no servidor; só então subir com `docker compose -f compose.yaml -f deploy/compose.server.yaml up -d --build`, que liga a coleta. Se o import vier depois, os arquivos do H1 ficam "mais antigos que o último aplicado" e são ignorados.
   - Com 7 dias seguidos de coleta das 27 UFs sem intervenção, a Etapa 1 fecha.
4. A Etapa 0 só fecha com os critérios de aceite dela (arquivos das 27 UFs em 5 dias, relatório do teste e decisão do servidor). A Etapa 2 espera as duas.

## Registro

| Data | O que aconteceu |
| --- | --- |
| 10/11/2026 | Documentação do MVP e coletor mínimo criados. Primeira coleta real: pendente |
| 11/11/2026 | Etapa 0, tarefas 2 a 9: Makefile, CI, configuração, migrações, API com huma, River, probe, página `/robo`, SPA e Docker Compose. `make ci` e `make smoke` passam; `docker compose up` conferido num clone limpo. O coletor passou a tratar HTML genérico, 403 e 429 como bloqueio |
| 11/11/2026 | PRD, arquitetura e etapas atualizados: imobiliárias entram no MVP (Etapa 4). Não afeta as Etapas 0 a 3 |
| 11/11/2026 | Etapa 1 (código): leitor da lista, comparação entre dias, municípios do IBGE, importador, coleta no worker, avisos por e-mail e admin. A lista real de 10/11/2026 das 27 UFs (22.317 imóveis, lida de um espelho público só como referência) passou inteira pelo leitor; 1.219 de 1.230 cidades casam com o IBGE. Carga inicial de 9 mil imóveis em menos de meio segundo. `make ci` e `make smoke` passam |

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
| 11/11/2026 | **Etapa 2 começa** antes de as Etapas 0 e 1 passarem nos critérios de aceite | Pedido do Vitor ("pode seguir com código"). Os critérios pendentes dependem de H1 e H2, que levam dias |
| 11/11/2026 | **Exceção à ordem das etapas:** a Etapa 1 começa antes de a Etapa 0 passar nos critérios de aceite. A coleta pelo worker só vai para o servidor depois da decisão do teste de 7 dias | A coleta (H1) e o teste (H2) levam dias e o código da Etapa 1 não depende do resultado deles. Decisão da equipe |

## A verificar

Não trate estes pontos como fato. Quando verificar, mova para o Registro com o resultado.

| Ponto | Quando | Como |
| --- | --- | --- |
| O coletor baixa as 27 UFs a partir da rede da equipe? | Agora | Primeira execução |
| O IP do servidor baixa a lista todos os dias? | Etapa 0 | Teste de 7 dias |
| HTTP 403 ou 429 da Caixa é sempre bloqueio, ou aparece por instabilidade? | Primeiras coletas | Se aparecer, anotar o contexto e decidir com a equipe antes de mudar a regra |
| Ativos no catálogo = soma das listas do dia, até 2% (critério da Etapa 1) | Com os arquivos de H1 | `make import` e comparar |
| A Caixa repete um ID em duas UFs ou publica dois arquivos com a mesma data? | Etapa 1, nos primeiros dias | O leitor conta IDs repetidos; o importador registra arquivos da mesma data ignorados |
| O que `contagem_cnefe` representa em prédios | Etapa 2 | Comparar com prédios conhecidos. Na amostra, um endereço só no bairro veio com 6.005: com precisão de bairro, a contagem é do bairro, não do número |
| Taxa de acerto da localização sem CEP (meta: 70% no número ou na rua) | Com os arquivos de H1 | `make import`, geocodificador ligado e contar por precisão e por UF. Na amostra de 5 imóveis de Araruama: 1 no número aproximado, 1 na rua, 2 no bairro, 1 só na cidade; tirar o bairro piora |
| Memória e tempo do lote de localização | Com os arquivos de H1 | Medir num lote de milhares. Medido até agora: primeira execução baixa 1,1 GB do cadastro (fica no cache); lote de 5 endereços em 14 s; 150 MB de memória parado |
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
| Node (imagem e CI) | 26 | 11/11/2026 |
| Vite / React | 8.3.8 / 19.3.1 | 11/11/2026 |
| TanStack Router / Query | 1.170.46 / 5.107.1 | 11/11/2026 |
| Tailwind | 4.3.5 | 11/11/2026 |
| openapi-typescript / openapi-fetch | 7.13.0 / 0.17.0 | 11/11/2026 |
| TypeScript | 5.9.3 | 11/11/2026 |
| vitest | 5.1.0 | 11/11/2026 |
| Mailpit | 1.33.1 | 11/11/2026 |
| MapLibre GL JS | | |
| geocodebr | | |

## Tarefas humanas

| # | Tarefa | Quando | Feito |
| --- | --- | --- | --- |
| H1 | Rodar o coletor e agendar a execução diária (`make coletor`; ver "Próximo passo") | Agora | [ ] |
| H2 | Escolher o servidor candidato e rodar o teste de 7 dias (`docker compose --profile probe`; ver "Próximo passo") | Etapa 0 | [ ] |
| H9 | Criar o repositório remoto e dar o primeiro push; liga a integração contínua | Agora | [x] `vitortizi/imob` |
| H3 | Criar a chave do Google Maps | Antes da Etapa 3 | [ ] |
| H4 | Levantar ITBI e custas das cidades com mais imóveis | Etapa 3 | [ ] |
| H5 | Demonstrar a ficha a 5 prospects | Fim da Etapa 3 | [ ] |
| H6 | Registrar o domínio; configurar o envio de e-mail | Antes da Etapa 4 | [ ] |
| H7 | Consulta com advogado: textos da ficha, termos, uso dos dados da Caixa | Até a Etapa 6 | [ ] |
| H8 | Escolher nome e domínio sem "Caixa" | Antes do beta aberto | [ ] |
