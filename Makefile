.PHONY: help dev-setup dev frontend hooks generate-api-client check-api-client FORCE

help:
	@echo "make dev-setup - install dependencies and prepare the development database"
	@echo "make dev      - run backend and frontend with live reload"
	@echo "make frontend - run React dev server"
	@echo "make hooks    - install Git hooks (requires Lefthook)"
	@echo "make generate-api-client - regenerate FE OpenAPI types from swagger.json"
	@echo "make check-api-client    - fail if FE OpenAPI types drift from swagger.json"
	@echo "Backend commands (run from root with make backend:<target>):"
	@$(MAKE) --no-print-directory -C backend help

backend\:%: FORCE
	$(MAKE) -C backend $*

FORCE:

dev-setup:
	sh scripts/dev-setup.sh

dev:
	@command -v process-compose >/dev/null || { echo "Install process-compose to run make dev (see README.md)" >&2; exit 1; }
	@command -v air >/dev/null || { echo "Install air to run make dev (see README.md)" >&2; exit 1; }
	process-compose up --disable-dotenv --use-uds

frontend:
	cd frontend && pnpm run dev

hooks:
	lefthook install

generate-api-client:
	cd frontend && pnpm openapi:generate

check-api-client:
	cd frontend && pnpm openapi:check
