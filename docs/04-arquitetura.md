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
- Foto da vistoria e referência na OS são gravadas juntas; o limite de fotos vale mesmo com envios simultâneos
  ([ADR 0011](adr/0011-vistoria-de-entrada.md)).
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
- Link do cliente (`/orcamento#token`): token de 256 bits guardado como hash, preso a uma versão do orçamento, com limite de
  uso; as rotas `/public` não usam cookie ([ADR 0012](adr/0012-aprovacao-online.md)).
- Corpo limitado a 1 MiB, campos desconhecidos recusados, busca com texto escapado.
- Cabeçalhos de segurança na API e no nginx.
- A API não sobe com configuração inválida; em produção, `MONGO_URI` e `MONGO_DB` não têm padrão.
- Logs sem URL, corpo ou dados pessoais.

## Logs

A API escreve uma linha JSON por requisição: `requestId`, `method`, `route` (o padrão, como
`/api/v1/clients/{id}`), `status` e `durationMs`. Respostas 5xx saem como `ERROR`; health checks com
sucesso não são registrados. O `requestId` volta no cabeçalho `X-Request-ID` e, no erro 500, aparece
na mensagem da tela: busque esse código no log para achar a causa. O nginx não registra acessos.

## Mensagens

`service.Messenger` é a interface do envio automático por WhatsApp; o adaptador fica em `platform/whatsapp` e vem
desligado. Sem ele, o servidor devolve um link `wa.me` com o texto pronto
([ADR 0010](adr/0010-mensagens-por-whatsapp.md)).

## Frontend

`view → store → service`. Zod valida formulários e converte texto em centavos; o servidor
revalida tudo. O cliente HTTP desiste de consultas em 20 s e de gravações em 60 s, acima dos 30 s
do servidor, para não deixar dúvida sobre o que foi salvo. Tokens visuais em `design-system/tokens.css`.

As cores, o modo escuro e a fonte Sora seguem a marca NextCore
([ADR 0008](adr/0008-identidade-nextcore.md)).

Cores derivadas dos tokens e classes comuns ficam em `src/styles/main.css`; ícones, em
`components/icons.ts`, sem biblioteca externa. O layout muda em dois pontos:

- Abaixo de 1024px, o menu lateral dá lugar à barra inferior, com os atalhos e o botão Menu.
- Abaixo de 768px, cada linha de `.table` vira um bloco. Dê `data-label` às células com o nome da
  coluna, `cell-title` à que identifica o registro e `cell-actions` à dos botões. A impressão da OS
  continua em tabela.

## Limites conhecidos

As telas de listagem são paginadas. O dashboard, as contas a receber (a situação da parcela é
calculada a partir do caixa) e as opções dos formulários ainda carregam todos os documentos. É
suficiente para uma oficina; se o volume crescer, agregar no banco e buscar as opções ao digitar.
