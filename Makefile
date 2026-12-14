SHELL := /bin/bash
.DEFAULT_GOAL := help

SQLC_VERSION          := v1.31.1
TEMPL_VERSION         := v0.3.1118
AIR_VERSION           := v1.67.5
GOVULNCHECK_VERSION   := v1.11.0
GOLANGCI_LINT_VERSION := v2.16.0

# Exports everything in .env to the command that follows it.
LOAD_ENV := set -a && source ./.env && set +a

.PHONY: help
help: ## List available commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-14s %s\n", $$1, $$2}'

.PHONY: tools
tools: ## Install the pinned development tools
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	go install github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION)
	go install github.com/air-verse/air@$(AIR_VERSION)
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: run
run: build ## Build and run the server with .env loaded
	@$(LOAD_ENV) && exec ./bin/server

.PHONY: dev
dev: assets ## Run the server, rebuilding it on every change (Ctrl+C stops it)
	@pnpm watch & WATCH=$$!; $(LOAD_ENV) && air; kill $$WATCH

.PHONY: build
build: assets ## Build the server binary, with its stylesheets and scripts, into bin/
	CGO_ENABLED=0 go build -trimpath -o bin/server ./cmd/server

.PHONY: assets
assets: node_modules ## Build the stylesheets and scripts
	pnpm build

node_modules: package.json pnpm-lock.yaml
	pnpm ci
	@touch node_modules

.PHONY: generate
generate: ## Generate Go code from the SQL queries and templates
	sqlc generate
	templ generate

.PHONY: fmt
fmt: ## Format the code and templates and sort the imports
	golangci-lint fmt
	templ fmt internal/view

.PHONY: check
check: ## Check formatting and generated code, then vet, lint and scan
	sqlc diff
	go vet ./...
	golangci-lint run ./...
	govulncheck ./...

.PHONY: up
up: ## Start PostgreSQL, Mailpit and storage, and create the buckets
	docker compose up -d --wait
	docker compose run --rm storage-init

.PHONY: down
down: ## Stop PostgreSQL, Mailpit and storage and keep the data
	docker compose down

.PHONY: migrate
migrate: build ## Apply pending database migrations
	@$(LOAD_ENV) && ./bin/server migrate up

.PHONY: migrate-down
migrate-down: build ## Roll back the most recent migration
	@$(LOAD_ENV) && ./bin/server migrate down

.PHONY: seed
seed: ## Fill an empty database with made-up demo content (development only)
	@$(LOAD_ENV) && go run ./cmd/seed

.PHONY: psql
psql: ## Open a SQL shell in the database container
	@docker compose exec db sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

.PHONY: create-admin
create-admin: build ## Add an admin: make create-admin email=a@b.com name="Full Name"
	@$(LOAD_ENV) && ./bin/server create-admin "$(email)" "$(name)"

.PHONY: reset-login
reset-login: build ## Print a new setup link: make reset-login email=a@b.com
	@$(LOAD_ENV) && ./bin/server reset-login "$(email)"

.PHONY: upload-image
upload-image: build ## Add an image: make upload-image file=photo.jpg alt="Description"
	@$(LOAD_ENV) && ./bin/server upload-image "$(file)" "$(alt)"
