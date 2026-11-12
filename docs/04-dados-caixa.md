# Dados da Caixa e fontes públicas

10/11/2026

Formato real da lista da Caixa, regras de coleta e as fontes públicas usadas pelo Raio-X. O que foi conferido diretamente está dito; o resto está marcado como "a verificar".

## 1. O que o MVP coleta da Caixa

| Recurso | Endereço | O MVP usa? |
| --- | --- | --- |
| Lista por UF | `https://venda-imoveis.caixa.gov.br/listaweb/Lista_imoveis_{UF}.csv` | **Sim.** Uma vez por dia, 27 arquivos |
| Página do imóvel | `https://venda-imoveis.caixa.gov.br/sistema/detalhe-imovel.asp?hdnimovel={id}` | Só como link "Ver na Caixa" |
| Matrícula, edital, fotos | — | **Não.** Ficam atrás de proteção anti-robô ou têm uso comercial vedado |

A Caixa oferece o download da lista na página `download-lista.asp`. Não há API oficial. O portal usa o Radware Bot Manager; cabeçalhos que imitam navegador disparam CAPTCHA. O arquivo `Lista_imoveis_geral.csv` fica dias desatualizado: a fonte de verdade são os arquivos por UF.

Conferido em 09/11/2026 em três projetos públicos que coletam a lista (`tarlisodoria/garimpo-imoveis`, `vinirib/caixa-csv-mirror`, `xnetinho/caixa-imoveis`). Use-os só como referência de formato. Alguns distribuem requisições entre IPs para escapar do bloqueio: **não replique**.

## 2. Política de coleta

| Regra | Valor |
| --- | --- |
| Origem | Um único IP fixo |
| User-agent | `ImobBot/0.1 (+https://DOMINIO/robo; coleta diaria da lista publica; contato: CONTATO)`. Enquanto não há domínio, sem o `+URL`. Montado por `internal/botinfo`, o mesmo para coletor e probe. A página `/robo` explica quem somos e como pedir para parar |
| Frequência | 27 downloads por dia, em sequência, 10 segundos entre UFs, de madrugada |
| Novas tentativas | No máximo 2 por UF por dia |
| Diante de bloqueio | Parar, registrar, alertar. Não mudar cabeçalhos, não trocar de IP, não tentar de novo no mesmo dia |
| Trocar de servidor | Permitido uma vez, de forma declarada, se o IP inicial for bloqueado. Alternar entre IPs não é permitido |

**Proibido:** rotacionar IPs ou user-agents, usar proxies, simular navegador, resolver CAPTCHA, usar runners do GitHub como coletor.

## 3. A lista por UF

### 3.1 Formato

| Linha | Conteúdo |
| --- | --- |
| 1 | Vazia |
| 2 | `Lista de Imóveis da Caixa;;Data de geração:;06/11/2026;...` |
| 3 | Cabeçalho |
| 4 | Vazia |
| 5 em diante | Dados |

- Codificação **Windows-1252**. Separador `;`.
- Os campos vêm com espaços nas pontas. Apare todos.
- Em Go: `charmap.Windows1252.NewDecoder()` + `encoding/csv` com `Comma = ';'`, `LazyQuotes = true`, `FieldsPerRecord = -1`.

Exemplo real (RJ, lista de 06/11/2026):

```
 N° do imóvel;UF;Cidade;Bairro;Endereço;Preço;Valor de avaliação;Desconto;Financiamento;Descrição;Modalidade de venda;Link de acesso

 8444413568670 ;RJ ;ARARUAMA ;ITATIQUARA ;RUA WALDOMIRO MAXIMO CARVALHO, N. 106, CS 01, LT 510, QD 34 ;64.962,97;164.000,00;60.39;Não;Casa, 0.00 de área total, 52.01 de área privativa, 115.00 de área do terreno, 1 vaga(s) de garagem.;Venda Direta Online;https://venda-imoveis.caixa.gov.br/sistema/detalhe-imovel.asp?hdnimovel=8444413568670
```

### 3.2 Colunas

| Coluna | Campo | Como tratar |
| --- | --- | --- |
| N° do imóvel | — | **Não use.** Pode vir em notação científica |
| Link de acesso | `caixa_id`, `source_url` | O ID confiável é o parâmetro `hdnimovel`. É texto: a maioria tem 13 dígitos, alguns têm 8 |
| UF, Cidade, Bairro, Endereço | `uf`, `city`, `district`, `address` | Caixa alta, quase sempre sem acento |
| Preço | `price_cents` | Valor mínimo de venda. Milhar com `.` e decimal com `,` |
| Valor de avaliação | `appraisal_cents` | Mesmo formato |
| Desconto | `discount_pct` | Decimal com `.` |
| Financiamento | `accepts_financing` | `Sim` ou `Não` |
| Descrição | `description` e derivados | Ver 3.3 |
| Modalidade de venda | `sale_mode` | Ver 3.4 |

Mapeie as colunas **pelo nome do cabeçalho**, não pela posição. Coluna desconhecida vai para um campo `extra`.

