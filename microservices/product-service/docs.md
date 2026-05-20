# generate go.sum
docker run --rm -v "${PWD}:/app" -w /app golang:1.25 go mod tidy

# build dev
make dev-build

# build prod
make prod-build