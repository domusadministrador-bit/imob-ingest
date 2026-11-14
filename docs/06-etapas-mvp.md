# Etapas do MVP

10/11/2026

Plano de execução. Trabalhe na ordem. Uma etapa só começa quando a anterior passou nos critérios de aceite. O andamento fica registrado em [01-estado.md](01-estado.md).

**Divisão (14/11/2026):** este repositório é o serviço de dados (coleta, processamento e API de leitura). Telas, contas, salvos, avisos e compartilhamento são do app, em outro projeto. Nas etapas abaixo, as tarefas marcadas **(app)** não são deste repositório; ficam aqui só como referência do produto.

| Etapa | Entrega | Estimativa |
| --- | --- | --- |
| 0 | Coletor rodando todo dia; teste de viabilidade; fundação | 1 semana + 7 dias de teste |
| 1 | Catálogo: imóveis, histórico, eventos, admin de coleta | 1–2 semanas |
| 2 | Local e busca | 2–3 semanas |
| 3 | Ficha: Raio-X, Radar, custo total, pontos de atenção | 2–3 semanas |
| 4 | Contas de pessoa e de imobiliária, imóveis salvos, preço-alvo, alertas, link compartilhável | 3 semanas |
| 5 | Relógio da Caixa | 1–2 semanas |
| 6 | Endurecimento, termos, medição | 1 semana |

Total estimado: 11 a 14 semanas para 1 a 2 pessoas com agentes de código.

**Marcos:** fim da Etapa 3 = demonstração a prospects. Fim da Etapa 4 = beta fechado. Fim da Etapa 6 = beta aberto.

---

## Etapa 0 — Coletor, viabilidade e fundação

**Objetivo:** guardar a lista da Caixa todos os dias a partir de já, saber de onde dá para coletar e ter o esqueleto do projeto.

### Já feito

- `cmd/coletor` e `internal/caixa`: baixam a lista de cada UF em sequência, validam, guardam o arquivo bruto com hash em `dados/bruto/` e registram cada tentativa em `dados/bruto/coletas.jsonl`. Param ao primeiro sinal de bloqueio e ficam suspensos por 24 horas. Testes automatizados passando.
- **Ainda não foi executado contra o site da Caixa.** A primeira execução real é uma tarefa humana.

### Tarefas

1. **(humana)** Rodar `go run ./cmd/coletor -contato SEU_EMAIL` uma vez, conferir os 27 arquivos e agendar a execução diária num computador da equipe (cron ou equivalente). Registrar em `01-estado.md` a data da primeira coleta.
2. Repositório git com `.gitignore` (já existe) e integração contínua: `gofmt`, `go vet`, `go test`.
3. `deploy/compose.yaml` com `db` (Postgres + PostGIS), `api`, `worker` e `mailpit`. `.env.example` completo.
4. `cmd/app` com os subcomandos `api`, `worker`, `probe`. Migrações pelo golang-migrate (Makefile e serviço `migrate` do Compose). Configuração por ambiente, `slog` em JSON, `/healthz` e `/readyz`.
5. Primeira migração: extensões `postgis`, `pg_trgm`, `unaccent`; função imutável que embrulha `unaccent`; tabelas `collection_runs`, `source_files`, `probe_requests`.
6. River configurado com uma tarefa de exemplo.
7. ~~SPA Vite mínima~~ **(app)**: feita aqui e removida em 14/11/2026; a interface é do app.
8. `app probe` conforme a seção 5 de `04-dados-caixa.md`, reaproveitando `internal/caixa`.
9. Página estática `/robo`, explicando o robô e o contato.
10. **(humana)** Escolher o servidor candidato e rodar o teste de 7 dias nele.

### Critérios de aceite

- Há arquivos das 27 UFs guardados em pelo menos 5 dias diferentes.
- `docker compose up` num computador limpo sobe tudo e `/api/v1/health` responde.
- O relatório do teste de viabilidade está em `01-estado.md`, com a decisão sobre o servidor.

---

## Etapa 1 — Catálogo

**Objetivo:** a lista vira banco de dados, com histórico e eventos corretos, inclusive dos dias já coletados.

### Tarefas

1. Migração: `listings`, `listing_history`, `listing_events`.
2. Leitor da lista (`ParseList`) no domínio de `internal/catalog`, o único que o usa: Windows-1252, cabeçalho por nome, ID a partir do link, números, descrição → tipo, áreas, quartos, vagas. Testar com `internal/caixa/testdata/`.
3. Comparação entre dias (`internal/catalog`), conforme a seção 4 de `04-dados-caixa.md`. Gravação em lotes de 500.
4. Proteções: carga inicial sem evento `new`; arquivo com menos de 50% das linhas não remove ninguém; `missing` antes de `removed`.
5. **Importador do histórico:** comando que lê `dados/bruto/` em ordem de data e aplica a comparação dia a dia. É assim que os arquivos guardados desde a Etapa 0 entram no banco.
6. Tarefa diária `collect_daily` no worker (e `collect_uf` para o reprocessar do admin), substituindo o agendamento manual do coletor. Um laço só, como o do probe: 10 s entre UFs, no máximo 2 tentativas por UF por dia, parada no primeiro bloqueio; cada arquivo novo é aplicado logo depois de guardado. O disjuntor passa a valer para o worker. Desligada por padrão (`COLLECT_ENABLED`).
7. Tabela de municípios do IBGE carregada por migração (`000003_cities`, gerada da API de localidades); `city_ibge` preenchido por nome normalizado e UF. No DF, todo imóvel recebe o código de Brasília (a lista usa regiões administrativas).
8. Admin, protegido por senha de ambiente: situação da coleta por UF, falhas com reprocessar, contagens por modalidade.
9. E-mail à equipe quando uma UF falha dois dias seguidos ou quando há bloqueio.

### Critérios de aceite

- Sete dias seguidos de coleta das 27 UFs sem intervenção manual.
- O total de imóveis ativos confere com a soma das listas do dia (diferença de até 2%).
- Teste automatizado para cada linha da tabela de comparação, incluindo carga inicial, arquivo truncado e reaparecimento.
- Reprocessar o mesmo arquivo não cria eventos duplicados.
- Importar o histórico e coletar ao vivo produzem o mesmo estado.

---

## Etapa 2 — Local e busca

**Objetivo:** todo imóvel tem um lugar no mapa com precisão declarada, e dá para achá-lo.

### Tarefas

1. Normalização de endereço em Go (`internal/geo`): abreviações, separação de lote, quadra, bloco e apartamento, "S/N".
2. Contêiner `workers-py/geocode` com `geocodebr`: lê `geocode_jobs`, grava o resultado completo. Sem HTTP.
3. `geocode_enqueue` e `geocode_apply` (feitos numa tarefa só, `geo_sync`): precisão, raio, endereço encontrado, setor censitário, contagem de endereços. Sem resultado: centro do município e `geo_found = false`.
4. **Verificar e registrar em `01-estado.md`:** o significado de `contagem_cnefe` em prédios; a taxa de acerto por nível de precisão e por UF; memória e tempo do lote.
5. Tela de qualidade da localização no admin.
6. `building_key` calculado para todo imóvel com número.
7. `GET /listings` com filtros, ordenação (mais recente, menor preço, maior desconto) e paginação por cursor.
8. ~~`GET /listings/map`: GeoJSON enxuto~~ *(substituído em 14/11/2026 por tiles vetoriais do PostGIS, `GET /tiles/listings/{z}/{x}/{y}`: o GeoJSON com a base real tinha 6,6 MB.)*
9. `GET /places?q=`: cidades e bairros por trigramas sobre texto sem acento. Testes obrigatórios: "sao joze" encontra São José; "santa maria" devolve as opções de RS e DF.
10. **(app)** SPA: busca com chips de filtro, lista e mapa sincronizados, estado na URL, agrupamento de pontos, "buscar nesta área", área aproximada como círculo. Celular: lista com botão flutuante de mapa.
11. Card do imóvel e rodapé com a data da lista e a atribuição à Caixa.

### Critérios de aceite

- Pelo menos 70% dos imóveis com precisão `number`, `number_approx` ou `street`. Se ficar abaixo, registrar o número real, ajustar a meta do PRD e seguir.
- Nenhum imóvel com precisão `district` ou pior aparece como pino exato.
- `GET /listings` com filtros em menos de 300 ms (p95) com a base completa.
- Copiar a URL e abrir em outra aba reproduz filtros, posição do mapa e ordenação.

---

## Etapa 3 — Ficha

**Objetivo:** todo imóvel tem a ficha que vende o produto: Raio-X, Radar, custo total e pontos de atenção.

### Tarefas

1. Migração: `layers`, `layer_areas`, `layer_coverage`, `listing_layers`, `buildings`, `area_stats`, `sheets`, `findings`.
2. **Verificar primeiro, e registrar em `01-estado.md`:** como baixar a setorização de risco do Serviço Geológico em lote, o formato, os campos de tipo, grau e ano, e a lista de municípios mapeados; a licença dos arquivos da mancha de 2024.
3. Carga das camadas (`internal/layers`) por um comando `app layers load`, e a tarefa `layers_cross` com as regras por precisão.
4. Radar do Prédio (`internal/building`): tarefa `buildings_build`.
5. Motor de regras (`internal/sheet`): carrega `/rules/rules.yaml`, avalia, grava `findings`. A versão das regras fica na ficha.
6. Textos-modelo em `/rules/texts.yaml`, todos marcados `rascunho`, escritos no vocabulário permitido.
7. Todas as regras das seções 3.1 a 3.5 de `05-ficha.md`.
8. `area_stats` e as regras `PRICE-M2-*`.
9. Custo total: fórmula, origem de cada parcela, total em faixa, `/rules/itbi.yaml` e `/rules/registry_fees.yaml` com os valores padrão.
10. Resumo em uma frase e "o que fazer agora".
11. `sheet_build`, disparada após comparação, localização, camadas ou mudança de regras. Reconstruir a base inteira precisa caber em poucos minutos.
12. `GET /listings/{id}`, `/history` e `/sheet`.
13. **(app)** SPA: ficha na ordem do PRD. Vista da rua embutida, com a data da imagem consultada no navegador; sem chave, só o link.
14. Cards da busca com a contagem de pontos de atenção; filtro por pontos de atenção.
15. Teste que varre os textos em busca dos termos proibidos da seção 6.2 de `05-ficha.md`.
16. **(humana)** Criar a chave do Google Maps, restrita ao domínio. Levantar ITBI e custas das cidades com mais imóveis.
17. **(humana)** Demonstrar a ficha a 5 prospects que usam agregador. Registrar o resultado em `01-estado.md`.

### Critérios de aceite

- 100% dos imóveis ativos têm ficha.
- Teste automatizado por regra, com um caso que dispara e um que não dispara.
- Cada ponto de atenção exibe fonte e data.
- Imóvel em município sem mapeamento mostra "sem mapeamento", e não ausência de risco.
- O teste de termos proibidos passa.
- 3 de 5 prospects dizem que usariam a ficha junto ou no lugar do agregador. Se não, parar e rever os diferenciais antes da Etapa 4.

---

## Etapa 4 — Contas, salvos, alertas, compartilhamento **(app)**

Etapa inteira do app, em outro projeto (TypeScript, Better Auth, banco `imob_app`). Deste serviço, ela só precisa da API: `GET /listings/{id}`, consulta por lista de IDs e o feed `GET /events?since=` para os avisos. As personas mudaram (14/11/2026): pessoa que compra para si e investidor que compra para clientes, com os imóveis de cada cliente separados; o app detalha isso.

**Objetivo:** os dois tipos de cliente (pessoa e imobiliária) criam conta, acompanham imóveis e voltam por causa dos avisos.

O tenant é a organização. Todo cadastro cria uma organização pessoal de um membro. Uma imobiliária é uma organização de equipe. Não há dois modelos de dados.

Uma primeira versão de login por código e imóveis salvos chegou a ser feita aqui (11/11/2026) e foi removida em 14/11/2026, quando o app passou para outro projeto.

### Tarefas

1. Migração: `users`, `login_codes`, `sessions`, `orgs`, `memberships`, `invites`, `saved_listings`, `saved_notes`, `saved_searches`, `notifications`, `share_links`, `intents`, `events`. Toda tabela de organização tem `org_id`.
2. Login por código de 6 dígitos (15 minutos, uso único, hash no banco, limite de tentativas) e por Google. O primeiro login cria a organização pessoal.
   - Cadastro de imobiliária (`internal/orgs`): nome, CRECI opcional, cidade e UF. Quem cria vira dono.
   - Convites por e-mail com papel, validade de 7 dias, token de uso único. Aceitar convite, remover membro, trocar a organização ativa.
   - Papéis: dono (tudo, inclusive excluir a organização), administrador (membros e convites), membro (imóveis salvos, notas, buscas).