**A lista não tem CEP, coordenadas, ocupação, FGTS, datas de leilão nem número de matrícula.**

### 3.3 Descrição

Padrão: `Tipo, X de área total, Y de área privativa, Z de área do terreno, N qto(s), a.serv, WC, N sala(s), cozinha, N vaga(s) de garagem.`

- **Tipo:** primeiro termo. Agrupe em `house` (casa, sobrado), `apartment`, `land` (terreno, gleba), `commercial` (prédio, loja, sala, galpão, comercial), `other`.
- **Áreas:** `0.00` significa ausente. Grave nulo.
- **Quartos e vagas:** só quando aparecem. Não estime.
- Extração por expressão regular. Guarde o texto original.

### 3.4 Modalidades

Fotografia da lista de 06/11/2026 (23.997 imóveis):

| Texto na lista | `sale_mode` | Imóveis | Desconto mediano |
| --- | --- | --- | --- |
| Venda Direta Online | `direct_online` | 14.004 | 44,9% |
| Leilão SFI - Edital Único | `sfi_auction` | 5.785 | 0% (a lista mostra o valor do 1º leilão) |
| Venda Online | `online` | 2.276 | 45,5% |
| Licitação Aberta | `open_bid` | 1.932 | 40,3% |

Outros números da mesma data, úteis para testar: RJ 8.744 · GO 3.406 · SP 3.077 · PE 1.090 · RS 987 · MG 853. Apartamentos 13.631, casas 9.122, terrenos 920. Financiamento "Sim" em 1.952. Desconto mediano geral 41,5%.

Texto de modalidade desconhecido: grave como veio, classifique como `other` e alerte no admin.

### 3.5 Validação antes de gravar

Um arquivo só é aceito se:

1. a resposta for HTTP 200 e o conteúdo não for HTML;
2. os primeiros bytes contiverem `Lista de Im`;
3. o cabeçalho tiver `Link de acesso` e `Modalidade de venda`;
4. houver pelo menos uma linha de dados com ID numérico.

Arquivo recusado nunca substitui o dado anterior.

**Como detectar bloqueio:** HTTP 200 com HTML onde deveria vir CSV, mesmo sem citar a proteção; HTTP 403 ou 429; redirecionamento; host `validate.perfdrive.com`; texto "Radware", "ShieldSquare" ou "captcha" em qualquer resposta. Não seguir redirecionamentos. Na dúvida, é bloqueio: perder um dia custa menos que insistir. Uma página de erro em HTML com HTTP 502 é falha comum, não bloqueio (seção 3.6).

### 3.6 Problemas conhecidos

| Problema | O que fazer |
| --- | --- |
| A Caixa às vezes responde HTTP 502 | Registrar e tentar no dia seguinte |
| A lista pode ficar dias atrás da página oficial | Mostrar a data de geração em toda tela |
| O mesmo arquivo de ontem | Comparar o SHA-256; se igual, registrar `unchanged` |
| Primeira coleta de uma UF | Marcar como carga inicial. Não gerar evento "novo" nem alerta |
| UF grande (RJ tem mais de 8 mil linhas) | Gravar em lotes de 500. Só marcar `ok` depois de gravar tudo |
| Arquivo truncado | Com menos de 50% das linhas da coleta anterior, aceitar atualizações mas **não marcar ninguém como removido**, e alertar |
| Descontos de 85% ou mais | São reais: o valor mínimo cai até 10% da avaliação depois de leilões sem comprador |
| Reprecificação em massa | Em 20/10/2026 houve 3.931 quedas num dia. O e-mail diário precisa agrupar |

## 4. Comparação entre dias

| Situação | Ação | Evento |
| --- | --- | --- |
| ID novo | Inserir; `first_seen_on` = data da lista | `new` (exceto na carga inicial) |
| Preço menor | Atualizar; linha em `listing_history` | `price_down` com preço anterior e atual |
| Preço maior | Idem | `price_up` |
| Modalidade diferente | Idem | `mode_changed` |
| Outros campos diferentes | Atualizar; refazer a localização se o endereço mudou | — |
| ID ausente pela 1ª vez | `status = missing` | `missing` |
| ID ausente pela 2ª coleta válida seguida | `status = removed`; `removed_on` = data da 1ª ausência | `removed` |
| ID ausente que reaparece | `status = active` | `returned` |

O imóvel removido continua no banco, com ficha e histórico. A tela mostra "saiu da lista da Caixa em dd/mm".

Reprocessar o mesmo arquivo duas vezes não pode criar eventos duplicados.

## 5. Teste de viabilidade de 7 dias

Subcomando `app probe run`, rodando no servidor candidato (`docker compose --profile probe run --rm probe`). Grava em `probe_requests`: horário, UF, URL, IP de origem, status HTTP, bytes, tipo de conteúdo, se detectou bloqueio, se veio uma lista válida, latência e o erro. O probe não guarda o arquivo baixado.

