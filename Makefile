.PHONY: help build run dev watch clean test docker-up docker-down docker-logs spicedb-push spicedb-schema spicedb-seed spicedb-clean

help:
	@echo "Available targets:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make dev            - Run in development mode"
	@echo "  make watch          - Run in watch mode (auto-rebuild on changes)"
	@echo "  make test           - Run tests"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make docker-up      - Start Docker Compose with app (requires .env)"
	@echo "  make docker-down    - Stop Docker Compose services"
	@echo "  make docker-logs    - View Docker logs"
	@echo "  make spicedb-push   - Push schema and relationships to SpiceDB"
	@echo "  make spicedb-schema - Push only schema to SpiceDB"
	@echo "  make spicedb-seed   - Push only relationships to SpiceDB"
	@echo "  make spicedb-clean  - Delete all relationships from SpiceDB"
	@echo ""
	@echo "Setup: cp .env.example .env and update with your SpiceDB credentials"

build:
	go build -o app .

run: build
	./app

dev:
	go run main.go

watch:
	@command -v air >/dev/null 2>&1 || (echo "Installing air..." && go install github.com/air-verse/air@latest)
	air

test:
	go test -v ./...

clean:
	rm -f app
	go clean

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-build:
	docker-compose build

spicedb-push:
	@cd zed && ./push-to-spicedb.sh

spicedb-schema:
	@if [ -z "$$SPICEDB_ENDPOINT" ] || [ -z "$$SPICEDB_TOKEN" ]; then \
		echo "Loading .env file..."; \
		export $$(cat .env | grep -v '^#' | xargs); \
	fi; \
	zed schema write \
		--endpoint "$$SPICEDB_ENDPOINT" \
		--token "$$SPICEDB_TOKEN" \
		--insecure=false \
		zed/schema.zed
spicedb-seed:
	@if [ -z "$$SPICEDB_ENDPOINT" ] || [ -z "$$SPICEDB_TOKEN" ]; then \
		echo "Loading .env file..."; \
		export $$(cat .env | grep -v '^#' | xargs); \
	fi; \
	while IFS= read -r line; do \
		if [[ "$$line" =~ ^[[:space:]]*\# ]] || [[ -z "$$line" ]] || [[ "$$line" =~ ^relationships: ]]; then \
			continue; \
		fi; \
		tuple=$$(echo "$$line" | sed 's/^[[:space:]]*-[[:space:]]*"\(.*\)"[[:space:]]*$$/\1/'); \
		if [[ ! -z "$$tuple" ]]; then \
			resource=$$(echo "$$tuple" | cut -d'#' -f1); \
			relation_subject=$$(echo "$$tuple" | cut -d'#' -f2); \
			relation=$$(echo "$$relation_subject" | cut -d'@' -f1); \
			subject=$$(echo "$$relation_subject" | cut -d'@' -f2); \
			echo "Creating: $$resource $$relation $$subject"; \
			zed relationship touch "$$resource" "$$relation" "$$subject" \
				--endpoint "$$SPICEDB_ENDPOINT" \
				--token "$$SPICEDB_TOKEN" \
				--insecure=false || echo "Warning: Failed to create relationship"; \
		fi;

spicedb-clean:
	@if [ -z "$$SPICEDB_ENDPOINT" ] || [ -z "$$SPICEDB_TOKEN" ]; then \
		echo "Loading .env file..."; \
		export $$(cat .env | grep -v '^#' | xargs); \
	fi; \
	echo "Deleting all relationships..."; \
	zed relationship bulk-delete \
		--endpoint "$$SPICEDB_ENDPOINT" \
		--token "$$SPICEDB_TOKEN" \
		--insecure=false \
		"saga_internal_marketing_consent/consent" "" ""; \
	zed relationship bulk-delete \
		--endpoint "$$SPICEDB_ENDPOINT" \
		--token "$$SPICEDB_TOKEN" \
		--insecure=false \
		"saga_internal_marketing_consent/category" "" ""; \
	zed relationship bulk-delete \
		--endpoint "$$SPICEDB_ENDPOINT" \
		--token "$$SPICEDB_TOKEN" \
		--insecure=false \
		"saga_internal_marketing_consent/department" "" ""; \
	echo "All relationships deleted!"
