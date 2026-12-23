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

## Deploy no Render

O `render.yaml` cria um serviço só: o `Dockerfile` da raiz gera a imagem com o site e a API, e o
MongoDB fica no Atlas.

1. No Render, **New > Blueprint** e escolha o repositório. À mão: **Web Service**, Docker, **Root
   Directory** vazio e health check em `/healthz`.
2. Preencha `MONGO_URI` (Atlas) e `ADMIN_BOOTSTRAP_*`. Segredos ficam só no painel.
3. No Atlas, libere em **Network Access** os IPs de **Connect > Outbound** do serviço.
4. `/readyz` deve responder `ready`. Depois do primeiro login, apague `ADMIN_BOOTSTRAP_*`.

Não defina `PORT` (o Render define) nem `CORS_ALLOWED_ORIGIN` (site e API têm o mesmo endereço). Se a
API não subir, o log diz qual variável está errada. `make test-image` testa a imagem localmente.

Antes de usar com dados reais, configure o [backup](12-backup-e-restauracao.md).

## Atenção

Bancos criados pela versão anterior da API (IDs como ObjectID) não são compatíveis: apague o
volume com `docker compose down -v`.
