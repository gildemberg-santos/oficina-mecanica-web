# ADR 0007 — Código interno e grupos de produtos

**Data:** 2026-12-24 · **Status:** aceito

## Contexto

O app só tinha um código livre na peça, que podia repetir. A OS escolhia peças e serviços em listas com
o cadastro inteiro. O responsável pediu busca por nome ou código e uma identificação no estilo SKU, que
parta do grupo de produtos e chegue ao produto específico.

## Decisão

- Grupos têm até dois níveis, grupo e subgrupo, cada um com uma sigla de 2 a 5 letras ou números. O
  subgrupo é opcional.
- O código interno (`sku` na API) segue esse caminho: `FIL-OLE-0001` é Filtros › Óleo › peça 1.
- O servidor gera o código; ninguém o digita. Por isso o grupo é obrigatório ao salvar a peça.
- O código sempre reflete o grupo: trocar a peça de grupo gera outro, e sigla ou posição de um grupo
  com peças ou subgrupos não mudam.
- `code` continua livre e pode repetir: é o código do fabricante ou de barras.
- A OS copia o código interno no lançamento, como já faz com descrição e preço.
- `GET /catalog-items` busca peças e serviços juntos, com código exato primeiro.

## Alternativa descartada

Permitir digitar o código interno daria liberdade, mas ele deixaria de indicar o grupo.

## Consequências

- Peças antigas ficam sem código interno até serem editadas com um grupo; seguem encontradas por nome e
  código do fabricante.
- A numeração é por grupo, não volta ao excluir peças e pode ter saltos.
- Serviços não têm código interno.
