.PHONY: help setup dev dev-api dev-web test test-api test-web lint fmt fmt-check build up down logs ps seed

SHELL := /bin/bash
API_DIR := backend
WEB_DIR := frontend

help: ## Lista comandos
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

setup: ## Instala dependências
	cd $(API_DIR) && go mod download
	cd $(WEB_DIR) && pnpm install

dev: ## Sobe API e frontend em dev (paralelo)
	@echo "Iniciando API e frontend..."
	@(trap 'kill 0' INT TERM; \
		(cd $(API_DIR) && go run ./cmd/api) & \
		(cd $(WEB_DIR) && pnpm dev) & \
		wait)

dev-api: ## Sobe só a API
	cd $(API_DIR) && go run ./cmd/api

dev-web: ## Sobe só o frontend
	cd $(WEB_DIR) && pnpm dev

test: test-api test-web ## Roda todos os testes

test-api: ## Testes do backend
	cd $(API_DIR) && go test -race ./...

test-web: ## Testes do frontend
	cd $(WEB_DIR) && pnpm test -- --run

lint: ## Lint backend + frontend
	cd $(API_DIR) && go vet ./...
	cd $(WEB_DIR) && pnpm lint

fmt: ## Formata código
	cd $(API_DIR) && gofmt -w .
	cd $(WEB_DIR) && pnpm format

fmt-check: ## Verifica formatação
	@test -z "$$(cd $(API_DIR) && gofmt -l .)" || (echo "gofmt pendente:"; cd $(API_DIR) && gofmt -l .; exit 1)
	cd $(WEB_DIR) && pnpm format:check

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

seed: ## Seed de desenvolvimento
	cd $(API_DIR) && go run ./scripts/seed
