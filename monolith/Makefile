APP_NAME=ecommerce-monolith
COMPOSE=docker compose
COMPOSE_DEV=docker compose -f docker-compose.dev.yml
IMAGE_NAME=ecommerce-monolith:latest

.PHONY: help dev dev-build prod prod-build down down-v logs ps restart clean \
	shell db-shell test health seed reset-db build-image

help:
	@echo "Comandos disponibles:"
	@echo "  make dev          Levanta entorno de desarrollo con Dockerfile.dev"
	@echo "  make dev-build    Reconstruye y levanta entorno de desarrollo"
	@echo "  make prod         Levanta entorno de producción con Dockerfile multi-stage"
	@echo "  make prod-build   Reconstruye y levanta entorno de producción"
	@echo "  make down         Detiene contenedores"
	@echo "  make down-v       Detiene contenedores y elimina volúmenes"
	@echo "  make logs         Muestra logs del monolito"
	@echo "  make ps           Lista contenedores activos"
	@echo "  make restart      Reinicia el monolito"
	@echo "  make shell        Entra al contenedor del monolito"
	@echo "  make db-shell     Entra a PostgreSQL"
	@echo "  make test         Ejecuta tests de Go dentro del contenedor"
	@echo "  make health       Prueba endpoint /health"
	@echo "  make reset-db     Reinicia base de datos y vuelve a cargar seed"
	@echo "  make build-image  Construye imagen Docker de producción"

dev:
	$(COMPOSE_DEV) up

dev-build:
	$(COMPOSE_DEV) up --build

prod:
	$(COMPOSE) up

prod-build:
	$(COMPOSE) up --build

down:
	$(COMPOSE) down
	$(COMPOSE_DEV) down || true

down-v:
	$(COMPOSE) down -v
	$(COMPOSE_DEV) down -v || true

logs:
	$(COMPOSE) logs -f monolith

logs-dev:
	$(COMPOSE_DEV) logs -f monolith

ps:
	$(COMPOSE) ps

restart:
	$(COMPOSE) restart monolith

restart-dev:
	$(COMPOSE_DEV) restart monolith

shell:
	$(COMPOSE_DEV) exec monolith sh

shell-prod:
	$(COMPOSE) exec monolith sh

db-shell:
	$(COMPOSE) exec postgres psql -U ecommerce -d ecommerce_db

db-shell-dev:
	$(COMPOSE_DEV) exec postgres psql -U ecommerce -d ecommerce_db

test:
	$(COMPOSE_DEV) run --rm monolith go test ./...

tidy:
	$(COMPOSE_DEV) run --rm monolith go mod tidy

download:
	$(COMPOSE_DEV) run --rm monolith go mod download

health:
	curl http://localhost:8080/health

reset-db:
	$(COMPOSE) down -v
	$(COMPOSE) up --build

reset-db-dev:
	$(COMPOSE_DEV) down -v
	$(COMPOSE_DEV) up --build

build-image:
	docker build -t $(IMAGE_NAME) .

clean:
	$(COMPOSE) down -v --remove-orphans
	$(COMPOSE_DEV) down -v --remove-orphans || true
	docker system prune -f