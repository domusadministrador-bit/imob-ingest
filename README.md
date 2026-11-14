# Imob (nome provisório)

Plataforma que mostra os imóveis à venda pela Caixa Econômica Federal e revela, para cada um, oportunidades e problemas que o anúncio não mostra: onde fica de verdade, o que os mapas oficiais dizem do ponto, quantos imóveis da Caixa há no mesmo prédio, como o preço se comportou e quanto custa no fim.

A plataforma só informa. Não vende, não intermedeia e não tem vínculo com a Caixa.

**Este repositório é o serviço de dados:** coleta e processa fontes públicas (hoje, a lista da Caixa) e serve os dados por uma API de leitura. O app (telas, contas, clientes, salvos) é outro projeto, que consome esta API.

Projeto de Vitor e Samuel.

## Situação

Veja [`docs/01-estado.md`](docs/01-estado.md).

## Começar

Precisa de Go e Docker.

```
docker compose up        sobe banco, migrações, API, worker e Mailpit
                         a API fica em http://localhost:8080/api/v1 (documentação em /api/v1/docs)
make ci                  formatação, código gerado e testes
```

O contrato da API está em [`api/openapi.json`](api/openapi.json).

Os demais comandos estão no `Makefile` e resumidos em [`AGENTS.md`](AGENTS.md), seção 7.

O coletor baixa a lista das 27 UFs para `dados/bruto/`. Ele deve rodar uma vez por dia desde já: o histórico de preços só existe se a lista for guardada todos os dias.

```
make coletor
BOT_CONTACT=SEU_EMAIL bin/coletor
```

## Documentos

| Arquivo | Conteúdo |
| --- | --- |
| [`AGENTS.md`](AGENTS.md) | Guia para a IA de desenvolvimento |
| [`docs/01-estado.md`](docs/01-estado.md) | Onde o projeto está, próximo passo, decisões, pendências |
| [`docs/02-prd.md`](docs/02-prd.md) | PRD do MVP |
| [`docs/03-arquitetura.md`](docs/03-arquitetura.md) | Stack, estrutura, modelo de dados, API |
| [`docs/04-dados-caixa.md`](docs/04-dados-caixa.md) | Formato da lista da Caixa, regras de coleta, fontes públicas |
| [`docs/05-ficha.md`](docs/05-ficha.md) | Regras da ficha, custo total, Radar, Relógio, linguagem |
| [`docs/06-etapas-mvp.md`](docs/06-etapas-mvp.md) | Plano de execução |
