# ADR 0008 — Identidade visual da NextCore

**Data:** 2026-12-25 · **Status:** aceito

## Contexto

O sistema é um dos produtos da [NextCore](https://nextcore.dev.br), mas usava cores e fonte genéricas.

## Decisão

- Os tokens seguem o site da NextCore: azul `#0B63F6` (`#4D8DFF` no modo escuro), fundo escuro
  `#0B0B0B` e fonte Sora.
- "Desenvolvido por NextCore" aparece no login, no rodapé do menu e, discreto, no fim da OS impressa.
- A oficina continua em destaque: nome no menu e logo na impressão.
- A Sora fica em `frontend/src/assets/fonts`, com a licença (SIL OFL), porque a política de segurança
  do nginx só aceita arquivos do próprio site. Não há dependência nova.
- O modo claro continua sendo o padrão.

## Consequências

- A Sora é mais larga que a fonte anterior; tabelas novas precisam ser conferidas em 768px e 1024px.
