# PRD do MVP — Imob

> **Divisão do projeto (14/11/2026):** as telas, contas, imóveis salvos e avisos descritos aqui são do app, em outro projeto. Este repositório é o serviço de dados: coleta, processamento e a API que o app consome.

10/11/2026 · Vitor e Samuel · versão final

Este documento descreve só o MVP. O que não está aqui não faz parte dele.

## 1. O produto

O Imob mostra os imóveis à venda pela Caixa, nas 27 UFs, e revela para cada um as **oportunidades e os problemas que o anúncio não mostra**.

É uma plataforma de informação. Não vende, não intermedeia e não dá lances. A decisão de compra é do usuário e acontece fora dela, no site da Caixa.

**Frase de venda:** "o agregador mostra a lista; o Imob mostra o que a lista não diz".

O MVP responde a quatro perguntas que os agregadores de hoje não respondem:

| Pergunta do comprador | Recurso | De onde vem |
| --- | --- | --- |
| **Este endereço existe? Onde fica de verdade?** | Raio-X do Endereço | Cadastro de endereços do Censo 2022 (IBGE), vista da rua do Google, mapas oficiais de risco |
| **Este prédio tem algum problema?** | Radar do Prédio | Lista da Caixa cruzada com o cadastro de endereços |
| **Vale esperar o próximo corte de preço?** | Relógio da Caixa | Histórico diário da própria lista |
| **Quanto custa no fim e quais são as pegadinhas?** | Custo real e pontos de atenção | Regras oficiais de cada modalidade |

Tudo sai de dados públicos e da lista diária da Caixa. **O MVP não usa IA** e o custo de operação fica perto de zero.

## 2. Por que este recorte

- **Busca, mapa, alertas e leitura de documento por IA já existem** em mais de 15 agregadores e em pelo menos 8 ferramentas. Nisso só dá para empatar.
- **A Caixa não publica regra de redução de preço.** Ela decide "a seu exclusivo critério". Só quem guarda a lista todos os dias consegue dizer como os preços se comportam. Cada dia de histórico é uma vantagem que o concorrente não recupera depois.
- **A lista da Caixa não tem CEP nem coordenadas.** Os agregadores trabalham com o endereço em texto. Localizar 100% do estoque com precisão declarada não foi encontrado em nenhum concorrente.
- **A lista por UF é a única fonte da Caixa coletável com segurança.** A página de cada imóvel e a matrícula ficam atrás de proteção anti-robô. O MVP não depende delas.

## 3. Público

| Persona | Como usa |
| --- | --- |
| **Pequeno investidor** | Compra com frequência e hoje usa um agregador. **É o alvo da primeira prospecção** |
| **Comprador leigo** | Quer morar ou fazer um primeiro investimento. Avalia de 3 a 10 imóveis durante algumas semanas |
| **Corretor autônomo** | Trabalha sozinho, pesquisa imóveis da Caixa para os próprios clientes e envia a ficha a eles |
| **Imobiliária** | Equipe de corretores que pesquisa imóveis da Caixa para clientes, divide os imóveis entre si e envia a ficha ao cliente |

**São dois tipos de cliente, e os dois entram no MVP:**

| Tipo | Conta | O que tem a mais |
| --- | --- | --- |
| **Pessoa** (cliente final ou corretor autônomo) | Individual | — |
| **Imobiliária** | De equipe, com vários membros | Convites, papéis, imóveis salvos compartilhados, responsável por imóvel |

Por baixo, as duas são a mesma coisa: uma **organização**. A pessoa tem uma organização de um membro só; a imobiliária tem uma organização com vários. Os imóveis salvos, as notas e as buscas pertencem à organização. Assim, uma pessoa que vira imobiliária não perde nada, e um corretor pode ter a conta pessoal e a da imobiliária com o mesmo login.

**O MVP precisa provar duas coisas:**

1. Quem hoje usa um agregador prefere abrir a ficha do Imob para decidir sobre um imóvel da Caixa.
2. Alguém demonstra disposição a pagar, clicando nos botões de plano.

## 4. Os quatro diferenciais

### 4.1 Raio-X do Endereço

O que o usuário vê na ficha:

