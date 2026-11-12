# AGENTS.md — guia para a IA que vai desenvolver este projeto

Você vai construir o **Imob** (nome provisório): uma plataforma web que mostra os imóveis à venda pela Caixa Econômica Federal e revela, para cada um, oportunidades e problemas que o anúncio não mostra.

A plataforma só informa. Não vende, não intermedeia e não dá lances.

Este arquivo é o ponto de entrada. Leia-o inteiro antes de escrever código.

## 1. Ordem de leitura

| Ordem | Arquivo | Para quê |
| --- | --- | --- |
| 1 | `docs/01-estado.md` | **Onde o projeto está e qual é o próximo passo** |
| 2 | `docs/02-prd.md` | O que é o produto |
| 3 | `docs/03-arquitetura.md` | Stack, estrutura, modelo de dados, API |
| 4 | `docs/04-dados-caixa.md` | Formato real da lista da Caixa, regras de coleta, fontes públicas |
| 5 | `docs/05-ficha.md` | Regras da ficha, custo total, Radar, Relógio, linguagem |
| 6 | `docs/06-etapas-mvp.md` | **O plano de execução**, com tarefas e critérios de aceite |

Estes seis arquivos são toda a documentação. Se algo não está neles, não faz parte do MVP.

## 2. Regras que não se negociam

Se uma tarefa só puder ser feita violando uma destas regras, pare e avise o humano.

1. **Coleta responsável.** Um único IP fixo, robô identificado com contato, intervalo entre requisições. Ao primeiro sinal de bloqueio, CAPTCHA ou redirecionamento, a coleta **para** por 24 horas.
2. **Nunca contornar proteção.** Proibido: rotacionar IPs ou user-agents, usar proxies, simular navegador, resolver CAPTCHA, usar runners do GitHub como coletor.
3. **Só a lista por UF.** O MVP não coleta página de imóvel, matrícula, edital nem foto da Caixa.
4. **Nunca apagar os arquivos de `dados/bruto/`.** São a matéria-prima do histórico e não podem ser baixados de novo.
5. **Nenhum resultado significa "seguro".** Não existe semáforo verde, selo de aprovado nem nota de 0 a 100.
6. **Descrever, não aconselhar.** Nunca "compre", "espere", "boa oportunidade". Sempre "saiu da lista", nunca "foi vendido".
7. **Só fato oficial, com fonte, ano e link.** Nenhuma nota própria sobre bairro, vizinhança ou prédio. Sem dados de criminalidade e sem classificação de favela.
8. **Precisão declarada.** Localização imprecisa aparece como área, nunca como pino exato. Com precisão insuficiente, os fatos sobre o ponto não são avaliados.
9. **"Sem mapeamento" não é "sem risco".** Onde a fonte não cobre, a ficha diz isso.
10. **Toda informação exibida tem fonte e data.**
11. **Sem IA no MVP.** Nenhuma chamada a modelo de linguagem, nenhum serviço pago por uso.
12. **Dois tipos de cliente, um modelo só.** Pessoa e imobiliária são organizações (`personal` e `agency`). Dados de cada organização isolados, com teste automático em toda rota.

O vocabulário permitido e a lista de termos proibidos estão em `docs/05-ficha.md`, seção 6.

## 3. Stack

| Camada | Escolha |
| --- | --- |
| Backend | Go, monólito modular, um binário com os subcomandos `api`, `worker`, `probe`, `import`, `openapi` |
| HTTP e contrato | `net/http` + huma v2 gerando OpenAPI 3.1 |
| Banco | PostgreSQL com PostGIS, `pg_trgm` e `unaccent` |
| Acesso a dados | pgx v5 + sqlc; migrações com golang-migrate (`NNNNNN_nome.up.sql` e `.down.sql` em `db/migration`, pelo Makefile e pelo serviço `migrate` do Compose) |
| Mocks | mockery v3, configurado em `.mockery.yml`. Gerados por `make generate`, nunca escritos à mão |
| Comandos | `Makefile` na raiz. Tudo que se roda no projeto tem um alvo |
| Fila | River, no próprio Postgres |
| Login | Código por e-mail + Google; sessões com `alexedwards/scs` |
| Frontend | Vite + React + TypeScript; TanStack Router e Query; Tailwind + shadcn/ui |
| Mapa | MapLibre GL JS |
| Localização | `geocodebr` num contêiner Python de lote, comunicando só por tabela |
| Vista da rua | Google Maps Embed |
| Infra | Docker Compose; Caddy; uma VPS |

