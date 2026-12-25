.DEFAULT_GOAL := help
-include .env
export

DATABASE_URL       = postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
REDIS_URL          = redis://:$(REDIS_PASSWORD)@localhost:$(REDIS_PORT)/0
HTTP_ADDR          = 127.0.0.1:$(API_PORT)
S3_ENDPOINT        = localhost:$(S3_PORT)
S3_USE_TLS         = false
SMTP_HOST          = localhost
SMTP_TLS           = none
TRUSTED_PROXIES    = 127.0.0.1,::1
API_INTERNAL_URL   = http://127.0.0.1:$(API_PORT)
TEST_DATABASE_URL  = $(DATABASE_URL)
TEST_REDIS_URL     = redis://:$(REDIS_PASSWORD)@localhost:$(REDIS_PORT)/15
TEST_S3_ENDPOINT   = $(S3_ENDPOINT)
TEST_S3_ACCESS_KEY = $(S3_ACCESS_KEY)
TEST_S3_SECRET_KEY = $(S3_SECRET_KEY)

SWAG      = go run github.com/swaggo/swag/cmd/swag@v1.16.6
SWAG_DIRS = $$(find ./internal -name '*.go' -not -name '*_test.go' -exec dirname {} \; | sort -u | paste -sd, -)

# The race detector watches everything except the password hash, which it slows down about ten times.
RACE_FLAGS = -gcflags='golang.org/x/crypto/argon2=-race=false'

help: ## Show this help
	@grep -hE '^[a-z0-9-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-14s %s\n", $$1, $$2}'

env: ## Create .env with random secrets, or add missing variables
	@./scripts/init-env.sh

up: ## Build and start everything in Docker
	docker compose up -d --build

down: ## Stop everything and keep the data
	docker compose down

logs: ## Follow the application logs
	docker compose logs -f api worker web

infra: ## Start only PostgreSQL, Redis, storage and Mailpit
	docker compose up -d --wait postgres redis storage mailpit

install: ## Install frontend dependencies
	cd frontend && npm ci

migrate: ## Apply migrations
	cd backend && go run ./cmd/cli migrate up

migrate-down: ## Roll back the last migration
	cd backend && go run ./cmd/cli migrate down

superadmin: ## Grant Super Admin: make superadmin EMAIL=you@example.tn
	cd backend && go run ./cmd/cli superadmin grant "$(EMAIL)"

api: ## Run the API locally
	cd backend && go run ./cmd/api

worker: ## Run the background worker locally
	cd backend && go run ./cmd/worker

web: ## Run the web application locally
	cd frontend && npm run dev -- --port $(WEB_PORT)

docs: ## Regenerate the OpenAPI document
	cd backend && $(SWAG) init -g main.go -d "./cmd/api,$(SWAG_DIRS)" -o docs

test: test-api test-web ## Run backend and frontend tests

test-api: ## Backend unit and integration tests, needs `make infra`
	cd backend && REQUIRE_INTEGRATION=1 go test -race $(RACE_FLAGS) ./...

test-web: ## Frontend component tests
	cd frontend && npm test

test-e2e: ## Browser tests, needs the application running
	cd frontend && npm run test:e2e

lint: ## Static checks
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"
	cd frontend && npm run lint && npm run typecheck

.PHONY: help env up down logs infra install migrate migrate-down superadmin api worker web docs test test-api test-web test-e2e lint