- **Local confirmado**, com a precisão por extenso: "no número", "na rua", "no bairro" ou "só a cidade". Localização imprecisa aparece como área, nunca como pino exato.
- **Alerta "endereço não localizado no cadastro do IBGE"**, quando for o caso.
- **Vista da rua** embutida, com a data da imagem.
- **Fatos oficiais sobre o ponto**, cada um com fonte e ano:
  - dentro de setor de risco alto ou muito alto de deslizamento ou inundação, mapeado pelo Serviço Geológico do Brasil;
  - dentro da área alagada observada na enchente de maio de 2024 (Rio Grande do Sul).

Regras:

- Só fato oficial, com fonte, data e link. Nunca uma nota própria de "bairro bom" ou "bairro perigoso".
- Onde não há mapeamento, a ficha diz "sem mapeamento para este município", e não "nada encontrado".
- Com localização imprecisa, os fatos sobre o ponto não são avaliados e a ficha diz isso.

### 4.2 Radar do Prédio

O que o usuário vê:

- "Há **7 imóveis da Caixa** neste mesmo endereço. O IBGE registra cerca de 48 endereços neste número."
- "Este imóvel **voltou à lista** 2 vezes desde dd/mm."

A ficha mostra a contagem, sem juízo. O texto orienta: "pergunte à administração do condomínio sobre inadimplência e obras".

### 4.3 Relógio da Caixa

O que o usuário vê:

- **Preço ao longo do tempo** do imóvel e quantas vezes caiu.
- **Preço de saída:** "apartamentos como este, em [cidade], saíram da lista com desconto entre X% e Y%".
- **Tempo de espera:** "metade saiu em até N dias".
- **Risco de esperar:** "de cada 10 imóveis parecidos que chegaram a este desconto, Z saíram da lista antes do corte seguinte".
- **Ondas de corte:** as datas em que a Caixa reduziu muitos preços de uma vez.
- **Preço-alvo:** o usuário marca "me avise se chegar a R$ X".

Regras:

- "Saiu da lista" não é o mesmo que "foi vendido". A ficha sempre usa "saiu da lista".
- É descrição do que já aconteceu, com tamanho da amostra e período. Nunca "compre agora" nem "espere".
- As estatísticas só aparecem quando há dados suficientes. Até lá, a ficha mostra "coletando desde dd/mm; N saídas observadas". A estimativa é de 60 a 90 dias de coleta para as maiores praças (RJ, GO, SP).

### 4.4 Custo real e pontos de atenção

- **Custo total estimado:** preço, comissão do leiloeiro, ITBI, registro, dívidas conforme a regra da modalidade, desocupação e reforma. Cada parcela mostra a origem e pode ser editada. Havendo parcela desconhecida, o total aparece como faixa.
- **Pontos de atenção por regra visível**, em linguagem simples. Exemplos:
  - "A lista indica que não aceita financiamento." (vale para 92% dos imóveis)
  - "Leilão sem direito de arrependimento."
  - "5% de comissão do leiloeiro, à parte."
  - "Desconto perto de 90% indica imóvel que passou por leilões sem comprador."
  - "A Caixa não informa a ocupação. Trate como ocupado até confirmar."
- **"O que fazer agora":** lista curta de verificações.

Não há nota de 0 a 100, semáforo verde nem selo de "imóvel seguro".

## 5. O que mais entra no MVP

**Catálogo e busca**

- Lista da Caixa atualizada todo dia.
- Mapa e lista sincronizados, com filtros refletidos na URL.
- Filtros: UF, cidade, bairro, tipo, preço, desconto, modalidade, aceita financiamento, área, quartos, pontos de atenção.
- Busca de cidade e bairro que tolera erro de digitação ("Sao Joze" encontra São José).
- Toda tela mostra a data da lista da Caixa de onde vieram os dados.

**Conta e acompanhamento**

- Cadastro por código enviado ao e-mail e por Google. No cadastro, a pessoa escolhe: "sou comprador ou corretor autônomo" ou "sou imobiliária".
- Cadastro de imobiliária: nome da imobiliária, CRECI (opcional), cidade e UF.
- Imobiliária convida membros por e-mail, com papel: dono, administrador ou membro.
- Quem participa de mais de uma organização troca a organização ativa no menu.
- Imóveis salvos, com status, preço-alvo e notas. Na imobiliária, todos os membros veem os mesmos imóveis salvos, cada imóvel pode ter um responsável e cada nota mostra o autor.
- Um e-mail diário com o que mudou: preço caiu, chegou ao preço-alvo, mudou de modalidade, saiu da lista.
- Buscas salvas com alerta de imóveis novos.
- Link compartilhável da ficha, sem login, com prévia para WhatsApp.

