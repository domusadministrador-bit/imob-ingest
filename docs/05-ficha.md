# A ficha do imóvel: regras e cálculos

> **Divisão do projeto (14/11/2026):** as regras, os cálculos e os textos da ficha são deste serviço e saem prontos pela API; a tela que os mostra é do app.

10/11/2026

Especifica o conteúdo da ficha: pontos de atenção, custo total, Radar do Prédio, Relógio da Caixa e a linguagem permitida.

## 1. Princípios

1. **Regra explícita e versionada.** Cada ponto de atenção sai de uma regra em `/rules/`. Nada de nota de 0 a 100.
2. **Texto vem de modelo.** O que o usuário lê são textos-modelo preenchidos com os dados do imóvel. Os modelos ficam em `/rules/texts.yaml`, marcados como `rascunho` até a revisão do advogado.
3. **Fonte e data em tudo.** Cada ponto mostra de onde veio e de quando é.
4. **"Não verificado" é um resultado.** Falta de dado é dita. Ausência de ponto de atenção nunca é apresentada como aprovação.
5. **Descrever, não aconselhar.** A ficha mostra fatos e estatísticas do passado. A decisão é do usuário.

## 2. Níveis e eixos

| Nível | Código | Quando |
| --- | --- | --- |
| Atenção alta | `high` | Pode inviabilizar a compra ou custar caro |
| Atenção | `medium` | Precisa ser verificado antes da proposta |
| Informativo | `info` | Regra da venda que o comprador precisa conhecer |
| Não verificado | `unverified` | Falta dado ou cobertura |

| Eixo | Código |
| --- | --- |
| Venda | `sale` |
| Pagamento | `payment` |
| Preço | `price` |
| Local | `location` |
| Prédio | `building` |
| Ocupação | `occupancy` |
| Débitos | `debts` |
| Dados | `data` |

## 3. Regras

Arquivo `/rules/rules.yaml`. Cada regra tem `id`, `axis`, `level`, `when`, `text_id` e, opcionalmente, `todo_id`. Os limites numéricos (85%, 180 dias, 3 imóveis) ficam no YAML, não no código.

### 3.1 Venda e pagamento

| ID | Condição | Nível | Mensagem (resumo) |
| --- | --- | --- | --- |
| `SALE-SFI-NO-REGRET` | Leilão SFI | Alta | Não há direito de arrependimento. Desistir custa multa e a comissão |
| `SALE-SFI-FEE` | Leilão SFI | Atenção | 5% de comissão do leiloeiro, paga à parte |
| `SALE-SFI-PREEMPTION` | Leilão SFI | Atenção | O antigo dono tem direito de preferência até o 2º leilão |
| `SALE-SFI-TWO-ROUNDS` | Leilão SFI | Informativo | O valor da lista é o do 1º leilão. No 2º, o mínimo pode ser menor |
| `SALE-BID-NO-REGRET` | Licitação Aberta | Alta | Não há arrependimento. Desistência tem multa de 5% e perda da comissão |
| `SALE-BID-FEE` | Licitação Aberta | Atenção | 5% de comissão do leiloeiro, à parte |
| `SALE-ONLINE-REGRET` | Venda Online ou Venda Direta | Informativo | Há 7 dias corridos de arrependimento após a homologação |
| `SALE-ONLINE-DEPOSIT` | Venda Online ou Venda Direta | Informativo | Sinal de 5% em 2 dias úteis. Desistir depois do prazo custa 5% da proposta |
| `SALE-DIRECT-FIRST` | Venda Direta | Atenção | Leva quem fizer a primeira proposta válida. Não há disputa |
| `SALE-BROKER-FREE` | Qualquer | Informativo | O corretor credenciado é pago pela Caixa, não pelo comprador |
| `PAY-CASH-ONLY` | Financiamento = Não | Alta | A lista indica que não aceita financiamento. Confirme no anúncio se aceita FGTS |
| `PAY-FINANCING` | Financiamento = Sim | Informativo | Aceita financiamento. Consulte as condições antes da proposta |
| `PAY-FGTS-UNKNOWN` | Sempre | Não verificado | O uso de FGTS só consta no anúncio oficial |

