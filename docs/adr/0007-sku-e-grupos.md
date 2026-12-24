# ADR 0007 — SKU e grupos de produtos

**Data:** 2026-12-24 · **Status:** aceito

## Contexto

O app só tinha um código livre na peça, sem garantia de ser único. A OS escolhia peças e serviços em
listas com o cadastro inteiro. O responsável pediu busca por nome ou código e identificação por SKU,
também para grupos de produtos.

## Decisão

- Grupo de produtos tem nome e um prefixo de 2 a 5 letras ou números, único na empresa.
- Toda peça salva tem SKU, único na empresa: digitado ou gerado como `PREFIXO-0001`. Sem grupo, o
  prefixo é `PRD`.
- O SKU é estável: mudar o grupo da peça ou o prefixo do grupo não o altera, pois ele pode estar em
  etiquetas e em OS. Só muda se for editado.
- `code` continua livre e pode repetir: é o código do fabricante ou de barras.
- A OS copia o SKU no lançamento, como já faz com descrição e preço.
- `GET /catalog-items` busca peças e serviços juntos, com SKU ou código exato primeiro.

## Alternativa descartada

Usar `code` como SKU evitaria um campo, mas o índice único impediria a API de subir em bancos com
códigos repetidos e não haveria onde guardar o código do fabricante.

## Consequências

- Peças antigas ficam sem SKU até serem salvas de novo; seguem encontradas por nome e código.
- A numeração pode ter saltos, por exemplo quando o número já foi usado em um SKU digitado.
- Serviços não têm SKU.