**Operação e medição**

- Admin interno: situação da coleta por UF, falhas, contagens.
- Botões "Plano Pro" e "Ler matrícula com IA", que só registram o interesse. Servem para medir o que construir depois.
- Termos de uso, política de privacidade e avisos.

## 6. Limites

O produto não dá lances, não intermedeia a compra, não emite parecer nem recomendação, não copia fotos da Caixa, não revende a lista e não lê matrícula nem edital nesta versão.

## 7. Experiência

### 7.1 Busca

- **Computador:** filtros em chips no topo, mapa e lista lado a lado.
- **Celular:** lista como padrão, com botão flutuante "Mapa".
- **Card:** preço, desconto, modalidade, tipo, área, cidade e bairro, selo de novidade ou de queda de preço, quantidade de pontos de atenção, botão de salvar.

### 7.2 Ficha do imóvel

Na ordem:

1. **Resumo em uma frase.** Exemplo: "Apartamento em venda direta, só à vista, em Campo Grande, Rio de Janeiro; 4 pontos de atenção."
2. **Raio-X do Endereço:** mapa, selo de precisão, vista da rua, fatos oficiais.
3. **Radar do Prédio.**
4. **Relógio da Caixa:** gráfico de preço, preço de saída, tempo de espera, campo de preço-alvo.
5. **Custo total estimado.**
6. **Pontos de atenção e "o que fazer agora".**
7. **Dados do anúncio** e botão "Ver na Caixa".
8. **Aviso** de conteúdo automatizado e sem vínculo com a Caixa.

### 7.3 Demonstração de 2 minutos

O mesmo imóvel no agregador e no Imob:

1. No agregador: preço, desconto de 60%, mapa aproximado.
2. No Imob: o ponto "confirmado no número pelo IBGE" e a vista da rua.
3. O fato oficial: "dentro de setor de risco alto de deslizamento, mapeado em [ano]".
4. O Radar: "6 imóveis da Caixa neste mesmo endereço; 2 voltaram à lista".
5. O Relógio: "imóveis parecidos saíram com desconto entre X% e Y%".
6. O custo total, com a comissão e as dívidas que o anúncio não soma.
7. "Nada disso está no agregador. Tudo tem fonte e data."

## 8. Requisitos funcionais

| ID | Módulo | Requisito |
| --- | --- | --- |
| RF01 | Coleta | Baixar todo dia a lista das 27 UFs, validar, guardar o arquivo bruto e registrar imóveis novos, alterados e removidos |
| RF02 | Coleta | Parar e alertar diante de bloqueio, CAPTCHA ou mudança de formato, sem contornar |
| RF03 | Coleta | Rodar o teste de viabilidade de 7 dias no servidor candidato |
| RF04 | Local | Localizar cada imóvel no cadastro de endereços do IBGE e registrar a precisão, o setor censitário e a contagem de endereços no número |
| RF05 | Local | Marcar "endereço não localizado" quando o cadastro não confirmar a rua |
| RF06 | Busca | Filtros da seção 5, ordenação e paginação |
| RF07 | Busca | Mapa com agrupamento, sincronizado com filtros e lista, com "buscar nesta área" |
| RF08 | Busca | Busca de cidade e bairro tolerante a erro de digitação e a falta de acento |
| RF09 | Raio-X | Vista da rua embutida com a data da imagem, só quando a precisão permitir |
| RF10 | Raio-X | Cruzar o ponto com os setores de risco do Serviço Geológico e com a mancha da enchente de 2024, exibindo fonte, ano e link |
| RF11 | Radar | Agrupar imóveis por endereço e exibir a contagem no mesmo número, com a contagem de endereços do IBGE |
| RF12 | Radar | Marcar imóvel que saiu da lista e voltou |
| RF13 | Relógio | Histórico de preço e de modalidade por imóvel; tempo na lista |
| RF14 | Relógio | Preço de saída, tempo de espera e risco de esperar por grupo de imóveis parecidos, com amostra e período, só acima do mínimo de dados |
| RF15 | Relógio | Detectar e listar as ondas de corte de preço |
| RF16 | Relógio | Preço-alvo por imóvel salvo, com aviso quando for atingido |
| RF17 | Ficha | Custo total estimado, com parcelas abertas, origem de cada valor, edição e total em faixa |
| RF18 | Ficha | Pontos de atenção por regra versionada, com fonte e data; resumo em uma frase; "o que fazer agora" |
| RF19 | Conta | Cadastro e login por código de e-mail e por Google. Todo cadastro cria uma organização pessoal |
| RF20 | Conta | Salvar imóvel na organização ativa, com status, preço-alvo e notas com autor |
| RF21 | Alertas | E-mail diário com as mudanças dos imóveis salvos |
| RF22 | Alertas | Busca salva com alerta de imóveis novos |
| RF23 | Compartilhar | Link público da ficha, com prévia, revogável |
| RF24 | Admin | Situação da coleta por UF, falhas com reprocessar, contagens, qualidade da localização |
| RF25 | Medição | Botões "Plano Pro" e "Ler matrícula com IA" que registram o interesse |
| RF26 | Medição | Registrar os eventos da métrica principal |
| RF27 | Imobiliária | Cadastrar imobiliária (organização de equipe) com nome, CRECI opcional, cidade e UF |
| RF28 | Imobiliária | Convidar membros por e-mail com papel (dono, administrador, membro); aceitar convite; remover membro; trocar a organização ativa |
| RF29 | Imobiliária | Imóveis salvos compartilhados entre os membros, com responsável por imóvel e filtro por responsável |
| RF30 | Imobiliária | Isolar os dados entre organizações em todas as rotas, com teste automático |

