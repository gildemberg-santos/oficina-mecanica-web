# Arquitetura

```text
navegador → nginx (SPA + proxy /api) → API Go (Chi) → MongoDB (replica set)
```

Em produção, nginx e API rodam em um contêiner só ([ADR 0006](adr/0006-conteiner-unico.md)). No Compose
são dois, com o mesmo `deploy/nginx.conf.template`.

## Backend

`httpapi → service → repository → MongoDB`, com `domain` compartilhado.

- `domain`: entidades, erros e regras puras (transições, cálculo de item).
- `service`: casos de uso e transações. Não importa HTTP nem o driver.
- `repository`: coleções tipadas, índices, transações.
- `httpapi`: DTOs de entrada, autenticação, CSRF e tradução de erros.

## Multiempresa

A sessão define a empresa; o repositório aplica o filtro ([ADR 0003](adr/0003-multiempresa.md)).
Usuários de empresa desativada perdem as sessões e não entram. Ao sair, o frontend recarrega a
página para descartar os dados em memória.

## Consistência

- Entrega de OS, operações de caixa e ajustes de estoque usam transações
  ([ADR 0001](adr/0001-transacoes-replica-set.md)).
- Operações concorrentes sobre o caixa travam o documento do caixa dentro da transação.
- Receber trava o caixa aberto, o que põe os recebimentos da empresa em fila: dois simultâneos não
  passam do saldo ([ADR 0005](adr/0005-contas-a-receber.md)).
- Índices únicos garantem: um caixa aberto e número de OS único por empresa e e-mail único.
  A API não sobe se os índices falharem.

## Dinheiro e quantidade

Valores em `int64` de centavos. Quantidades aceitam 3 casas; o total do item é calculado com
inteiros (quantidade em milésimos), arredondando meio centavo para cima.

## Segurança

- Senha com argon2id e mínimo de 12 caracteres; sessão em cookie `HttpOnly`, token guardado só como hash.
- Com `AUTH_COOKIE_SECURE` e sem `AUTH_COOKIE_DOMAIN`, o cookie de sessão é `__Host-om_session`.
- CSRF: cookie `om_csrf` devolvido no cabeçalho `X-CSRF-Token` e conferido com a sessão.
- Login: 5 falhas em 5 minutos por IP + e-mail (contador em memória, por instância).
- Corpo limitado a 1 MiB, campos desconhecidos recusados, busca com texto escapado.
- Cabeçalhos de segurança na API e no nginx.
- A API não sobe com configuração inválida; em produção, `MONGO_URI` e `MONGO_DB` não têm padrão.
- Logs sem URL, corpo ou dados pessoais.

## Frontend

`view → store → service`. Zod valida formulários e converte texto em centavos; o servidor
revalida tudo. Tokens visuais em `design-system/tokens.css`.

## Limites conhecidos

Listagens e dashboard carregam os documentos sem paginação. É suficiente para uma oficina; se o
volume crescer, paginar e agregar no banco.
