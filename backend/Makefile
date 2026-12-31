.PHONY: help backend build test test-unit test-integration test-all check-test-conventions check-generated-mocks check-arch fmt fmt-check lint tidy up down migrate migrate-status migrate-down migrate-create check-migrations

GOFUMPT := go run mvdan.cc/gofumpt@v0.9.2
MIGRATION_BASE ?= origin/main

help:
	@echo "make up              - build and start API with persistent SQLite (docker compose)"
	@echo "make down            - stop API (database files remain in data)"
	@echo "make migrate-create NAME=<name> - create a timestamped SQL migration"
	@echo "make check-migrations - check new migrations against MIGRATION_BASE (default origin/main)"
	@echo "make migrate         - apply pending SQL migrations (goose up)"
	@echo "make migrate-status  - show goose migration status"
	@echo "make migrate-down    - roll back one migration (goose down)"
	@echo "make backend         - run Go API (:8080)"
	@echo "make build           - build Go binary"
	@echo "make test            - run unit and integration Go tests"
	@echo "make test-unit       - run unit/default tests"
	@echo "make test-integration - run tests with integration tag (includes unit)"
	@echo "make test-all        - run unit then tagged integration suite"
	@echo "make check-test-conventions - enforce backend test naming/tag rules"
	@echo "make check-generated-mocks - verify generated mocks are up to date"
	@echo "make check-arch      - verify Go module and layer dependencies"
	@echo "make fmt             - format backend Go code"
	@echo "make fmt-check       - check backend Go formatting"
	@echo "make lint            - run standard Go linters on the backend"
	@echo "make tidy            - go mod tidy"

up:
	mkdir -p data && docker compose -f ../docker-compose.yml up -d --build

down:
	docker compose -f ../docker-compose.yml down

migrate-create:
	python3 scripts/migrations.py create "$(NAME)"

check-migrations:
	PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts -p 'test_*.py'
	python3 scripts/migrations.py check "$(MIGRATION_BASE)"

# Load local settings while preserving an explicitly supplied database path.
define load-env
  database_path_set=$${DATABASE_PATH+x}; database_path=$${DATABASE_PATH-}; \
  set -a; [ ! -f .env ] || . ./.env; set +a; \
  if [ "$$database_path_set" = x ]; then DATABASE_PATH=$$database_path; export DATABASE_PATH; fi;
endef

migrate:
	$(load-env) ./scripts/migrate.sh up

migrate-status:
	$(load-env) ./scripts/migrate.sh status

migrate-down:
	$(load-env) ./scripts/migrate.sh down

dev:
	$(load-env) go run ./cmd/api

dev-air:
	$(load-env) air -c .air.toml

build:
	go build -o bin/server ./cmd/api

test-unit:
	go test ./...

test: check-openapi
	$(MAKE) test-all

test-integration:
	go test -tags=integration ./...

test-all: test-unit test-integration

check-test-conventions:
	./scripts/check-test-conventions.sh
	go run ./scripts/checktestdouble

check-generated-mocks:
	python3 scripts/check-generated-mocks.py

check-arch:
	GOTOOLCHAIN=$$(go env GOVERSION) go run github.com/MouXiaoJun/gomodulith/cmd/gomodulith@v0.7.1 verify --no-cache ./internal/modules/...
	GOTOOLCHAIN=$$(go env GOVERSION) go run github.com/fe3dback/go-arch-lint@v1.19.1 check

fmt:
	$(GOFUMPT) -w .

fmt-check:
	@files=$$($(GOFUMPT) -l .) && \
		if [ -n "$$files" ]; then printf '%s\n' "$$files"; exit 1; fi

lint:
	GOTOOLCHAIN=$$(go env GOVERSION) go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4 run ./...

tidy:
	go mod tidy

# Generate the OpenAPI document from HTTP handler annotations and Go DTOs.
openapi:
	go mod download
	go run github.com/swaggo/swag/v2/cmd/swag@v2.0.0-rc6 init --v3.1 -g cmd/api/main.go --parseInternal --parseDependencyLevel 1 -o internal/platform/apidocs --outputTypes json
	python3 scripts/openapi-nullable.py internal/platform/apidocs/swagger.json

check-openapi:
	@go mod download
	@tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	go run github.com/swaggo/swag/v2/cmd/swag@v2.0.0-rc6 init --v3.1 -g cmd/api/main.go --parseInternal --parseDependencyLevel 1 -o "$$tmp" --outputTypes json --quiet && \
	python3 scripts/openapi-nullable.py "$$tmp/swagger.json" && \
	diff -u internal/platform/apidocs/swagger.json "$$tmp/swagger.json" && \
	npx --yes @redocly/cli@2.12.6 lint "$$tmp/swagger.json" --extends minimal --format summary