## 9. Requisitos não funcionais

| Área | Requisito |
| --- | --- |
| Desempenho | Lista com filtros em menos de 300 ms (p95); ficha em menos de 500 ms; mapa fluido no celular com todos os pontos |
| Disponibilidade | O site funciona com a Caixa fora do ar, usando os dados do último dia |
| Coleta | Um único IP fixo, robô identificado com página de contato, intervalo entre requisições, parada ao primeiro bloqueio |
| Confiabilidade | Falha em uma UF não interrompe as demais; toda falha aparece no admin |
| Segurança | HTTPS, sessão segura, limite de requisições, dados de cada organização isolados, backup diário com restauração testada |
| Rastreabilidade | Fonte e data em toda informação exibida; regras versionadas |
| Custo | Uma VPS; nenhum serviço pago por uso |
| Ambientes | Tudo sobe localmente com um comando; a produção usa o mesmo Docker Compose |
| Acessibilidade | Feito primeiro para celular; WCAG 2.1 AA como meta nas telas principais |

## 10. Linguagem

| Não usar | Usar |
| --- | --- |
| Imóvel seguro, sem riscos, aprovado | Nada encontrado nas fontes consultadas em dd/mm |
| Recomendamos, boa oportunidade, compre agora, espere | Imóveis parecidos saíram da lista com... |
| Foi vendido | Saiu da lista |
| Nota, score | Pontos de atenção |
| Bairro perigoso, área ruim | O fato oficial, com fonte e ano |
| Valor de mercado, avaliação do Imob | Comparação com outros imóveis da Caixa |
| Parecer, análise jurídica | Ficha informativa |

**Aviso em toda ficha:** conteúdo produzido por automação a partir de fontes públicas; pode conter erros; vale para as datas indicadas; não é parecer nem recomendação de compra; o Imob não tem vínculo com a Caixa; confirme tudo no anúncio oficial.

## 11. Métricas

**Métrica principal:** fichas avaliadas a fundo por semana. Conta quando o usuário rola a ficha até o custo total, salva o imóvel ou compartilha a ficha.

As metas são hipóteses, a calibrar no beta.

| Objetivo | Métrica | Meta |
| --- | --- | --- |
| Cobertura | UFs atualizadas por dia | 27/27 em pelo menos 95% dos dias |
| Local | Imóveis localizados no número ou na rua | Pelo menos 70% |
| Raio-X | Imóveis com precisão declarada | 100% |
| Relógio | Imóveis ativos com estatística de saída disponível, 90 dias após o início da coleta | Pelo menos 50% |
| Preferência | Prospects que, na demonstração, dizem que usariam junto ou no lugar do agregador | 3 de 5 |
| Jornada | Cadastrados que avaliam a fundo 3 ou mais fichas | Pelo menos 40% |
| Recorrência | Usuários com imóvel salvo ou busca salva ativos na semana | Pelo menos 25% |
| Imobiliárias | Imobiliárias com 2 ou mais membros ativos no beta | Pelo menos 5 |
| Interesse em pagar | Cliques em "Plano Pro" | Pelo menos 3% dos usuários ativos |
| Interesse em IA | Cliques em "Ler matrícula com IA" | Medir; decide a próxima fase |