**Versões:** não fixe versões de memória. Ao instalar, consulte a versão estável atual e registre em `docs/01-estado.md`.

## 4. Convenções

- **Idioma:** código, tabelas, colunas e rotas em inglês. Interface, e-mails, textos-modelo, mensagens de log voltadas ao operador e documentação em português do Brasil. O pacote `internal/caixa`, já existente, segue isso.
- **Nomes de domínio:** use o glossário de `docs/03-arquitetura.md`, seção 4.
- **Dinheiro:** `NUMERIC(14,2)` ou centavos em `bigint` no banco; centavos inteiros no Go e na API. Nunca `float`.
- **Datas:** `timestamptz` em UTC. Datas sem hora (data de geração da lista) são `date` e são formatadas sem fuso.
- **IDs públicos:** nunca sequenciais. O número do imóvel na Caixa é texto.
- **Configuração:** só por variáveis de ambiente, com `.env.example` completo.
- **Um comando sobe tudo:** `docker compose up`.

## 5. Organização do código e arquitetura limpa

A regra central: **as dependências apontam para dentro.** Regra de negócio não conhece banco, HTTP nem fila.

### Camadas de cada módulo (`internal/<módulo>/`)

| Camada | Onde | O que tem | O que não pode importar |
| --- | --- | --- | --- |
| **Domínio** | `domain.go` e arquivos irmãos | Tipos, cálculos e regras puras | Qualquer coisa fora da biblioteca padrão |
| **Casos de uso** | `service.go` | Orquestração: recebe as portas no construtor e executa um fluxo | `pgx`, `net/http`, `huma`, `river` |
| **Portas** | `ports.go` | Interfaces pequenas que o módulo precisa (repositório, relógio, arquivos, e-mail) | — |
| **Adaptadores** | `postgres/`, `http/`, `jobs/`, clientes externos | Implementam as portas; traduzem entre o formato de fora e o domínio | Outros módulos de domínio |
| **Composição** | `cmd/app` | O único lugar que conhece as implementações concretas e monta tudo | — |

### Regras

1. Handler HTTP e tarefa de fila só fazem três coisas: converter a entrada, chamar **um** caso de uso, converter a saída. Sem regra de negócio.
2. SQL fica só nos adaptadores `postgres/` (sqlc). Consulta de leitura pode filtrar e agregar; decisão de negócio fica no domínio.
3. A interface é declarada por quem consome, e é pequena.
4. Um módulo não importa outro módulo. Quando precisa, declara a porta e a composição liga os dois.
5. Tipos da API, tipos do domínio e linhas do banco são três coisas diferentes, com conversão explícita.
6. Hora, rede, disco e aleatoriedade entram por porta, para que os testes controlem.
7. Erros de domínio são tipados. Quem traduz para HTTP é o adaptador.
8. Injeção por construtor. Sem estado global e sem `init()` com efeito.
9. Sem pacotes `utils`, `common` ou `helpers`. Código compartilhado tem nome de assunto e mora em `internal/platform`.
10. Arquivos pequenos e de um assunto só. Passou de umas 300 linhas, divida.
11. Sem camada vazia: módulo simples pode ter domínio e caso de uso no mesmo pacote. A regra de dependência vale sempre.

### Testes por camada

- **Domínio:** testes unitários puros, sem banco e sem rede. É onde deve estar a maior parte dos testes.
- **Casos de uso:** com mocks das portas, gerados pelo mockery.
- **Adaptadores:** integração com Postgres real (`testcontainers-go`) ou servidor HTTP de teste.
- **Teste de arquitetura:** um teste que falha se um arquivo de domínio ou de caso de uso importar `pgx`, `net/http`, `huma` ou `river`, ou se um módulo importar outro.

### Frontend

- `web/src/features/<assunto>/` reúne telas, componentes, hooks e tipos daquele assunto.
- Componente não chama `fetch`. Dados vêm de hooks (TanStack Query) sobre o cliente gerado do OpenAPI.
- Filtros e posição do mapa vivem na URL, não em estado solto.
- Componentes de apresentação recebem tudo por propriedade e não acessam dados.
- `components/ui` só tem componente genérico.
- Regra de negócio não mora no front: pontos de atenção, textos e valores padrão vêm prontos da API. O front soma e formata.

