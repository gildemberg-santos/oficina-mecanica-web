# Guia de desenvolvimento

Pré-requisitos: Go 1.27+, Node 22+, pnpm 10+, Docker.

```bash
cp .env.example .env   # preencha ADMIN_BOOTSTRAP_*
make setup
make dev               # MongoDB no Docker, API :8080, web :5173
make seed              # dados fictícios (bancos _dev/_test)
```

`make up` sobe tudo em contêineres (web em :8081).

## Primeiro acesso

1. Entre com o usuário de `ADMIN_BOOTSTRAP_*` (administrador da plataforma).
2. Em **Empresas**, cadastre a oficina e o responsável.
3. Saia e entre com o e-mail do responsável.

`make seed` cria a "Oficina Exemplo" (`dono@exemplo.com`, mesma senha do bootstrap).

## Atualizando um banco anterior às empresas

Faça backup. Ao subir, a API move os dados para a empresa "Minha Oficina" (renomeie na tela de
empresas). Os usuários continuam valendo. Para ter o administrador, defina `ADMIN_BOOTSTRAP_*`
com um e-mail **diferente** dos já cadastrados.

## Verificações

```bash
make fmt-check lint test   # test-api usa testcontainers (Docker)
make test-e2e              # requer: pnpm exec playwright install chromium
```

Para usar um MongoDB já no ar nos testes da API, defina `MONGO_TEST_URI` (replica set).

## Funcionalidades

O administrador liga e desliga em **Empresas > Funcionalidades**: a chave geral no topo da tela, a exceção na linha da empresa.
Regras na [ADR 0013](adr/0013-funcionalidades-por-empresa.md). Para criar uma:

1. Ponha a chave, o nome e a descrição em `backend/internal/domain/feature.go`. Sem valor gravado, ela nasce ligada.
2. Nas rotas, use `requireFeature`; no meio de uma regra, `featureOn`. Decida o que acontece com o que já está em andamento.
3. No site, acrescente a chave a `FeatureKey` e esconda com `auth.hasFeature`; em tela própria, `meta: { feature }` na rota.
4. Teste desligada em `toggle_modules_test.go` e descreva o efeito na ADR.

## Ajuda nas telas

Os textos ficam em `frontend/src/help`: `public.ts` (cliente, sem login), `panel.ts` (área interna) e `screens.ts`
("Como usar esta tela", um passo a passo por rota). Use `<HelpPopover topic="..." />` junto ao que precisa de
explicação; cada frase pode ser limitada por perfil (`roles`) ou funcionalidade (`feature`, `without`). Ao mudar uma
tela, atualize o texto dela. O teste `help.test.ts` falha se uma rota ficar sem passo a passo.

## Deploy no Render

O `render.yaml` cria um serviço só: o `Dockerfile` da raiz gera a imagem com o site e a API, e o
MongoDB fica no Atlas.

1. No Render, **New > Blueprint** e escolha o repositório. À mão: **Web Service**, Docker, **Root
   Directory** vazio e health check em `/healthz`.
2. Preencha `MONGO_URI` (Atlas; `MONGODB_URI` também serve) e `ADMIN_BOOTSTRAP_*`. Segredos ficam só no painel.
3. No Atlas, libere em **Network Access** os IPs de **Connect > Outbound** do serviço.
4. `/readyz` deve responder `ready`. Depois do primeiro login, apague `ADMIN_BOOTSTRAP_*`.

Não defina `PORT` (o Render define) nem `CORS_ALLOWED_ORIGIN` (site e API têm o mesmo endereço). Se a
API não subir, o log diz qual variável está errada. `make test-image` testa a imagem localmente.

Antes de usar com dados reais, configure o [backup](12-backup-e-restauracao.md).

## Envio automático por WhatsApp (opcional)

Sem configuração, a mensagem abre pronta no WhatsApp de quem atende. Para o servidor enviar, cadastre na Meta os dois
modelos do [ADR 0010](adr/0010-mensagens-por-whatsapp.md), preencha o telefone da empresa e defina as três variáveis
`WHATSAPP_*` (veja `.env.example`). Vale para uma empresa por instalação.

## Atenção

Bancos criados pela versão anterior da API (IDs como ObjectID) não são compatíveis: apague o
volume com `docker compose down -v`.

## Deploy no Render que não inicia

Se o endereço não responde ou o deploy não termina, a API parou ao iniciar. Procure `api stopped` em
**Logs**:

| Mensagem | O que fazer |
|---|---|
| `MONGO_URI (ou MONGODB_URI) é obrigatória` | Preencher a variável, sem aspas |
| `MONGO_DB é obrigatória` | Definir `oficina_mecanica` |
| `CORS_ALLOWED_ORIGIN deve ser só a origem` | Apagar a variável (sobra do serviço antigo da API) |
| `sem conexão com o MongoDB` | Conferir usuário e senha do banco e o passo 3 do deploy; cluster gratuito parado precisa ser retomado no Atlas |
| `error parsing uri` | Codificar os caracteres especiais da senha (`@` vira `%40`, `/` vira `%2F`) |
| `ADMIN_BOOTSTRAP_...` ou senha curta | Preencher as três, com senha de 12 caracteres ou mais |

Um serviço criado antes do contêiner único precisa do **Root Directory** vazio e do `Dockerfile` da raiz.