## 12. Riscos

| Risco | Impacto | Mitigação |
| --- | --- | --- |
| A Caixa bloqueia o download da lista | Alto | Teste de 7 dias antes de escolher o servidor; alerta; o site segue com os dados do último dia |
| Localização errada mostrada como certa | Alto | Precisão sempre visível; área em vez de pino; correção pelo admin |
| Fato de risco desatualizado ou mal cruzado | Alto | Ano do mapeamento e link em cada fato; "sem mapeamento" explícito; só com precisão suficiente |
| O Relógio é lido como recomendação | Alto | "Saiu da lista", amostra e período em toda frase; revisão dos textos por advogado |
| No lançamento, o Relógio ainda tem pouco histórico | Médio | A coleta começa no primeiro dia do projeto; a demonstração se apoia nos outros três diferenciais |
| Contagem do Radar dá falso alarme em condomínio grande | Médio | Mostrar a contagem com o total de endereços; sem juízo |
| Uso comercial de conteúdo da Caixa | Alto | Só fatos, com link e atribuição; sem fotos; nome e domínio sem "Caixa" |
| A biblioteca de localização é uma versão inicial | Médio | Rodar isolada num contêiner; plano B descrito na arquitetura |
| O produto parece igual ao agregador | Médio | Demonstração a prospects no fim da Etapa 3, antes de seguir |

## 13. Stack

| Camada | Escolha |
| --- | --- |
| Backend | Go, um binário com os modos api e worker |
| Banco | PostgreSQL com PostGIS; a fila de tarefas fica no próprio banco |
| Frontend | Vite + React + TypeScript |
| Mapa | MapLibre |
| Localização | geocodebr (Ipea), num contêiner Python à parte |
| Vista da rua | Google Maps Embed, gratuito |
| Infra | Docker Compose numa VPS |

Detalhes em [03-arquitetura.md](03-arquitetura.md).

## 14. Etapas

Estimativa: 11 a 14 semanas para 1 a 2 pessoas com agentes de código. Tarefas e critérios de aceite em [06-etapas-mvp.md](06-etapas-mvp.md).

| Etapa | Entrega | Semanas | Critério para avançar |
| --- | --- | --- | --- |
| 0 | Coletor da lista rodando todo dia; teste de viabilidade; fundação do projeto | 1, mais 7 dias de teste | Arquivos das 27 UFs guardados todo dia; servidor escolhido |
| 1 | Catálogo: imóveis, histórico, eventos, admin de coleta | 1–2 | 7 dias seguidos sem intervenção |
| 2 | Local e busca: localização, mapa, lista, filtros | 2–3 | 70% dos imóveis no número ou na rua |
| 3 | Ficha: Raio-X, Radar, custo total, pontos de atenção | 2–3 | 100% dos imóveis com ficha; **demonstração a 5 prospects** |
| 4 | Contas de pessoa e de imobiliária, imóveis salvos, preço-alvo, alertas, link compartilhável | 3 | **Beta fechado** com 10 a 20 convidados, entre eles 3 imobiliárias |
| 5 | Relógio da Caixa | 1–2 | Estatísticas ligadas onde houver dados |
| 6 | Endurecimento, termos, medição | 1 | **Beta aberto** |

## 15. O que depende de pessoas

| Tarefa | Quando |
| --- | --- |
| Deixar o coletor rodando todo dia | A partir de hoje |
| Escolher o servidor candidato e rodar o teste de 7 dias | Etapa 0 |
| Criar a chave do Google Maps para a vista da rua | Antes da Etapa 3 |
| Levantar ITBI e custas de registro das cidades com mais imóveis | Etapa 3 |
| Demonstrar a ficha a 5 prospects que usam agregador | Fim da Etapa 3 |
| Registrar o domínio e configurar o envio de e-mail | Antes da Etapa 4 |
| Consulta com advogado: textos da ficha, termos, uso dos dados da Caixa | Até a Etapa 6 |

## 16. Em aberto

- [ ] Servidor: depende do teste de viabilidade
- [ ] Nome e domínio definitivos
- [ ] Formato e cobertura reais dos arquivos de setores de risco
- [ ] O que exatamente a contagem de endereços do IBGE representa em prédios