### Código que já existe

Separado na Etapa 1. `internal/caixa` é domínio puro: UFs, endereço da lista, validação, detecção de bloqueio e `Classify`. A requisição fica em `internal/caixa/http`. O `Collector` do coletor mínimo mora em `cmd/coletor`, até o worker assumir a coleta no servidor. O leitor completo da lista (`ParseList`) é do domínio de `internal/catalog`, o único que o usa.

## 6. Como trabalhar

1. Leia `docs/01-estado.md` e continue do "Próximo passo".
2. Siga `docs/06-etapas-mvp.md` na ordem. Não comece uma etapa sem a anterior ter passado nos critérios de aceite.
3. Uma tarefa por vez, com teste junto. Commits pequenos, mensagem em português dizendo o que mudou e por quê.
4. **Ao terminar a sessão, atualize `docs/01-estado.md`:** status das etapas, o que existe, próximo passo, uma linha no Registro, decisões novas e pontos verificados.
5. Se a realidade contradisser um documento (formato diferente, biblioteca descontinuada, bloqueio da fonte), corrija o documento no mesmo commit.
6. Tarefas marcadas **(humana)** não são suas. Deixe-as anotadas em `docs/01-estado.md` e siga com o que não depende delas.

### Definição de pronto

- o teste automatizado correspondente existe e passa;
- `gofmt`, `go vet` e `tsc` passam;
- as rotas novas aparecem no OpenAPI e o cliente TypeScript foi regenerado;
- rotas de organização novas entraram no teste de isolamento;
- o teste de arquitetura passa;
- os textos de tela passam no teste de termos proibidos;
- o que mudou no banco tem migração de ida e de volta.

### Quando parar e perguntar ao humano

- Qualquer bloqueio ou resposta estranha da Caixa.
- Qualquer coisa que exija contrato, pagamento, conta em serviço externo ou chave de API.
- Texto que soe como recomendação, garantia ou juízo sobre bairro ou prédio.
- Uma tarefa que só fecha aumentando o escopo. A regra é: item novo só entra se outro sair.
- Um item de "A verificar" em `docs/01-estado.md` que, verificado, contradiz o plano.

## 7. Comandos

```
docker compose up                    sobe tudo: db, migrate, api, worker, mailpit
make ci                              o que a integração contínua roda
make test                            testes Go (os de integração precisam de Docker)
make test-short                      só os testes unitários
make generate                        sqlc, mocks, OpenAPI e cliente TypeScript
make postgres                        sobe só o banco, em localhost:54320
make migrateup | migratedown1        aplica | desfaz migrações (golang-migrate, DB_URL)
make new_migration name=descricao    cria db/migration/NNNNNN_descricao.up.sql e .down.sql
make server                          roda a API fora do Docker
make web-dev                         SPA em http://localhost:5173, com proxy para a API
make build                           bin/app com a SPA embutida
make smoke                           sobe o Compose e confere as rotas
make import                          aplica ao catálogo os arquivos de dados/bruto/ (DATA_DIR)
make coletor                         compila bin/coletor
make geocoder-test                   testes do geocodificador Python, dentro da imagem
docker compose --profile geo up      sobe também o geocodificador (baixa 1,1 GB na primeira vez)
BOT_CONTACT=SEU_EMAIL bin/coletor    baixa a lista das 27 UFs para dados/bruto/ (-ufs RJ,GO,SP)
```

Nenhum alvo faz requisição à Caixa. Rodar o coletor e o probe contra o site real são tarefas humanas. A coleta pelo worker só liga no servidor, com `deploy/compose.server.yaml`; no `docker compose up` de desenvolvimento ela fica fixa em desligada.

O admin fica em `/admin` (coleta) e `/admin/geo` (qualidade da localização), com a senha de `ADMIN_PASSWORD`.

Para entrar na SPA durante o desenvolvimento, peça o código em `/entrar` e leia o e-mail no Mailpit, em http://localhost:8025. Fora do Docker e sem `SMTP_ADDR`, o código aparece no log da API.

O coletor sai com código 2 quando detecta bloqueio e fica suspenso por 24 horas. Não remova o arquivo de suspensão para forçar uma nova tentativa.
