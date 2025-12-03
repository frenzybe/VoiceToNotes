# Media Service

The Media Service is responsible for storing, retrieving, and managing media files (e.g., audio recordings). It provides a gRPC API for interaction with other microservices, such as the API Gateway.

## Features

*   **Media Upload:** Supports streaming uploads of media files.
*   **Media Download:** Supports streaming downloads of media files.
*   **Media Management:** Provides functionality to list, retrieve metadata, and delete media records.
*   **MinIO Integration:** Uses MinIO for scalable object storage.
*   **PostgreSQL Integration:** Stores media metadata in a PostgreSQL database.

## Architecture

The Media Service is built with Go and implements a gRPC server. It interacts with MinIO for file storage and PostgreSQL for metadata persistence.

## gRPC API

The Media Service exposes a gRPC API. The service definition can be found in `proto-definitions/media_service/media_service.proto`.

### Methods

*   `UploadMedia (stream UploadMediaRequest) returns (UploadMediaResponse)`: Uploads a media file.
*   `GetMediaList (GetMediaListRequest) returns (GetMediaListResponse)`: Retrieves a paginated list of media records for a user.
*   `GetMediaRecord (GetMediaRecordRequest) returns (MediaRecord)`: Retrieves metadata for a single media record.
*   `DeleteMediaRecord (DeleteMediaRecordRequest) returns (DeleteMediaRecordResponse)`: Deletes a media record and its associated file.
*   `DownloadMedia (DownloadMediaRequest) returns (stream DownloadMediaResponse)`: Downloads a media file.

## Configuration

The Media Service is configured via `config/local.yml` and environment variables. Key configuration parameters include:

*   `GRPC.Port`: The port on which the gRPC server listens.
*   `Database.DSN`: PostgreSQL connection string.
*   `MinIO.Endpoint`, `MinIO.AccessKey`, `MinIO.SecretKey`, `MinIO.Bucket`: MinIO connection details.
*   `JWT.Secret`: The secret key used for validating JWT tokens passed in gRPC context metadata. This **must** match the secret used by the API Gateway.

## Building and Running

### Prerequisites

*   Go (version 1.25.3 or later)
*   `protoc` (Protocol Buffers compiler)
*   `protoc-gen-go` and `protoc-gen-go-grpc` plugins
*   Docker and Docker Compose (for running the entire project)

### Build

To build the Media Service, navigate to the `media-service` directory and run the `build.sh` script:

```bash
cd media-service
./build.sh
```

This script will generate the necessary gRPC code and compile the application.

### Run (Development)

The Media Service can be run directly:

```bash
cd media-service
go run main.go
```

Or as part of the Docker Compose setup for the entire project.

### Run (Docker Compose)

The Media Service is part of the `docker-compose.yml` setup. Ensure your `.env` file is configured correctly, then run:

```bash
docker-compose up --build media-service
```

---
