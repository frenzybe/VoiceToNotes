#!/bin/bash
set -e

# Change to user-service directory
SCRIPT_DIR=$(dirname "$0")
cd "$SCRIPT_DIR"

# Add GOPATH/bin to PATH for protoc plugins
export PATH="$(go env GOPATH)/bin:$PATH"

# Define plugin paths (assuming they are in GOPATH/bin or system PATH)
PROTOC_GEN_GO_PATH=$(command -v protoc-gen-go)
PROTOC_GEN_GO_GRPC_PATH=$(command -v protoc-gen-go-grpc)
PROTOC_GEN_VALIDATE_PATH=$(command -v protoc-gen-validate)

if [ -z "$PROTOC_GEN_GO_PATH" ]; then
    echo "Error: protoc-gen-go not found in PATH. Please install it: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest"
    exit 1
fi
if [ -z "$PROTOC_GEN_GO_GRPC_PATH" ]; then
    echo "Error: protoc-gen-go-grpc not found in PATH. Please install it: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest"
    exit 1
fi
if [ -z "$PROTOC_GEN_VALIDATE_PATH" ]; then
    echo "Error: protoc-gen-validate not found in PATH. Please install it: go install github.com/envoyproxy/protoc-gen-validate@latest"
    exit 1
fi

echo "Generating gRPC and validation code for user-service..."

# Create output directory
mkdir -p pkg

protoc -I ../proto-definitions -I ../proto-definitions/third_party \
       --plugin=protoc-gen-go="$PROTOC_GEN_GO_PATH" \
       --plugin=protoc-gen-go-grpc="$PROTOC_GEN_GO_GRPC_PATH" \
       --plugin=protoc-gen-validate="$PROTOC_GEN_VALIDATE_PATH" \
       --go_out=pkg --go_opt=module=user-service/pkg \
       --go-grpc_out=pkg --go-grpc_opt=module=user-service/pkg \
       --validate_out=lang=go:pkg \
       --validate_opt=paths=source_relative \
       ../proto-definitions/user_service/user_service.proto

echo "gRPC and validation code generation for user-service completed."

# Clean up Go modules and format code
go mod tidy
go fmt ./...

cd ..

echo "user-service build.sh completed successfully."