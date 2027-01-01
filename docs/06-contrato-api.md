# Contrato da API

Base `/api/v1`. Respostas `{"data": ...}`; erros `{"error": {"code", "message"}}`. Exclusões e
logout respondem 204. Escritas exigem `Content-Type: application/json` (quando há corpo) e o
cabeçalho `X-CSRF-Token` com o valor do cookie `om_csrf`. Health: `/healthz`, `/readyz`.
Toda resposta leva `X-Request-ID`; o erro 500 repete o valor em `error.requestId`.

## Paginação

Cadastros, `/work-orders`, `/cash-registers` e `/receivables` aceitam `page` (a partir de 1) e
`pageSize` (1 a 100, padrão 20) e respondem `{"data": [...], "meta": {"page", "pageSize", "total"}}`.
Sem os dois parâmetros vem a lista inteira, só com `total`. Página além do fim vem vazia. Em
`/receivables`, `meta.balanceCents` é o saldo de todas as parcelas do filtro, não só o da página.

## Erros

| HTTP | code |
|---|---|
| 400 | `VALIDATION_ERROR` |
| 401 | `UNAUTHORIZED`, `INVALID_CREDENTIALS` |
| 403 | `FORBIDDEN`, `CSRF_INVALID`, `FEATURE_DISABLED` |
| 404 | `NOT_FOUND` |
| 409 | `CONFLICT`, `CASH_REGISTER_CLOSED`, `CASH_REGISTER_OPEN` |
| 429 | `RATE_LIMITED` |
| 500 | `INTERNAL_ERROR` |

## Autenticação

- `POST /auth/login` `{email, password}`
- `GET /auth/me`, `POST /auth/logout`
- `POST /auth/password` — `{currentPassword, newPassword}`, qualquer perfil. 204; encerra as outras sessões
  do usuário. Senha atual errada responde 400 e, após 5 erros em 5 minutos, 429

Senha nova tem no mínimo 12 caracteres, em qualquer rota.

Login e `me` devolvem `{id, name, email, role, company, features}`; `features` é `{chave: bool}`, nulo fora de uma empresa, com as
chaves `approval_link`, `inspection`, `whatsapp` e `receivables`; `company` é `null` no `platform_admin`. Dentro de uma
empresa pelo acesso de suporte, vêm `role: owner` e `impersonating: true`.

- `POST /auth/leave-company` — encerra o acesso de suporte e devolve a conta de `platform_admin`

## Empresas (platform_admin)

- `GET /companies` — cada empresa com `ownerEmail`, `users` e `lastAccessAt`
- `POST /companies` — `{name, document, phone, address, ownerName, ownerEmail, ownerPassword}`
- `PUT /companies/{id}` — `{name, document, phone, address, active}`
- `POST /companies/{id}/reset-password` — `{email, password}` (somente e-mail de um owner)
- `POST /companies/{id}/access` — entra na empresa ativa como `owner`, por até 2 horas; troca a sessão (ADR 0009)
- `PUT /companies/{id}/features` — `{features: {chave: true ou false}}`: troca as exceções da empresa; a que faltar segue a
  geral. `GET /companies` as devolve em `featureOverrides`
- `GET /features` — chaves gerais: `[{key, name, description, enabled}]` (ADR 0013)
- `PUT /features/{key}` — `{enabled}`

As demais rotas abaixo exigem `owner` ou `operator` e enxergam apenas a própria empresa;
registro de outra empresa responde 404.

## Cadastros

`GET|POST /<recurso>`, `GET|PUT|DELETE /<recurso>/{id}`.

| Recurso | Corpo | Filtros |
|---|---|---|
| `clients` | name, document, phone, whatsapp, email, address | q, withWorkOrders |
| `vehicles` | clientId, plate, model, brand, year, color, mileage | clientId, q, inShop |
| `product-groups` | name, parentId, prefix | q |
| `products` | groupId, code, description, stockQty, minStockQty, costCents, salePriceCents | q, groupId, lowStock |
| `services` | description, priceCents | q |

`stockQty` só é aceito no `POST` (estoque inicial); no `PUT` responde 400. Depois da criação, use:

Grupos: `prefix` tem de 2 a 5 letras ou números; `parentId` vazio é grupo principal, preenchido é subgrupo
(só dois níveis). A resposta traz `code` (`FIL` ou `FIL-OLE`), único. Com peças ou subgrupos, só o nome muda
e a exclusão responde 409.

Produtos: `groupId` é obrigatório. A resposta traz `sku`, o código interno (`FIL-OLE-0001`), gerado pelo
servidor e refeito só na troca de grupo; não é aceito no corpo. O filtro `groupId` inclui os subgrupos. Ver
[ADR 0007](adr/0007-codigo-interno-e-grupos.md).

Em `products`, `product-groups` e `services`, `q` exige todas as palavras, em qualquer ordem e sem
diferenciar acentos. Em `products`, procura em descrição, SKU e código.

`GET /catalog-items?q=` — itens para a OS: até 10 peças e 10 serviços, mais as peças de SKU ou código igual a
`q`, que vêm primeiro. Cada um traz `{type, refId, sku, code, description, unitPriceCents, stockQty?}`.

`GET|POST /products/{id}/stock-movements` — `{type: entrada|saida, quantity, reason}`.

## Ordens de serviço

- `GET /work-orders` — status, type, clientName, plate, from, to (AAAA-MM-DD; fechamento quando
  `status=entregue` ou `status=cancelado`, abertura nos demais), stale
- `POST /work-orders`, `PUT /work-orders/{id}` —
  `{clientId, vehicleId, type, mileage, notes, validUntil?, items:[{type, refId, quantity, unitPriceCents?}]}`.
  Cria sempre como `aberto`. OS finalizada não é editável.
- `GET /work-orders/{id}` — itens de peça trazem `sku` e `costCents` (custo unitário), definidos pelo servidor
- `PATCH /work-orders/{id}/status` — `{status, paymentMethod?, payments?, installments?}`. Na entrega,
  `payments:[{amountCents, paymentMethod}]` e `installments:[{dueDate, amountCents}]` devem somar o saldo;
  sem os dois, o saldo é recebido por inteiro em `paymentMethod`
- `POST /work-orders/{id}/payments` — `{amountCents, paymentMethod}`, sinal antes da entrega
- `POST /work-orders/{id}/refunds` — mesmo corpo, devolução em OS não entregue
- `POST /work-orders/{id}/approve` — `{approvedItems:[posição], updatedAt, note?}`. Vira OS de serviço com
  os itens aceitos. 409 se vencido, já respondido ou alterado depois de `updatedAt`.
- `POST /work-orders/{id}/refuse` — `{note?}`. Encerra como `cancelado`.
- `POST /work-orders/{id}/approval-link` — `{updatedAt}`. 201 com `{token, workOrder}`; o token só vem aqui. 409 se o
  orçamento não estiver pendente, mudou, venceu ou não tem validade
- `DELETE /work-orders/{id}/approval-link` — cancela todos os links e devolve a OS
- `GET /work-orders/{id}/messages/{kind}` — prévia da mensagem (`orcamento` ou `veiculo_pronto`):
  `{kind, channel, to, text, url?, updatedAt}`. `url` só vem no canal `link`. 409 se a OS não estiver pendente e dentro da
  validade (`orcamento`) ou `pronto` (`veiculo_pronto`), ou se o cliente não tiver número válido
- `POST /work-orders/{id}/messages/{kind}` — `{updatedAt}` da prévia. No canal `link`, só registra a abertura; no
  `automatico`, envia. 409 se a OS mudou, se o envio foi feito há menos de um minuto ou se o provedor não confirmou
- `DELETE /work-orders/{id}` (owner)

`validUntil` (AAAA-MM-DD) vale para orçamento; sem ele, 10 dias. A resposta traz `expired`, `decision` e
`refusedItems`. Orçamento pendente só aceita o status `cancelado`, e a edição não muda seu tipo.

A OS traz `paidCents`, `balanceCents` e `uncoveredCents` (saldo fora das parcelas); o detalhe inclui
`payments` e `receivables`.

Com link gerado, a OS traz `approvalLink: {createdAt, orderUpdatedAt}`; ele vale enquanto `orderUpdatedAt` for igual ao
`updatedAt` da OS. `decision.online` indica resposta dada pelo link.

### Orçamento pelo link do cliente

Sem login nem CSRF: o token vai no cabeçalho `X-Budget-Token`. Link inválido ou cancelado responde 404; excesso de acessos, 429.
Ver [ADR 0012](adr/0012-aprovacao-online.md).

- `GET /public/budget` — `{state, number, companyName, companyPhone}`. Em `pendente`, também `vehicleName`, `vehiclePlate`,
  `validUntil`, `items:[{type, description, quantity, unitPriceCents, totalCents}]`, `totalCents` e `updatedAt`; em
  `respondido`, `result` e `answeredAt`. Outros estados: `vencido`, `alterado`, `encerrado`
- `POST /public/budget/approve` — `{approvedItems:[posição], updatedAt, note?}`
- `POST /public/budget/refuse` — `{updatedAt, note?}`

As duas devolvem o mesmo corpo do `GET`. 409 se já respondido, vencido, encerrado ou alterado depois de `updatedAt`.

### Vistoria de entrada

As escritas devolvem a OS, com `inspection`: `{fuel, items, belongings, notes, photos:[{id, item, createdAt}], updatedAt}`,
ausente enquanto não houver vistoria. Em OS entregue ou cancelada respondem 409.

