# Estado do projeto

**Atualize este arquivo ao fim de cada sessão de trabalho.** Ele é a memória do projeto: qualquer pessoa ou IA que chegar começa por aqui.

Última atualização: 11/11/2026

## Onde estamos

| Etapa | Entrega | Status |
| --- | --- | --- |
| 0 | Coletor, viabilidade, fundação | **Código pronto; aguardando a coleta diária (H1) e o teste de 7 dias (H2)** |
| 1 | Catálogo | Não iniciada |
| 2 | Local e busca | Não iniciada |
| 3 | Ficha | Não iniciada |
| 4 | Contas de pessoa e de imobiliária, salvos, alertas, compartilhamento | Não iniciada |
| 5 | Relógio da Caixa | Não iniciada |
| 6 | Endurecimento e beta aberto | Não iniciada |

## O que existe

Código da Etapa 0 pronto, no ramo `etapa-0`. Comandos no `Makefile` (resumo em `AGENTS.md`, seção 7).

- **Coletor** (`cmd/coletor`, `internal/caixa`): baixa a lista das 27 UFs para `dados/bruto/`. Para ao primeiro sinal de bloqueio, inclusive HTML no lugar da lista, HTTP 403 e 429. **Ainda não executado contra o site da Caixa.**
- **Binário `app`** (`cmd/app`): subcomandos `api`, `worker`, `probe` e `openapi`.
- **Banco:** migrações do golang-migrate em `db/migration` (extensões, `immutable_unaccent`, `collection_runs`, `source_files`, `probe_requests` e as tabelas do River). Consultas do sqlc em `db/query`, código gerado em `db/sqlc`.
- **Módulos:** `health` (saúde do sistema; exemplo de referência das camadas), `probe` (teste de viabilidade), `botinfo` (identidade do robô e página `/robo`).
- **API:** `GET /api/v1/health`, `/healthz`, `/readyz`, `/robo`. Contrato OpenAPI 3.1 em `web/openapi.json`.
- **Worker:** River com a tarefa de exemplo `heartbeat`.
- **SPA** (`web/`): uma página que mostra a resposta de `/api/v1/health`; embutida no binário por `make build`.
- **Docker Compose:** `docker compose up` sobe `db`, `migrate`, `api`, `worker` e `mailpit`; o `probe` fica num perfil à parte. Conferido num clone limpo, sem `.env`, com `make smoke`.
- **Testes:** `make ci` roda gofmt, go vet, a conferência do código gerado, os testes Go (com Postgres real em contêiner e o teste de arquitetura), tsc, vitest e o build do front.
- Integração contínua em `.github/workflows/ci.yml`. Só roda quando houver um repositório remoto (H9).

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

3. **Etapa 1 adiantada** enquanto H1 e H2 correm (exceção registrada em Decisões): plano em aprovação. A Etapa 0 só fecha com os critérios de aceite dela (arquivos das 27 UFs em 5 dias, relatório do teste e decisão do servidor).

## Registro

| Data | O que aconteceu |
| --- | --- |
| 10/11/2026 | Documentação do MVP e coletor mínimo criados. Primeira coleta real: pendente |
| 11/11/2026 | Etapa 0, tarefas 2 a 9: Makefile, CI, configuração, migrações, API com huma, River, probe, página `/robo`, SPA e Docker Compose. `make ci` e `make smoke` passam; `docker compose up` conferido num clone limpo. O coletor passou a tratar HTML genérico, 403 e 429 como bloqueio |
| 11/11/2026 | PRD, arquitetura e etapas atualizados: imobiliárias entram no MVP (Etapa 4). Não afeta as Etapas 0 a 3 |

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
| 11/11/2026 | **Exceção à ordem das etapas:** a Etapa 1 começa antes de a Etapa 0 passar nos critérios de aceite. A coleta pelo worker só vai para o servidor depois da decisão do teste de 7 dias | A coleta (H1) e o teste (H2) levam dias e o código da Etapa 1 não depende do resultado deles. Decisão da equipe |

## A verificar

Não trate estes pontos como fato. Quando verificar, mova para o Registro com o resultado.

| Ponto | Quando | Como |
| --- | --- | --- |
| O coletor baixa as 27 UFs a partir da rede da equipe? | Agora | Primeira execução |
| O IP do servidor baixa a lista todos os dias? | Etapa 0 | Teste de 7 dias |
| HTTP 403 ou 429 da Caixa é sempre bloqueio, ou aparece por instabilidade? | Primeiras coletas | Se aparecer, anotar o contexto e decidir com a equipe antes de mudar a regra |
| O que `contagem_cnefe` representa em prédios | Etapa 2 | Comparar com prédios conhecidos |
| Taxa de acerto da localização sem CEP | Etapa 2 | Medir por UF |
| Memória e tempo do lote de localização | Etapa 2 | Medir |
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
| H9 | Criar o repositório remoto e dar o primeiro push; liga a integração contínua | Agora | [ ] |
| H3 | Criar a chave do Google Maps | Antes da Etapa 3 | [ ] |
| H4 | Levantar ITBI e custas das cidades com mais imóveis | Etapa 3 | [ ] |
| H5 | Demonstrar a ficha a 5 prospects | Fim da Etapa 3 | [ ] |
| H6 | Registrar o domínio; configurar o envio de e-mail | Antes da Etapa 4 | [ ] |
| H7 | Consulta com advogado: textos da ficha, termos, uso dos dados da Caixa | Até a Etapa 6 | [ ] |
| H8 | Escolher nome e domínio sem "Caixa" | Antes do beta aberto | [ ] |
