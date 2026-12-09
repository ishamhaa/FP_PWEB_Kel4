# ==============================
# Environment
# ==============================

ifneq (,$(wildcard .env))
include .env
export
endif

.DEFAULT_GOAL := help

COMPOSE := docker compose
MIGRATIONS_DIR := ./backend/database/migrations

# PostgreSQL connection for migration from host
MIGRATE_DATABASE_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

SEED_CMD ?= go run ./backend/cmd/seed

# ==============================
# Development
# ==============================

.PHONY: dev air

dev:
	go run .

air:
	air -c .air.toml


# ==============================
# Docker
# ==============================

.PHONY: app ngrok db-on db-off db-del

# Run all services
app:
	$(COMPOSE) up --build

# Run database only
db-on:
	$(COMPOSE) up -d db

# Stop database container
db-off:
	$(COMPOSE) stop db

# Delete containers, volumes, and local application image
# PostgreSQL base image is intentionally preserved.
db-del:
	$(COMPOSE) down --volumes --remove-orphans
	@if docker image inspect hotelku-app:local >/dev/null 2>&1; then \
		docker image rm hotelku-app:local; \
	else \
		echo "Image hotelku-app:local tidak ditemukan, dilewati."; \
	fi
# Run application with ngrok tunnel
ngrok:
	$(COMPOSE) up --build ngrok

# ==============================
# Database Migration
# ==============================

.PHONY: migrate-up migrate-down migrate-create seed

# Apply all available migrations
migrate-up:
	migrate -path "$(MIGRATIONS_DIR)" \
		-database "$(MIGRATE_DATABASE_URL)" up

# Rollback migrations
# Usage: make migrate-down n=1
n ?= 1

migrate-down:
	@if ! echo "$(n)" | grep -Eq '^[1-9][0-9]*$$'; then \
		echo "Error: n must be a positive integer"; \
		exit 1; \
	fi
	migrate -path "$(MIGRATIONS_DIR)" \
		-database "$(MIGRATE_DATABASE_URL)" down $(n)

# Create new migration
# Usage: make migrate name=create_users
migrate:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make migrate name=create_users"; \
		exit 1; \
	fi
	migrate create -ext sql -dir "$(MIGRATIONS_DIR)" -seq "$(name)"

seed:
	@$(SEED_CMD)

# ==============================
# Help
# ==============================

.PHONY: help

help:
	@echo "Hotelku Commands"
	@echo ""
	@echo "Development:"
	@echo "  make dev                  Run Go application"
	@echo "  make air                  Run application with Air"
	@echo ""
	@echo "Docker:"
	@echo "  make app                  Run all Docker services"
	@echo "  make db-on                Start PostgreSQL only"
	@echo "  make db-off               Stop PostgreSQL"
	@echo "  make db-del               Remove containers and database volume"
	@echo "  make app                  Run all default Docker services"
	@echo ""
	@echo "Migration:"
	@echo "  make migrate-up           Apply all migrations"
	@echo "  make migrate-down n=1     Rollback N migrations"
	@echo "  make migrate name=create_users"
	@echo "  make seed 					seed master data"