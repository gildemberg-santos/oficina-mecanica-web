# Oficina Mecânica Web

Sistema web para gestão de oficinas mecânicas (clientes, veículos, ordens de serviço, estoque, caixa e dashboard).

Desenvolvido pela [NextCore](https://nextcore.dev.br).

Este projeto é a reconstrução web do app Android `../oficina-mecanica`, preservando suas regras de negócio e adotando a arquitetura/organização dos projetos `../brocados-lanches` (primária) e `../restaurante-canto-verde` (complementar).

## Stack

- **Backend:** Go + Chi + MongoDB
- **Frontend:** Vue 3 + Vite + TypeScript + Pinia + Tailwind CSS
- **Infra local:** Docker Compose

## Documentação

Comece por [`docs/README.md`](docs/README.md).

Documentos principais:
- [Mapeamento funcional (Android -> Web)](docs/01-mapeamento-funcional.md)
- [Plano de migração](docs/02-plano-migracao.md)
- [PRD](docs/03-prd.md)
- [Arquitetura](docs/04-arquitetura.md)
- [Modelo de dados](docs/05-modelo-de-dados.md)
- [Contrato da API](docs/06-contrato-api.md)
- [Guia de desenvolvimento e deploy](docs/11-guia-desenvolvimento.md)

## Como rodar (desenvolvimento)

### Pré-requisitos

- Go 1.27+
- Node.js 22+
- pnpm 10+
- Docker + Docker Compose (o MongoDB precisa rodar como replica set)

### Setup rápido

```bash
cp .env.example .env   # preencha ADMIN_BOOTSTRAP_* para o primeiro acesso
make setup
make dev
```

- Frontend (Vite): http://localhost:5173
- API: http://localhost:8080
- Health: http://localhost:8080/healthz / http://localhost:8080/readyz

### Com Docker Compose

```bash
cp .env.example .env
make up
```

- Web: http://localhost:8081
- API: http://localhost:8080
- MongoDB: localhost:27017

## Comandos

Veja `make help` ou o [`Makefile`](Makefile). Principais:

```bash
make setup      # instala dependências
make dev        # roda api + web
make test       # testes
make lint       # lint
make test-e2e   # fluxo crítico no navegador
make build      # build
make up/down    # docker compose
```

## Estrutura

```text
backend/   # API Go (Chi, MongoDB)
frontend/  # SPA Vue 3
deploy/    # nginx e inicialização da imagem única
docs/      # documentação técnica e funcional
design-system/ # tokens visuais
```

## Status

Atende várias empresas com dados isolados ([primeiro acesso](docs/11-guia-desenvolvimento.md)). Paridade com o app Android implementada, exceto a importação dos dados (fora do escopo). Implantação em produção pendente; veja o [backlog](docs/08-backlog.md).

## Licença

Uso interno.