### 3.2 Preço

| ID | Condição | Nível | Mensagem (resumo) |
| --- | --- | --- | --- |
| `PRICE-STALE` | Desconto ≥ 85% | Alta | O preço chegou perto do piso de 10% da avaliação. Isso acontece depois de leilões sem comprador. Descubra por quê |
| `PRICE-MANY-DROPS` | 3 ou mais quedas no histórico | Atenção | O preço já caiu N vezes desde dd/mm |
| `PRICE-LONG-LISTED` | Mais de 180 dias na lista, contados desde a primeira vez que o Imob viu | Atenção | Está na lista há pelo menos N dias |
| `PRICE-M2-LOW` | R$/m² abaixo do 1º quartil da região, com 5 ou mais comparáveis | Informativo | Está abaixo de 75% dos imóveis da Caixa do mesmo tipo na região |
| `PRICE-M2-HIGH` | R$/m² acima do 3º quartil | Atenção | Está acima de 75% dos imóveis da Caixa do mesmo tipo na região, apesar do desconto anunciado |
| `PRICE-APPRAISAL` | Sempre | Informativo | A avaliação da Caixa é feita por vistoria externa. O desconto é sobre esse valor, que pode ser diferente do preço praticado na região |

`PRICE-M2-*` usa a área privativa; na falta dela, a total; para terreno, a do terreno. A região é o bairro quando há 5 ou mais comparáveis; senão, a cidade. Sem comparáveis, a regra não dispara e a ficha diz "sem imóveis parecidos para comparar".

### 3.3 Local (Raio-X do Endereço)

| ID | Condição | Nível | Mensagem (resumo) |
| --- | --- | --- | --- |
| `LOC-NOT-FOUND` | `geo_found = false` | Alta | O endereço da lista não foi localizado no cadastro do IBGE. Confirme o local exato pela matrícula |
| `LOC-APPROX` | Precisão `district` ou `city` | Atenção | Localização aproximada. Não foi possível achar a rua |
| `LOC-NO-NUMBER` | Endereço sem número, ou só com lote e quadra | Atenção | Endereço sem número. O ponto no mapa indica a rua, não o imóvel |
| `LOC-RISK-INSIDE` | Ponto dentro de setor de risco | Alta | O ponto fica dentro de setor de risco [alto/muito alto] de [deslizamento/inundação], mapeado pelo Serviço Geológico do Brasil em [ano]. Ver relatório |
| `LOC-RISK-NEAR` | Precisão `street` e ponto perto de setor de risco | Atenção | A rua passa a cerca de N m de um setor de risco mapeado em [ano] |
| `LOC-FLOOD-2024` | Ponto dentro da mancha da enchente de 2024 | Alta | O ponto fica dentro da área alagada observada em 06/05/2024 |
| `LOC-NO-COVERAGE` | Município sem mapeamento | Não verificado | Não há mapeamento de risco desta fonte para este município |
| `LOC-NOT-CHECKED` | Precisão insuficiente | Não verificado | Localização imprecisa: não foi possível verificar os mapas de risco |

**Vista da rua**

- Exibir só com precisão `number`, `number_approx` ou `street`.
- Painel embutido: `https://www.google.com/maps/embed/v1/streetview?key=CHAVE&location={lat},{lng}`.
- Data da imagem: consulta à Street View Metadata no navegador, na hora. Mostrar "imagem de mm/aaaa". Se não houver imagem, mostrar "sem vista da rua neste ponto".
- Com precisão `street`: "A vista mostra a rua, não necessariamente o imóvel."
- Sem chave configurada: botão com o link `https://www.google.com/maps/@?api=1&map_action=pano&viewpoint={lat},{lng}`.
- As coordenadas vêm do `geocodebr`, nunca do Google.

