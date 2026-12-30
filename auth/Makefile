-include .env
export

DB_URL := postgres://$(DB_AUTH_SVC_USERNAME):$(DB_AUTH_SVC_PASSWORD)@$(DB_AUTH_SVC_HOST):$(DB_AUTH_SVC_PORT)/$(DB_AUTH_SVC_DATABASE)?sslmode=disable

MIGRATION_DIR := ./migration

.PHONY: migrate-up migrate-down migrate-down-all migrate-create migrate-force migrate-version seed sqlc-gen proto-install proto-gen help

install-migrate:
	@echo "Installing golang-migrate..."
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate-up:
	@echo "Running migrations up..."
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" -verbose up

migrate-down:
	@echo "Rolling back last migration..."
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" -verbose down 1

migrate-down-all:
	@echo "Rolling back all migrations..."
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" -verbose down

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $$name

migrate-force:
	@read -p "Enter version to force: " version; \
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" force $$version

migrate-version:
	@echo "Current migration version:"
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" version

seed:
	go run ./cmd/seed

sqlc-gen:
	@echo "Generating SQLC code for auth-svc..."
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate --file gen/db/oauthqr/sqlc.yaml

jwt-keys:
	@echo "Generating RSA keypair for JWT signing..."
	mkdir -p config/keys
	openssl genrsa -out config/keys/jwt_private.pem 2048
	openssl rsa -in config/keys/jwt_private.pem -pubout -out config/keys/jwt_public.pem

proto-install:
	@echo "Installing protoc plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.0
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

proto-gen:
	@if [ -n "$(F)" ]; then \
        P_VAL=$${P:-./gen/proto}; \
        echo "Generating for file $(F).proto"; \
        protoc --go_out=$$P_VAL --go-grpc_out=$$P_VAL ./proto/$(F).proto; \
        echo "Done!"; \
	else \
		echo "Missing variables path (P), proto filename (F)"; \
	fi

help:
	@echo "Available commands:"
	@echo "  install-migrate  - Install golang-migrate tool"
	@echo "  migrate-up       - Run all pending migrations"
	@echo "  migrate-down     - Rollback last migration"
	@echo "  migrate-down-all - Rollback all migrations"
	@echo "  migrate-create   - Create new migration file"
	@echo "  migrate-force    - Force migration to specific version"
	@echo "  migrate-version  - Show current migration version"
	@echo "  seed             - Seed default users (idempotent)"
	@echo "  sqlc-gen         - Generate SQLC code"
	@echo "  jwt-keys         - Generate RSA keypair for JWT signing"
	@echo "  proto-install    - Install protoc plugins"
	@echo "  proto-gen        - Generate Go code from proto/authsvc.proto"
