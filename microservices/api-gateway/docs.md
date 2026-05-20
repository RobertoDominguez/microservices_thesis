# generate go.sum
docker run --rm -v "${PWD}:/app" -w /app golang:1.25 go mod tidy

# build dev
make dev-build

# build prod
make prod-build

# build stop
make down


# test flow
cd microservices/api-gateway
make reset-db
make health-all
make seed
make test-flow
make logs-all

# endpoints
API Gateway: http://localhost:8080
Prometheus:  http://localhost:9090
Grafana:     http://localhost:3000