### 3.4 Prédio (Radar)

**Chave do prédio:** município + rua normalizada + número. Imóvel sem número não tem chave e fica fora do Radar.

Para cada chave: imóveis ativos, imóveis já vistos, imóveis que voltaram à lista e a contagem de endereços no número segundo o cadastro do IBGE.

| ID | Condição | Nível | Mensagem (resumo) |
| --- | --- | --- | --- |
| `BLDG-CLUSTER` | 3 ou mais imóveis ativos na mesma chave | Atenção | Há K imóveis da Caixa neste mesmo endereço. O IBGE registra cerca de N endereços neste número. Pergunte à administração sobre inadimplência e obras |
| `BLDG-SINGLE` | 1 ou 2 imóveis na chave, com contagem do IBGE disponível | Informativo | O IBGE registra cerca de N endereços neste número |
| `BLDG-RETURNED` | O imóvel tem evento `returned` | Atenção | Este imóvel saiu da lista e voltou em dd/mm. Pode indicar venda desfeita |
| `BLDG-NO-KEY` | Sem número | Não verificado | Sem número no endereço: não foi possível agrupar por prédio |

A mensagem é uma contagem. Não dizer que o prédio "tem problema".

### 3.5 Ocupação, débitos e dados

| ID | Condição | Nível | Mensagem (resumo) |
| --- | --- | --- | --- |
| `OCC-UNKNOWN` | Sempre | Atenção | A lista não informa a ocupação. Trate como ocupado até confirmar no local. A desocupação é por conta do comprador |
| `DEBT-SFI-ALL` | Leilão SFI | Alta | Condomínio e tributos atrasados ficam com o comprador. O valor não é informado |
| `DEBT-CAP-10` | Outras modalidades | Atenção | O anúncio costuma limitar a responsabilidade do comprador pelo condomínio atrasado a 10% da avaliação (até R$ X). Confirme a regra no anúncio deste imóvel |
| `DEBT-CONDO-LIKELY` | Apartamento | Informativo | Apartamentos têm condomínio. Peça o valor da dívida à administradora |
| `DATA-NO-AREA` | Todas as áreas ausentes | Atenção | A lista não informa a área |
| `DATA-LIST-OLD` | Lista com mais de 3 dias | Atenção | Os dados são da lista de dd/mm. O anúncio oficial pode ter mudado |

Sobre `DEBT-CAP-10`: as fontes da Caixa divergem. Páginas de imóveis de outubro e novembro de 2026 dizem "comprador até o limite de 10% da avaliação"; a cartilha diz que as dívidas são quitadas pela Caixa nessas modalidades. Por isso o texto manda confirmar no anúncio.

### 3.6 Resumo e "o que fazer agora"

- **Resumo:** frase montada por modelo a partir de tipo, modalidade, pagamento, bairro, cidade e contagem de pontos. Exemplo: "Apartamento em venda direta, só à vista, em Campo Grande, Rio de Janeiro; 4 pontos de atenção."
- **O que fazer agora:** os `todo_id` das regras disparadas, sem repetição, por ordem de nível. Exemplos: "Visite o endereço e confirme se está ocupado", "Abra a matrícula no site da Caixa e confira o endereço", "Peça à administradora o valor do condomínio atrasado", "Veja o relatório do setor de risco".

## 4. Custo total estimado

```
custo total = preço + comissão do leiloeiro + ITBI + registro
            + condomínio atrasado + tributos atrasados + desocupação + reforma
```