- `PUT /work-orders/{id}/inspection` — `{fuel?, items:[{code, state, note?}], belongings?, notes?, updatedAt}`. Substitui o
  checklist e mantém as fotos. `updatedAt` é o `inspection.updatedAt` recebido, ou `null` na primeira vez; 409 se mudou
- `POST /work-orders/{id}/inspection/photos?item=` — a imagem no corpo, com `Content-Type: image/jpeg`; até 500 KB e
  1600 × 1600 pixels. `item` é opcional. 201, ou 409 com 12 fotos
- `GET /work-orders/{id}/inspection/photos/{photoId}` — a imagem (`image/jpeg`)
- `DELETE /work-orders/{id}/inspection/photos/{photoId}`

`fuel`: `reserva`, `um_quarto`, `meio`, `tres_quartos`, `cheio`. `state`: `ok`, `avaria`, `ausente`. `code`: `lataria`,
`para_choques`, `vidros`, `farois`, `pneus`, `painel`, `interior`, `som`, `estepe`, `macaco`, `triangulo`, `documento`.

## Contas a receber

- `GET /receivables` — status (`pendente`, `aberta`, `vencida`, `paga`), clientName. Cada parcela traz
  `receivedCents`, `balanceCents` e `status`
- `POST /receivables/{id}/payments` — `{amountCents, paymentMethod}`; aceita valor parcial
- `PUT /receivables/{id}` — `{dueDate}`
- `PUT /company/card-fees` — `{creditBps, debitBps}` (owner)

## Logo da empresa

- `GET /company/logo` — a imagem (`image/png`), ou 404 sem logo
- `PUT /company/logo` — a imagem no corpo, com `Content-Type: image/png`; até 1 MB e 1000 × 1000 pixels (owner)
- `DELETE /company/logo` (owner)

As escritas devolvem a empresa. `company.logoId` muda a cada envio e fica vazio sem logo.

## Caixa

- `GET /cash-registers` (fechados), `GET /cash-registers/current` (`null` se fechado), `GET /cash-registers/{id}`
  — detalhe: `{register, movements, summary:{entriesCents, exitsCents, balanceCents, drawerCents,
  byMethod:[{paymentMethod, entriesCents, exitsCents, balanceCents}]}}`. `drawerCents` = saldo inicial + dinheiro
- `POST /cash-registers/open` `{openingBalanceCents}`
- `POST /cash-registers/{id}/close` `{countedCashCents}` (obrigatório) — grava `expectedCashCents`,
  `countedCashCents` e `differenceCents`; `closingBalanceCents` continua somando todas as formas
- `DELETE /cash-registers/{id}?confirm=EXCLUIR` (owner)
- `POST /cash-registers/{id}/movements` — `{type, category, description, amountCents, paymentMethod}`
- `PUT|DELETE /cash-movements/{id}` (owner, caixa aberto). Pagamento de OS não aceita `PUT`;
  o `DELETE` leva a taxa de cartão junto
- `GET /cash-registers/pending-work-orders` — OS entregues com `uncoveredCents` maior que zero
- `POST /cash-registers/{id}/work-orders` — `{workOrderIds, paymentMethod}`, recebe o `uncoveredCents`

## Dashboard e administração

- `GET /dashboard/summary` — faturamento e despesas ignoram as categorias Aporte e Retirada;
  `pendingBudgets` conta os orçamentos pendentes, que não entram em `openWorkOrders`;
  `cancelledWorkOrders` conta só as canceladas no mês atual, pela data de fechamento;
  `resultMonthCents` é o faturamento menos as despesas do mês
- `GET /dashboard/charts` (owner) — dados dos gráficos do painel: `{today, receivablesByDue, months, previousPeriod, deliveredMix}`.
  `receivablesByDue` soma o saldo das parcelas em aberto por vencimento, no fuso da operação:
  `overdueCents` (até ontem), `next7DaysCents` (de hoje a 7 dias à frente), `days8To30Cents`,
  `after30DaysCents` (31 dias ou mais) e `totalCents`, igual a `receivableCents` do resumo.
  `months` traz os últimos 6 meses, contando o atual (`{month, revenueCents, expensesCents}`),
  com o mesmo critério do resumo; `previousPeriod` (`{from, to, revenueCents}`) é o faturamento do
  mês anterior até o mesmo dia; `deliveredMix` (`{partsCents, servicesCents}`) soma os itens das OS
  entregues no mês, inclusive o que ainda não foi pago
- `GET|POST /users`, `PUT /users/{id}` — `{name, email, password, role, active}` (owner; e-mail não muda)
- `GET /audit-logs?entity=` — últimos 500 (owner)
