# generate go.sum
docker run --rm -v "${PWD}:/app" -w /app golang:1.25 go mod tidy