- **Volume:** as 27 UFs, uma vez por dia, 10 segundos entre elas, **sem nova tentativa**. UF já sondada no dia é pulada.
- **Bloqueio:** a passada para na hora e o probe se recusa a rodar por 24 horas, contadas do último bloqueio registrado.
- **Tentativa válida:** HTTP 200, sem sinal de bloqueio e aceita pela validação da seção 3.5.
- **Dia:** contado no horário de Brasília.
- **Sucesso:** pelo menos 95% dos pares dia × UF válidos. O denominador é dias do teste × 27: UF não sondada conta como inválida.
- **IP de origem:** informado pelo operador em `PROBE_SOURCE_IP`. O probe não consulta serviço externo para descobrir o IP.
- **Se falhar nos dias 1 e 2:** repetir uma vez num servidor com IP brasileiro. Esse é o segundo e último braço.
- **Saída:** `app probe report` imprime o relatório em Markdown com a tabela por dia e por UF. O relatório descreve; a decisão é da equipe e fica em `01-estado.md`.

Enquanto o servidor não é escolhido, o coletor mínimo (`cmd/coletor`) roda de um computador da equipe para não perder histórico.

## 6. Fontes públicas do Raio-X

| Fonte | Para quê | Situação |
| --- | --- | --- |
| **Cadastro de endereços do Censo 2022 (CNEFE, IBGE)**, via `geocodebr` | Localizar o endereço, declarar a precisão, obter setor censitário e contagem de endereços no número | Cobertura nacional. A biblioteca em Python é versão inicial |
| **Setorização de risco geológico (Serviço Geológico do Brasil)** | Setores de risco alto e muito alto de deslizamento e inundação | Arquivos vetoriais por município, em datas diferentes. **A verificar:** como baixar em lote, formato exato, lista de municípios mapeados |
| **Mancha da enchente de maio de 2024 no RS** (UFRGS/IPH, no Zenodo: registros 11164050 e 11185049) | Área alagada observada por satélite em 06/05/2024 | Geopackage. **A verificar:** licença de cada arquivo |
| **Municípios do IBGE** (API de localidades e malha) | Nomes com acento e códigos, carregados pela migração `000003_cities` (5.571 municípios, 11/11/2026). A cidade da lista casa pelo nome sem acento e em maiúsculas: 1.219 de 1.230 cidades da lista de 10/11/2026. No DF, todo imóvel recebe o código de Brasília (a lista usa regiões administrativas); distritos ficam sem código | Aberta |
| **Google Maps Embed e Street View Metadata** | Vista da rua embutida e data da imagem | Gratuitos, com chave. Usar com as coordenadas do `geocodebr`. A consulta de data é feita na hora, no navegador, e não é guardada |
| **OpenStreetMap** (mapa base) | Mapa | Exige atribuição |

### 6.1 Localização

Entrada do `geocodebr`: logradouro, número, bairro, município, UF. Sem CEP, porque a lista não traz.

Saída usada:

| Campo do `geocodebr` | Vai para |
| --- | --- |
| `lat`, `lon` | `geom` |
| `precisao` (`numero`, `numero_aproximado`, `logradouro`, `cep`, `localidade`, `municipio`) | `geo_precision` (`number`, `number_approx`, `street`, `street`, `district`, `city`) |
| `desvio_metros` | `geo_radius_m` |
| `endereco_encontrado` | `geo_matched_address` |
| `cod_setor` | `census_sector` |
| `contagem_cnefe` | `address_count` |

**A verificar na Etapa 2:** o significado exato de `contagem_cnefe` em prédios (endereços no mesmo número ou outra coisa) e a taxa de acerto em endereços como "LT 09 QD O" e "N. SN".

Normalização antes de enviar (em Go): expandir abreviações (R → RUA, AV → AVENIDA), separar lote, quadra, bloco e apartamento para um campo de complemento, tratar "S/N" e "N. SN" como sem número.

Sem resultado: centro do município, precisão `city`, `geo_found = false`.

### 6.2 Camadas de risco

- Carregar os polígonos em `layer_areas` com tipo, grau, ano do mapeamento e link do relatório.
- Registrar em `layer_coverage` quais municípios têm mapeamento.
- Cruzamento, por precisão do imóvel:

| Precisão | Regra |
| --- | --- |
| `number`, `number_approx` | Ponto dentro do polígono → `inside` |
| `street` | Ponto a até `geo_radius_m` do polígono → `near` |
| `district`, `city`, `none` | Não cruzar. A ficha diz "localização imprecisa: não foi possível verificar" |

- Município sem linha em `layer_coverage`: a ficha diz "sem mapeamento desta fonte para este município".

## 7. Atribuição em tela

Em toda ficha e no rodapé da busca:

- "Fonte: Caixa Econômica Federal — venda-imoveis.caixa.gov.br. Lista de dd/mm/aaaa."
- "O Imob não tem vínculo com a Caixa. Confirme preço, disponibilidade e condições no anúncio oficial."
- Botão "Ver na Caixa".
- Junto de cada fato do Raio-X: nome da fonte, ano e link.
