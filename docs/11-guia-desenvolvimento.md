# Guia de desenvolvimento

Pré-requisitos: Go 1.24+, Node 22+, pnpm 10+, Docker.

```bash
cp .env.example .env   # preencha ADMIN_BOOTSTRAP_*
make setup
make dev               # MongoDB no Docker, API :8080, web :5173
make seed              # dados fictícios (bancos _dev/_test)
```

`make up` sobe tudo em contêineres (web em :8081).

## Verificações

```bash
make fmt-check lint test   # test-api usa testcontainers (Docker)
make test-e2e              # requer: pnpm exec playwright install chromium
```

Para usar um MongoDB já no ar nos testes da API, defina `MONGO_TEST_URI` (replica set).

## Atenção

Bancos criados pela versão anterior da API (IDs como ObjectID) não são compatíveis: apague o
volume com `docker compose down -v`.
