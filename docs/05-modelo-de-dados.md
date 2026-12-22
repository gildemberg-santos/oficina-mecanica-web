# Modelo de dados

IDs são strings hexadecimais de 24 caracteres; datas em UTC; dinheiro em centavos.

| Coleção | Campos principais | Índices |
|---|---|---|
| `users` | name, email, passwordHash, role, active | email único |
| `sessions` | userId, tokenHash, csrfHash, expiresAt, idleExpiresAt | tokenHash único; TTL em expiresAt |
| `clients` | name, document, phone, whatsapp, email, address | name |
| `vehicles` | clientId, plate (sem hífen), brand, model, year, color, mileage | clientId; plate |
| `products` | code, description, stockQty, minStockQty, costCents, salePriceCents | — |
| `services` | description, priceCents | — |
| `work_orders` | number, clientId, vehicleId, status, type, items[], totalCents, closedAt, deletedAt | number único; clientId; status |
| `cash_registers` | status, openingBalanceCents, closingBalanceCents, openedAt, closedAt | único parcial em `status=open` |
| `cash_movements` | cashRegisterId, type, category, amountCents, paymentMethod, workOrderId | cashRegisterId; createdAt; workOrderId único |
| `stock_movements` | productId, type (`entrada`, `saida`, `ajuste`), quantity, reason | productId |
| `audit_logs` | entity, entityId, action, actorId, before, after | createdAt |
| `counters` | seq | — |

Item da OS: `type` (`produto`/`servico`), `refId`, `description`, `quantity`, `unitPriceCents`,
`totalCents`. Descrição e preço são copiados do cadastro no lançamento.
