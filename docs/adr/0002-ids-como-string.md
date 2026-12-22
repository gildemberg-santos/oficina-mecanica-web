# ADR 0002 — IDs armazenados como string

**Data:** 2026-12-22 · **Status:** aceito

## Contexto

As entidades estavam duplicadas entre `domain` e `repository`, e os serviços dependiam do driver.

## Decisão

Um único conjunto de entidades em `domain`, com IDs hexadecimais armazenados como string.

## Consequências

Sem camada de conversão. Bancos criados pela versão anterior precisam ser recriados (não havia
implantação em produção registrada).
