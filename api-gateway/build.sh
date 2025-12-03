#!/bin/bash
set -e

# Change to api-gateway directory
SCRIPT_DIR=$(dirname "$0")
cd "$SCRIPT_DIR"

echo "Current directory: $(pwd)" # Debugging line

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

echo "Generating gRPC code for api-gateway..."

# Create temp proto directory and copy necessary proto files
mkdir -p proto-temp/user_service
cp ../proto-definitions/user_service/user_service.proto proto-temp/user_service/

mkdir -p proto-temp/media_service
cp ../proto-definitions/media_service/media_service.proto proto-temp/media_service/

mkdir -p proto-temp/google/api
cp ../proto-definitions/third_party/google/api/annotations.proto proto-temp/google/api/
cp ../proto-definitions/third_party/google/api/http.proto proto-temp/google/api/

# Modify go_package in the temporary proto files
sed -i '' 's/option go_package = "user-service\/pkg\/user_service";/option go_package = "api-gateway\/pkg\/user_service";/' proto-temp/user_service/user_service.proto
sed -i '' 's/option go_package = "media-service\/pkg\/media_service";/option go_package = "api-gateway\/pkg\/media_service";/' proto-temp/media_service/media_service.proto

protoc -I proto-temp -I ../proto-definitions -I ../proto-definitions/third_party \
       --plugin=protoc-gen-go="$PROTOC_GEN_GO_PATH" \
       --go_out=pkg --go_opt=module=api-gateway/pkg \
       --plugin=protoc-gen-go-grpc="$PROTOC_GEN_GO_GRPC_PATH" \
       --go-grpc_out=pkg --go-grpc_opt=module=api-gateway/pkg \
       proto-temp/user_service/user_service.proto \
       proto-temp/media_service/media_service.proto

echo "gRPC code generation for api-gateway completed."

# Clean up temporary proto directory
rm -rf proto-temp

# Clean up Go modules and format code
go mod tidy
go fmt ./...

cd ..

echo "api-gateway build.sh completed successfully."
