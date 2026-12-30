# ADR 0004 — Orçamento com aprovação

**Data:** 2026-12-23 · **Status:** aceito

## Contexto

No app, o orçamento seguia o ciclo da OS e podia ser executado e cobrado sem registro de que o
cliente aceitou. O responsável pediu aprovação, inclusive por item. O Código de Defesa do Consumidor
(art. 40) exige orçamento prévio, com validade de 10 dias salvo acordo diferente.

## Decisão

- O orçamento é uma OS do tipo `orcamento` em `aberto`. Nenhum status novo foi criado.
- Aprovar muda o tipo para `servico` e mantém número e histórico. Itens recusados vão para
  `refusedItems`; por isso total, caixa e estoque seguem as regras existentes, sem exceção.
- Recusar encerra como `cancelado`, com a decisão registrada.
- A aprovação informa a versão avaliada (`updatedAt`) e falha se o orçamento mudou ou venceu.
  Para renovar, basta editar a validade.
- `owner` e `operator` registram a resposta do cliente, com observação livre fora da auditoria.

## Alternativa descartada

Coleção própria de orçamentos: duplicaria itens, numeração, telas e filtros da OS.

## Consequências

- Orçamentos já em execução antes desta mudança terminam o ciclo normalmente; os ainda em `aberto`
  passam a exigir aprovação e, sem validade gravada, não vencem.
- Itens incluídos na OS depois da aprovação não pedem nova aprovação; ficam só na auditoria.
- A aprovação é registrada pela oficina ou, desde o [ADR 0012](0012-aprovacao-online.md), pelo próprio cliente, por link.
