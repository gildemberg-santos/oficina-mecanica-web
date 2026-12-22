# ADR 0001 — MongoDB em replica set e transações

**Data:** 2026-12-22 · **Status:** aceito

## Contexto

A entrega de uma OS altera caixa, estoque e a própria OS. Sem transação, falhas ou requisições
simultâneas geravam lançamentos e baixas duplicados.

## Decisão

Rodar o MongoDB como replica set (um nó no Compose) e usar transações do driver, com índices
únicos como segunda barreira.

## Consequências

Todo ambiente, inclusive testes, precisa de replica set. Acesso do host ao Mongo do Compose usa
`directConnection=true`.
