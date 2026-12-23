# Contrato da API

Base `/api/v1`. Respostas `{"data": ...}`; erros `{"error": {"code", "message"}}`. Exclusões e
logout respondem 204. Escritas exigem `Content-Type: application/json` (quando há corpo) e o
cabeçalho `X-CSRF-Token` com o valor do cookie `om_csrf`. Health: `/healthz`, `/readyz`.

## Erros

| HTTP | code |
|---|---|
| 400 | `VALIDATION_ERROR` |
| 401 | `UNAUTHORIZED`, `INVALID_CREDENTIALS` |
| 403 | `FORBIDDEN`, `CSRF_INVALID` |
| 404 | `NOT_FOUND` |
| 409 | `CONFLICT`, `CASH_REGISTER_CLOSED`, `CASH_REGISTER_OPEN` |
| 429 | `RATE_LIMITED` |

## Autenticação

- `POST /auth/login` `{email, password}`
- `GET /auth/me`, `POST /auth/logout`

Login e `me` devolvem `{id, name, email, role, company}`; `company` é `null` no `platform_admin`.

## Empresas (platform_admin)

- `GET /companies`
- `POST /companies` — `{name, document, phone, address, ownerName, ownerEmail, ownerPassword}`
- `PUT /companies/{id}` — `{name, document, phone, address, active}`
- `POST /companies/{id}/reset-password` — `{email, password}` (somente e-mail de um owner)

As demais rotas abaixo exigem `owner` ou `operator` e enxergam apenas a própria empresa;
registro de outra empresa responde 404.

## Cadastros

`GET|POST /<recurso>`, `GET|PUT|DELETE /<recurso>/{id}`.

| Recurso | Corpo | Filtros |
|---|---|---|
| `clients` | name, document, phone, whatsapp, email, address | q, withWorkOrders |
| `vehicles` | clientId, plate, model, brand, year, color, mileage | clientId, q, inShop |
| `products` | code, description, stockQty, minStockQty, costCents, salePriceCents | q, lowStock |
| `services` | description, priceCents | q |

`stockQty` só é aceito no `POST` (estoque inicial); no `PUT` responde 400. Depois da criação, use:

`GET|POST /products/{id}/stock-movements` — `{type: entrada|saida, quantity, reason}`.

## Ordens de serviço

- `GET /work-orders` — status, type, clientName, plate, from, to (AAAA-MM-DD; fechamento quando
  `status=entregue`, abertura nos demais), stale
- `POST /work-orders`, `PUT /work-orders/{id}` —
  `{clientId, vehicleId, type, mileage, notes, validUntil?, items:[{type, refId, quantity, unitPriceCents?}]}`.
  Cria sempre como `aberto`. OS finalizada não é editável.
- `GET /work-orders/{id}` — itens de peça trazem `costCents` (custo unitário), definido pelo servidor
- `PATCH /work-orders/{id}/status` — `{status, paymentMethod?}`
- `POST /work-orders/{id}/approve` — `{approvedItems:[posição], updatedAt, note?}`. Vira OS de serviço com
  os itens aceitos. 409 se vencido, já respondido ou alterado depois de `updatedAt`.
- `POST /work-orders/{id}/refuse` — `{note?}`. Encerra como `cancelado`.
- `DELETE /work-orders/{id}` (owner)

`validUntil` (AAAA-MM-DD) vale para orçamento; sem ele, 10 dias. A resposta traz `expired`, `decision` e
`refusedItems`. Orçamento pendente só aceita o status `cancelado`, e a edição não muda seu tipo.

## Caixa

- `GET /cash-registers` (fechados), `GET /cash-registers/current` (`null` se fechado), `GET /cash-registers/{id}`
  — detalhe: `{register, movements, summary:{entriesCents, exitsCents, balanceCents, drawerCents,
  byMethod:[{paymentMethod, entriesCents, exitsCents, balanceCents}]}}`. `drawerCents` = saldo inicial + dinheiro
- `POST /cash-registers/open` `{openingBalanceCents}`
- `POST /cash-registers/{id}/close` `{countedCashCents}` (obrigatório) — grava `expectedCashCents`,
  `countedCashCents` e `differenceCents`; `closingBalanceCents` continua somando todas as formas
- `DELETE /cash-registers/{id}?confirm=EXCLUIR` (owner)
- `POST /cash-registers/{id}/movements` — `{type, category, description, amountCents, paymentMethod}`
- `PUT|DELETE /cash-movements/{id}` (owner, caixa aberto)
- `GET /cash-registers/pending-work-orders`
- `POST /cash-registers/{id}/work-orders` — `{workOrderIds, paymentMethod}`

## Dashboard e administração

- `GET /dashboard/summary` — faturamento e despesas ignoram as categorias Aporte e Retirada;
  `pendingBudgets` conta os orçamentos pendentes, que não entram em `openWorkOrders`
- `GET|POST /users`, `PUT /users/{id}` — `{name, email, password, role, active}` (owner; e-mail não muda)
- `GET /audit-logs?entity=` — últimos 500 (owner)
