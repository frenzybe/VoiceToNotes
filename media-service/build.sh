#!/bin/bash
set -e

# Add GOPATH/bin to PATH for protoc plugins
export PATH="$(go env GOPATH)/bin:$PATH"

# Define plugin paths (assuming they are in GOPATH/bin or system PATH)
PROTOC_GEN_GO_PATH=$(command -v protoc-gen-go)
PROTOC_GEN_GO_GRPC_PATH=$(command -v protoc-gen-go-grpc)

if [ -z "$PROTOC_GEN_GO_PATH" ]; then
    echo "Error: protoc-gen-go not found in PATH. Please install it: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest"
    exit 1
fi
if [ -z "$PROTOC_GEN_GO_GRPC_PATH" ]; then
    echo "Error: protoc-gen-go-grpc not found in PATH. Please install it: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest"
    exit 1
fi

echo "Generating gRPC code for media-service..."

# Create temp proto directory
mkdir -p proto-temp/media_service
cp ../proto-definitions/media_service/media_service.proto proto-temp/media_service/

# Modify go_package in the temporary proto file
sed -i '' 's/option go_package = "media-service\/pkg\/media_service";/option go_package = "media-service\/pkg\/media_service";/' proto-temp/media_service/media_service.proto

protoc -I proto-temp -I ../proto-definitions -I ../proto-definitions/third_party \
       --plugin=protoc-gen-go="$PROTOC_GEN_GO_PATH" \
       --go_out=pkg --go_opt=module=media-service/pkg \
       --plugin=protoc-gen-go-grpc="$PROTOC_GEN_GO_GRPC_PATH" \
       --go-grpc_out=pkg --go-grpc_opt=module=media-service/pkg \
       proto-temp/media_service/media_service.proto

echo "gRPC code generation for media-service completed."

# Clean up temporary proto directory
rm -rf proto-temp

# Clean up Go modules and format code
go mod tidy
go fmt ./...

echo "media-service build.sh completed successfully."