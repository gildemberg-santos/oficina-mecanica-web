# Modelo de dados

IDs são strings hexadecimais de 24 caracteres; datas em UTC; dinheiro em centavos.

Todas as coleções, exceto `companies`, `sessions`, `settings` e `counters`, têm `companyId` (vazio só no
`platform_admin`), que prefixa os índices.

| Coleção | Campos principais | Índices |
|---|---|---|
| `companies` | name, document, phone, address, active, cardFees{creditBps, debitBps}, logoId, features (exceções às chaves gerais, ADR 0013) | — |
| `company_logos` | data (PNG de até 1 MB) | companyId único |
| `inspection_images` | workOrderId, data (JPEG de até 500 KB) | workOrderId |
| `users` | name, email, passwordHash, role, active | email único |
| `sessions` | userId, tokenHash, csrfHash, expiresAt, idleExpiresAt | tokenHash único; TTL em expiresAt |
| `clients` | name, document, phone, whatsapp, email, address | name |
| `vehicles` | clientId, plate (sem hífen), brand, model, year, color, mileage | clientId; plate |
| `product_groups` | name, parentId, prefix, code (`FIL-OLE`) | (companyId, code) único; parentId |
| `products` | sku, groupId, code, description, stockQty, minStockQty, costCents, salePriceCents | (companyId, sku) único quando preenchido; description; groupId |
| `services` | description, priceCents | — |
| `work_orders` | number, clientId, vehicleId, status, type, items[], totalCents, validUntil, decision, refusedItems[], approvalLink, messages, inspection, closedAt, deletedAt | (companyId, number) único; clientId; status; approvalLink.tokenHashes (sem empresa) |
| `cash_registers` | status, openingBalanceCents, closingBalanceCents, expectedCashCents, countedCashCents, differenceCents, openedAt, closedAt | um `status=open` por empresa |
| `cash_movements` | cashRegisterId, type, category, amountCents, paymentMethod, workOrderId, receivableId, feeOf | cashRegisterId; createdAt; workOrderId; receivableId; feeOf |
| `receivables` | workOrderId, orderNumber, clientId, installment, count, dueDate, amountCents | workOrderId; dueDate |
| `stock_movements` | productId, type (`entrada`, `saida`; `ajuste` só em registros antigos), quantity, reason | productId |
| `audit_logs` | entity, entityId, action, actorId, before, after | createdAt |
| `settings` | value (`_id` = `feature_<chave>`; situação geral da funcionalidade, `on` ou `off`) | — |
| `counters` | seq (`_id` = empresa:nome; `work_order_number` ou `sku:` + código do grupo) | — |

Item da OS: `type` (`produto`/`servico`), `refId`, `sku`, `description`, `quantity`, `unitPriceCents`,
`totalCents`, `costCents`. SKU, descrição, preço e custo são copiados do cadastro no lançamento; na
entrega o custo é atualizado para o vigente. `costCents` é unitário e não existe em serviços nem em
OS entregues antes do campo.

Valor pago não é gravado: soma-se `cash_movements` por `workOrderId` (OS) ou `receivableId` (parcela);
`saida` com `workOrderId` é devolução. `feeOf` liga a taxa de cartão ao pagamento. `dueDate` é uma data
sem hora. Taxas em centésimos de por cento.

`validUntil` é uma data sem hora (`AAAA-MM-DD`) no fuso da operação, só de orçamentos.
`decision`: `result` (`aprovado`, `aprovado_parcial`, `recusado`), `at`, `by`, `note`,
`quotedTotalCents`, `online` (respondido pelo link; `by` vazio). Itens recusados saem de `items` para `refusedItems` e não entram no total.

`approvalLink`: `tokenHashes[]` (até 5), `createdAt`, `createdBy` e `orderUpdatedAt`, a versão que o cliente avalia. Gravá-lo
não muda `updatedAt`.

`messages` guarda o último envio por tipo (`orcamento`, `veiculo_pronto`): `channel` (`link`, `automatico`), `status`
(`aberta`, `enviando`, `aceita`, `falhou`), `at`, `by` e `orderUpdatedAt`, a versão da OS descrita. Gravá-lo não muda
`updatedAt`.

`inspection`: `fuel`, `items[]` (`code`, `state`, `note`), `belongings`, `notes`, `photos[]` (`id`, `item`, `createdAt`) e
`updatedAt`, a versão do checklist. `photos[].id` é o `_id` em `inspection_images`. A OS sem vistoria não tem o campo.

Os campos de conferência do caixa não existem em caixas abertos nem nos fechados antes deles.
