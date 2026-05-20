# generate go.sum
docker run --rm -v "${PWD}:/app" -w /app golang:1.25 go mod tidy

# generate proto archive
docker run --rm --dns 8.8.8.8 --dns 1.1.1.1 -v "${PWD}:/workspace" -w /workspace golang:1.25 sh -c "apt-get update && apt-get install -y protobuf-compiler && go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest && export PATH=$PATH:/go/bin && protoc --go_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. internal/pb/inventory.proto"