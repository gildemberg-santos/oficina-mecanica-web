.PHONY: help setup db dev dev-api dev-web test test-api test-web test-e2e test-image lint fmt fmt-check check-docs build up down logs ps seed

SHELL := /bin/bash
API_DIR := backend
WEB_DIR := frontend
# Carrega .env para os alvos que rodam fora do Docker.
LOAD_ENV := set -a; [ -f .env ] && . ./.env; set +a;

help: ## Lista comandos
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

setup: ## Instala dependências
	cd $(API_DIR) && go mod download
	cd $(WEB_DIR) && pnpm install

db: ## Sobe só o MongoDB (replica set)
	docker compose up -d --wait mongo

dev: db ## Sobe API e frontend em dev
	@trap 'kill 0' INT TERM; $(MAKE) dev-api & $(MAKE) dev-web & wait

dev-api: ## Sobe só a API
	@$(LOAD_ENV) cd $(API_DIR) && go run ./cmd/api

dev-web: ## Sobe só o frontend
	cd $(WEB_DIR) && pnpm dev

test: test-api test-web ## Testes unitários e de integração

test-api: ## Testes do backend (usa Docker)
	cd $(API_DIR) && go test -race ./...

test-web: ## Testes do frontend
	cd $(WEB_DIR) && pnpm test --run

test-e2e: ## Fluxo crítico ponta a ponta (usa Docker)
	./scripts/e2e.sh

test-image: ## Compila e testa a imagem única de produção (usa Docker)
	./scripts/test-image.sh

lint: check-docs ## Lint, typecheck e documentação
	cd $(API_DIR) && go vet ./...
	cd $(WEB_DIR) && pnpm lint

fmt: ## Formata código
	cd $(API_DIR) && gofmt -w .
	cd $(WEB_DIR) && pnpm format

fmt-check: ## Verifica formatação
	@test -z "$$(cd $(API_DIR) && gofmt -l .)" || (echo "gofmt pendente:"; cd $(API_DIR) && gofmt -l .; exit 1)
	cd $(WEB_DIR) && pnpm format:check

check-docs: ## Valida a documentação
	./scripts/check-docs.sh

build: ## Build de produção
	cd $(API_DIR) && go build -o bin/api ./cmd/api
	cd $(WEB_DIR) && pnpm build

up: ## Sobe stack via Docker Compose
	docker compose up -d --build

down: ## Derruba stack
	docker compose down

logs: ## Logs do Compose
	docker compose logs -f

ps: ## Status dos containers
	docker compose ps

seed: ## Seed de desenvolvimento (bancos _dev/_test)
	@$(LOAD_ENV) cd $(API_DIR) && go run ./scripts/seed