3. Sessão com a organização ativa. Tipo `OrgScope` obrigatório nos pacotes de organização. Row Level Security nas tabelas de organização.
4. **Teste de isolamento** percorrendo todas as rotas registradas: membro da organização A contra recursos da B; e membro comum contra ações de administrador.
5. Imóveis salvos da organização: status, preço-alvo, responsável, notas com autor, parcelas de custo editadas. Filtro por responsável.
6. `notify_changes`: preço caiu, chegou ao preço-alvo, mudou de modalidade, saiu da lista, voltou.
7. Buscas salvas e `saved_search_run`.
8. `daily_digest`: um e-mail por usuário por dia. Quedas em massa viram uma linha só. Link de descadastro em todo e-mail.
9. Link compartilhável: criação, revogação, página `/s/{token}` em HTML com prévia.
10. Admin atrás de `is_staff`.
11. Eventos da métrica principal.
12. SPA: entrar, escolha "sou comprador ou corretor autônomo" ou "sou imobiliária", cadastro da imobiliária, membros e convites, troca de organização no menu, salvos, buscas salvas, avisos, preferências de e-mail.
13. **(humana)** Registrar o domínio; configurar SPF, DKIM e DMARC.

### Critérios de aceite

- O teste de isolamento cobre 100% das rotas de organização.
- Um convidado aceita o convite, vê os imóveis salvos da imobiliária e não vê os da conta pessoal de quem convidou.
- Um membro removido perde o acesso na hora; o que ele criou continua na organização.
- Pedir código para e-mail inexistente responde igual a e-mail existente.
- O link compartilhado abre sem login e mostra prévia no WhatsApp.
- Um usuário de teste com 3 imóveis salvos recebe um único e-mail depois de uma mudança de preço.
- **Beta fechado** com 10 a 20 convidados, entre eles 3 imobiliárias.

---

## Etapa 5 — Relógio da Caixa

**Objetivo:** transformar o histórico acumulado em preço de saída, tempo de espera e risco de esperar.

### Tarefas

1. Migração: `cohort_stats`, `price_waves`.
2. `internal/clock`: preço de saída, sobrevivência de Kaplan-Meier com censura, risco de esperar por faixa de desconto, ondas de corte, caminho do imóvel. Definições na seção 5 de `05-ficha.md`.
3. Testes com dados sintéticos de resultado conhecido, incluindo: imóveis da carga inicial fora do tempo de espera; imóvel que volta à lista; grupo abaixo do mínimo.
4. Tarefa `clock_build` diária.
5. `GET /listings/{id}/clock` e `GET /price-waves`.
6. **(app)** SPA: bloco do Relógio na ficha, com o estado "coletando desde dd/mm" quando faltam dados.
7. Textos do Relógio em `/rules/texts.yaml`, no vocabulário permitido.

### Critérios de aceite

- Nenhuma estatística aparece para grupo com menos de 30 saídas ou UF com menos de 60 dias de coleta.
- Toda frase do Relógio traz amostra e período.
- O texto nunca usa "vendido", "compre" ou "espere" (coberto pelo teste de termos).
- Os resultados dos testes sintéticos batem com os valores calculados à mão.

---

## Etapa 6 — Endurecimento e beta aberto

### Tarefas

1. Termos de uso, política de privacidade e avisos, a partir dos textos revisados pelo advogado.
2. Textos-modelo saem de `rascunho` depois da revisão.
3. Limite de requisições por IP nas rotas públicas; paginação limitada.
4. `backup` diário (banco e `dados/bruto/`) e `restore_check` semanal.
5. Sentry no Go (a SPA é do app); alertas de coleta e de fila parada.
6. Botões "Plano Pro" e "Ler matrícula com IA", registrando em `intents`.
7. Exclusão de conta pelo admin.
8. Landing page estática com a proposta de valor e uma ficha de exemplo.
9. Revisão de acessibilidade da busca e da ficha.
10. `docs/operacao.md`: o que fazer quando a coleta falha, quando há bloqueio, como restaurar o backup.
11. **(humana)** Consulta com advogado concluída; nome e domínio sem "Caixa".

### Critérios de aceite

- Restauração de backup testada de ponta a ponta.
- Uma pessoa de fora consegue achar um imóvel, entender a ficha e salvar com preço-alvo sem ajuda. Testar com 3 pessoas.
- **Beta aberto.**
