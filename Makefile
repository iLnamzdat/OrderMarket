include deploy/.env
export

COMPOSE_FILE=deploy/docker-compose.yml
ENV_FILE=deploy/.env
MIGRATIONS_DIR=internal/db/migrations
APP_NAME=order-service
BIN_DIR=bin

.PHONY: help up down restart rebuild logs ps postgres-shell \
        migrate-create migrate-up migrate-down migrate-force migrate-version \
        build run test tidy clean

help:
	@echo "Available commands:"
	@echo "  make up                       - start all containers with build"
	@echo "  make down                     - stop all containers"
	@echo "  make restart                  - restart all containers"
	@echo "  make rebuild                  - rebuild and restart all containers"
	@echo "  make logs                     - follow docker compose logs"
	@echo "  make ps                       - show containers status"
	@echo "  make postgres-shell           - open psql shell inside postgres container"
	@echo "  make migrate-create name=xxx  - create new migration file"
	@echo "  make migrate-up               - apply all pending migrations"
	@echo "  make migrate-down             - rollback one migration"
	@echo "  make migrate-force version=1  - force migration version"
	@echo "  make migrate-version          - show current migration version"
	@echo "  make build                    - build local binary"
	@echo "  make run                      - run local binary outside docker"
	@echo "  make test                     - run unit tests"
	@echo "  make tidy                     - run go mod tidy"
	@echo "  make clean                    - remove binaries"

up:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d --build

down:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) down

restart:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) down
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d --build

rebuild:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) build --no-cache
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d

logs:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) logs -f

ps:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) ps

postgres-shell:
	docker exec -it orders_postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

migrate-create:
	@if [ -z "$(name)" ]; then echo "Error: name is required. Usage: make migrate-create name=create_orders_table"; exit 1; fi
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_DATABASE_URL)" down 1

migrate-force:
	@if [ -z "$(version)" ]; then echo "Error: version is required. Usage: make migrate-force version=1"; exit 1; fi
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_DATABASE_URL)" force $(version)

migrate-version:
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_DATABASE_URL)" version

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP_NAME) ./cmd/main.go

run: build
	DATABASE_URL="$(MIGRATIONS_DATABASE_URL)" ./$(BIN_DIR)/$(APP_NAME)

test:
	go test -v -race -cover ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR)