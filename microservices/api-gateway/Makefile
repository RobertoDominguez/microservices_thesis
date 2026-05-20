COMPOSE=docker compose
COMPOSE_DEV=docker compose -f docker-compose.dev.yml

.PHONY: help dev dev-build prod prod-build down down-v restart ps logs logs-all \
	health health-all seed test-flow shell-gateway shell-auth shell-product \
	shell-inventory shell-order shell-notification db-auth db-products db-inventory \
	db-orders db-notifications tidy-all reset-db rabbitmq

help:
	@echo "Comandos disponibles:"
	@echo "  make dev-build          Reconstruye y levanta todos los microservicios en desarrollo"
	@echo "  make prod-build         Reconstruye y levanta todos los microservicios en producción"
	@echo "  make down               Detiene contenedores"
	@echo "  make down-v             Detiene contenedores y elimina volúmenes"
	@echo "  make restart            Reinicia servicios principales"
	@echo "  make ps                 Lista contenedores"
	@echo "  make logs-all           Muestra logs de todos los servicios"
	@echo "  make health             Prueba API Gateway"
	@echo "  make health-all         Prueba todos los /health"
	@echo "  make seed               Carga datos de prueba"
	@echo "  make test-flow          Ejecuta flujo funcional completo"
	@echo "  make reset-db           Borra volúmenes, reconstruye y carga seed"
	@echo "  make rabbitmq           Muestra URL de RabbitMQ management"
	@echo "  make tidy-all           Ejecuta go mod tidy en servicios Go"
	@echo "  make monitoring         Muestra URLs de Prometheus y Grafana"

dev:
	$(COMPOSE_DEV) up

dev-build:
	$(COMPOSE_DEV) up --build

prod:
	$(COMPOSE) up

prod-build:
	$(COMPOSE) up --build

down:
	$(COMPOSE_DEV) down || true
	$(COMPOSE) down || true

down-v:
	$(COMPOSE_DEV) down -v || true
	$(COMPOSE) down -v || true

restart:
	$(COMPOSE_DEV) restart api-gateway auth-service product-service inventory-service order-service notification-service

ps:
	$(COMPOSE_DEV) ps

logs:
	$(COMPOSE_DEV) logs -f api-gateway

logs-all:
	$(COMPOSE_DEV) logs -f api-gateway auth-service product-service inventory-service order-service notification-service rabbitmq

health:
	curl http://localhost:8080/health

health-all:
	@echo "API Gateway:" && curl -s http://localhost:8080/health && echo ""
	@echo "Auth:" && curl -s http://localhost:8081/health && echo ""
	@echo "Product:" && curl -s http://localhost:8082/health && echo ""
	@echo "Inventory:" && curl -s http://localhost:8083/health && echo ""
	@echo "Order:" && curl -s http://localhost:8084/health && echo ""
	@echo "Notification:" && curl -s http://localhost:8085/health && echo ""

seed:
	./scripts/seed-test-data.sh

test-flow:
	./scripts/test-flow.sh

reset-db:
	$(COMPOSE_DEV) down -v
	$(COMPOSE_DEV) up --build -d
	@echo "Waiting services..."
	@sleep 15
	./scripts/seed-test-data.sh

rabbitmq:
	@echo "RabbitMQ Management:"
	@echo "URL: http://localhost:15672"
	@echo "User: ecommerce"
	@echo "Password: secret"

shell-gateway:
	$(COMPOSE_DEV) exec api-gateway sh

shell-auth:
	$(COMPOSE_DEV) exec auth-service sh

shell-product:
	$(COMPOSE_DEV) exec product-service sh

shell-inventory:
	$(COMPOSE_DEV) exec inventory-service sh

shell-order:
	$(COMPOSE_DEV) exec order-service sh

shell-notification:
	$(COMPOSE_DEV) exec notification-service sh

db-auth:
	$(COMPOSE_DEV) exec auth-postgres psql -U ecommerce -d auth_db

db-products:
	$(COMPOSE_DEV) exec product-postgres psql -U ecommerce -d products_db

db-inventory:
	$(COMPOSE_DEV) exec inventory-postgres psql -U ecommerce -d inventory_db

db-orders:
	$(COMPOSE_DEV) exec order-postgres psql -U ecommerce -d orders_db

db-notifications:
	$(COMPOSE_DEV) exec notification-postgres psql -U ecommerce -d notifications_db

tidy-all:
	$(COMPOSE_DEV) run --rm auth-service go mod tidy
	$(COMPOSE_DEV) run --rm product-service go mod tidy
	$(COMPOSE_DEV) run --rm inventory-service go mod tidy
	$(COMPOSE_DEV) run --rm order-service go mod tidy
	$(COMPOSE_DEV) run --rm notification-service go mod tidy
	$(COMPOSE_DEV) run --rm api-gateway go mod tidy

prometheus:
	@echo "Prometheus: http://localhost:9090"

grafana:
	@echo "Grafana: http://localhost:3000"
	@echo "User: admin"
	@echo "Password: admin"

monitoring:
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana: http://localhost:3000"
	@echo "Grafana user/password: admin/admin"