| Parcela | Cálculo | Origem exibida |
| --- | --- | --- |
| Preço | Valor mínimo da lista, ou o preço-alvo do usuário | "Lista da Caixa" ou "informado por você" |
| Comissão | 5% do preço em Leilão SFI e Licitação Aberta; zero nas demais | "Regra oficial" |
| ITBI | Alíquota do município × preço. Padrão de 3% quando o município não está na tabela | "Tabela do município" ou "valor padrão" |
| Registro | Faixa por UF. Padrão de 1,5% | "Tabela do estado" ou "valor padrão" |
| Condomínio atrasado | Desconhecido por padrão. A ficha mostra a regra e o teto da modalidade | "Não informado" ou "informado por você" |
| Tributos atrasados | Desconhecido por padrão | Idem |
| Desocupação | Faixa de R$ 5 mil a R$ 15 mil por padrão; o usuário pode zerar | "Estimativa" |
| Reforma | Zero por padrão | "Informado por você" |

Regras:

- Parcela desconhecida aparece como "não informado" e o total vira faixa ("de R$ X a R$ Y").
- O ITBI usa o preço pago, com o aviso "algumas prefeituras cobram sobre um valor de referência maior".
- A faixa de desocupação vem de fonte fraca. Mostrar como estimativa.
- Tabelas em `/rules/itbi.yaml` e `/rules/registry_fees.yaml`, mantidas pela equipe.
- Os valores editados ficam em `saved_listings.cost_overrides`. Sem login, a edição vale só na tela.

### Regras por modalidade

| | Venda Online | Venda Direta | Licitação Aberta | Leilão SFI |
| --- | --- | --- | --- | --- |
| Comissão do leiloeiro | Não | Não | 5%, à parte | 5%, à parte |
| Arrependimento | 7 dias corridos | 7 dias corridos | Não há | Não há |
| Desistência | Multa de 5% | Multa de 5% | Multa de 5% e perda da comissão | Multa de 5% e perda da comissão |
| Sinal | 5% em 2 dias úteis | 5% | 5% em 2 dias úteis | Conforme o edital |
| Dívidas | Ver `DEBT-CAP-10` | Idem | Idem | Comprador, integral |
| Quem leva | Maior proposta | Primeira proposta válida | Maior lance | Maior lance |

Fontes: Regras da Venda Online (versão 075), cartilha "Como comprar" (10/2026), Cartilha do Arrematante (04/2026) e editais de 2026.

## 5. Relógio da Caixa

### 5.1 O que se sabe

A Caixa não publica regra de redução de preço. Pela lei, o 1º leilão ocorre em até 60 dias da retomada e o 2º nos 15 dias seguintes. Se o 2º fracassa, o banco pode vender como quiser. Os editais dizem que a Caixa decide "a seu exclusivo critério" quando levar o imóvel à venda direta. Não há percentual, periodicidade ou piso públicos.

Por isso o Relógio só descreve o que a própria lista mostrou.

### 5.2 Definições

- **Saída:** imóvel que ficou `removed` (ausente em duas coletas válidas seguidas). A data da saída é a da primeira ausência.
- **Entrada observada:** imóvel visto pela primeira vez depois da carga inicial da UF. Os que já estavam na lista na carga inicial têm entrada desconhecida.
- **Grupo:** UF × tipo × modalidade. Quando a cidade tem dados suficientes, cidade × tipo × modalidade.
- **Dados suficientes:** pelo menos 60 dias de coleta na UF e pelo menos 30 saídas no grupo.

### 5.3 Estatísticas

| Estatística | Como calcular | Como mostrar |
| --- | --- | --- |
| **Preço de saída** | Desconto sobre a avaliação no último dia em que o imóvel apareceu. Percentis 25, 50 e 75 das saídas do grupo. Usa todas as saídas | "Imóveis parecidos saíram da lista com desconto entre X% e Y% (metade com Z% ou mais)" |
| **Tempo de espera** | Curva de sobrevivência (Kaplan-Meier) dos dias até a saída. Usa só imóveis com entrada observada; os ainda ativos entram como censurados. Mediana e intervalo de confiança | "Metade saiu da lista em até N dias" |
| **Risco de esperar** | Por faixa de desconto (0–20, 20–40, 40–60, 60% ou mais): entre os imóveis do grupo que estiveram nessa faixa, a fração que saiu da lista antes de ter uma nova queda de preço | "De cada 10 imóveis parecidos que chegaram a este desconto, Z saíram antes do corte seguinte" |
| **Ondas de corte** | Por UF: dias em que o número de quedas passou de 5 vezes a mediana diária dos últimos 30 dias, com mínimo de 50 quedas | "Últimas ondas em [UF]: dd/mm (N quedas, redução mediana de X%)" |
| **Caminho do imóvel** | Sequência de modalidades do próprio imóvel, pelos eventos `mode_changed` | "Este imóvel já passou por: Leilão SFI → Venda Direta" |

### 5.4 Regras de apresentação

- Sempre "saiu da lista", nunca "foi vendido". Junto da primeira estatística: "sair da lista pode significar venda, suspensão ou retirada pela Caixa".
- Toda frase traz o tamanho da amostra e o período: "com base em N saídas entre dd/mm e dd/mm".
- Sem dados suficientes: "Coletando desde dd/mm. Até agora, N saídas observadas neste grupo. As estatísticas aparecem a partir de 30 saídas."
- Nunca "compre agora", "espere" ou "vai baixar".
- O gráfico de preço do próprio imóvel aparece sempre, desde a primeira queda registrada.

### 5.5 Preço-alvo

O usuário informa um valor num imóvel salvo. A tarefa `notify_changes` cria o aviso "chegou ao seu preço-alvo" quando `price_cents` fica menor ou igual a ele.

## 6. Linguagem

### 6.1 Vocabulário

| Não usar | Usar |
| --- | --- |
| Imóvel seguro, sem riscos, aprovado, limpo | Nada encontrado nas fontes consultadas em dd/mm |
| Recomendamos, boa oportunidade, vale a pena, compre agora, espere | Imóveis parecidos saíram da lista com... |
| Foi vendido | Saiu da lista |
| Nota, score, ranking | Pontos de atenção |
| Bairro perigoso, área ruim, prédio problemático | O fato oficial, com fonte e ano; a contagem |
| Valor de mercado, laudo, "nossa avaliação" | Comparação com outros imóveis da Caixa. "Valor de avaliação" só como nome do campo da Caixa |
| Parecer, análise jurídica, consultoria | Ficha informativa |
| Garantimos, certificamos | Conferido na lista da Caixa de dd/mm |

### 6.2 Teste automático

Um teste falha se algum destes termos aparecer em `/rules/texts.yaml` ou nos textos que a API e as páginas deste serviço entregam (as telas do app têm teste próprio), sem distinção de maiúsculas e acentos:

`imóvel seguro`, `sem risco`, `sem riscos`, `aprovado`, `recomendamos`, `vale a pena`, `oportunidade imperdível`, `compre agora`, `foi vendido`, `vendidos`, `garantimos`, `garantido`, `certificado`, `score`, `laudo`, `valor de mercado`, `parecer`, `consultoria`, `bairro perigoso`.

Exceções ficam numa lista explícita no próprio teste. Exemplo: "não é parecer" no aviso.

### 6.3 Avisos

**Em toda ficha e no link compartilhado:**

> Conteúdo produzido por automação a partir de fontes públicas. Pode conter erros. Vale para as datas indicadas. Não é parecer nem recomendação de compra. O Imob não tem vínculo com a Caixa, não vende imóveis e não participa da compra. Confirme preço, disponibilidade e condições no anúncio oficial.

**Junto do local:** a precisão, por extenso.

**Junto dos fatos de risco:** "Mapeamento de [ano]. A situação pode ter mudado."

**Junto do Relógio:** "Estatística do passado. Não é previsão."

## 7. Dados pessoais

- A lista da Caixa descreve imóveis, não pessoas. O MVP não trata dados de antigos donos.
- Do usuário: e-mail, nome, imóveis salvos, notas e eventos de uso sem IP.
- Antes do beta aberto: política de privacidade, termos de uso, canal para pedidos de exclusão de conta.
