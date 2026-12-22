# Requisitos

## Objetivo

Levar para a web a gestão da oficina hoje feita no app Android, com login e uso em vários aparelhos.

## Perfis

| Operação | owner | operator |
|---|---|---|
| Cadastros, OS, abrir/fechar caixa, lançar movimento | ✔ | ✔ |
| Excluir OS, excluir caixa, editar/excluir movimento | ✔ | — |
| Usuários e auditoria | ✔ | — |

## Requisitos

- Regras do [mapeamento funcional](01-mapeamento-funcional.md), calculadas no servidor.
- Dinheiro em centavos inteiros.
- Entrega de OS atômica e aplicada uma única vez.
- Uso em desktop e celular, em português, com modo escuro.
- Auditoria das mutações sem dados pessoais.

## Fora do escopo

Importação dos dados do app; acompanhamento público de OS; emissão fiscal.
