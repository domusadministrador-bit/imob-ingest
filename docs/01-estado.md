# Estado do projeto

**Atualize este arquivo ao fim de cada sessão de trabalho.** Ele é a memória do projeto: qualquer pessoa ou IA que chegar começa por aqui.

Última atualização: 10/11/2026

## Onde estamos

| Etapa | Entrega | Status |
| --- | --- | --- |
| 0 | Coletor, viabilidade, fundação | **Em andamento** |
| 1 | Catálogo | Não iniciada |
| 2 | Local e busca | Não iniciada |
| 3 | Ficha | Não iniciada |
| 4 | Conta, salvos, alertas, compartilhamento | Não iniciada |
| 5 | Relógio da Caixa | Não iniciada |
| 6 | Endurecimento e beta aberto | Não iniciada |

## O que existe

- Documentação do MVP em `docs/`.
- `cmd/coletor` e `internal/caixa`: coletor da lista da Caixa, com testes passando (`go test ./...`).
  - Testado com uma amostra real da lista e contra um servidor local.
  - **Ainda não executado contra o site da Caixa.**

## Próximo passo

1. **(humana, urgente)** Rodar o coletor pela primeira vez e agendar a execução diária:

   ```
   go run ./cmd/coletor -contato SEU_EMAIL
   ```

   Conferir se apareceram 27 pastas em `dados/bruto/`. Anotar aqui a data da primeira coleta. Cada dia sem coleta é histórico perdido para o Relógio da Caixa.

2. Tarefas 2 a 9 da Etapa 0 em [06-etapas-mvp.md](06-etapas-mvp.md).

## Registro

| Data | O que aconteceu |
| --- | --- |
| 10/11/2026 | Documentação do MVP e coletor mínimo criados. Primeira coleta real: pendente |

## Decisões

| Data | Decisão | Motivo |
| --- | --- | --- |
| 10/10/2026 | Só Caixa, todas as UFs | Lista pública única; profundidade em vez de amplitude |
| 09/11/2026 | Go no backend, Vite no front | Preferência dos fundadores |
| 09/11/2026 | Público: quem compra sozinho | Decisão dos fundadores |
| 10/11/2026 | A plataforma só informa. Não vende, não intermedeia | Decisão dos fundadores |
| 10/11/2026 | MVP com quatro diferenciais: Raio-X do Endereço, Radar do Prédio, Relógio da Caixa, custo real e pontos de atenção | Não foram encontrados em concorrentes; saem de dados públicos; custo perto de zero |
| 10/11/2026 | MVP sem IA e sem leitura de matrícula ou edital | Leitura por IA já existe em vários concorrentes; a matrícula não pode ser coletada em volume. Um botão mede o interesse |
| 10/11/2026 | Localização com o cadastro de endereços do IBGE; Google só para a vista da rua | Gratuito e guardável; os termos do Google proíbem guardar coordenadas e exibi-las em outro mapa |
| 10/11/2026 | Fatos de risco só de fonte oficial, com ano e link; sem dado de criminalidade nem classificação de favela | Risco de estigma e de erro; sites dos EUA retiraram dados parecidos |
| 10/11/2026 | Conta individual, sem organizações | Só o que o MVP precisa |

## A verificar

Não trate estes pontos como fato. Quando verificar, mova para o Registro com o resultado.

| Ponto | Quando | Como |
| --- | --- | --- |
| O coletor baixa as 27 UFs a partir da rede da equipe? | Agora | Primeira execução |
| O IP do servidor baixa a lista todos os dias? | Etapa 0 | Teste de 7 dias |
| Versão estável atual de cada dependência | Ao instalar | Consultar a fonte oficial; anotar abaixo |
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

Preencher ao instalar.

| Dependência | Versão | Data |
| --- | --- | --- |
| Go | | |
| PostgreSQL / PostGIS | | |
| River | | |
| huma | | |
| Vite / React | | |
| MapLibre GL JS | | |
| geocodebr | | |

## Tarefas humanas

| # | Tarefa | Quando | Feito |
| --- | --- | --- | --- |
| H1 | Rodar o coletor e agendar a execução diária | Agora | [ ] |
| H2 | Escolher o servidor candidato e rodar o teste de 7 dias | Etapa 0 | [ ] |
| H3 | Criar a chave do Google Maps | Antes da Etapa 3 | [ ] |
| H4 | Levantar ITBI e custas das cidades com mais imóveis | Etapa 3 | [ ] |
| H5 | Demonstrar a ficha a 5 prospects | Fim da Etapa 3 | [ ] |
| H6 | Registrar o domínio; configurar o envio de e-mail | Antes da Etapa 4 | [ ] |
| H7 | Consulta com advogado: textos da ficha, termos, uso dos dados da Caixa | Até a Etapa 6 | [ ] |
| H8 | Escolher nome e domínio sem "Caixa" | Antes do beta aberto | [ ] |
