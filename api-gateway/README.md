# API Gateway

The API Gateway is the entry point for all client requests to the VoiceToNotes microservices. It handles routing, authentication, and acts as a facade for the backend gRPC services (User Service, Media Service, etc.).

## Features

*   **Request Routing:** Forwards HTTP requests to the appropriate gRPC backend service.
*   **Authentication & Authorization:** Validates JWT tokens and injects user information into the context for downstream services.
*   **Error Handling:** Translates gRPC errors into standardized HTTP responses.
*   **Centralized API:** Provides a single, unified HTTP API for frontend clients.

## Architecture

The API Gateway is built with Go and uses the [Gin Web Framework](https://gin-gonic.com/docs/) for handling HTTP requests. It communicates with backend services using gRPC.

## API Endpoints

All API endpoints are prefixed with `/api/v1`. Authentication using a JWT `Bearer` token in the `Authorization` header is required for protected routes.

### User Authentication & Management (`/api/v1/auth`, `/api/v1/users`, `/api/v1/account`)

These endpoints interact with the User Service.

| Method | Path                                   | Description                         | Authentication |
| :----- | :------------------------------------- | :---------------------------------- | :------------- |
| `POST` | `/api/v1/auth/register`                | Register a new user                 | No             |
| `POST` | `/api/v1/auth/login`                   | Log in and receive JWT tokens       | No             |
| `POST` | `/api/v1/auth/confirm-registration`    | Confirm user registration           | No             |
| `POST` | `/api/v1/auth/request-password-reset`  | Request a password reset link       | No             |
| `POST` | `/api/v1/auth/confirm-password-reset`  | Confirm password reset with token   | No             |
| `GET`  | `/api/v1/users/:id`                    | Get user details by ID              | Yes            |
| `POST` | `/api/v1/account/email`                | Update user email                   | Yes            |
| `POST` | `/api/v1/account/password`             | Change user password                | Yes            |

### Media Management (`/api/v1/media`)

These endpoints interact with the Media Service.

| Method   | Path                                   | Description                                       | Authentication |
| :------- | :------------------------------------- | :------------------------------------------------ | :------------- |
| `POST`   | `/api/v1/media/upload`                 | Upload a new media file (`multipart/form-data`)   | Yes            |
| `GET`    | `/api/v1/media`                        | Get a paginated list of media records for the user| Yes            |
| `GET`    | `/api/v1/media/:id`                    | Get metadata for a specific media record          | Yes            |
| `DELETE` | `/api/v1/media/:id`                    | Delete a media record and its file                | Yes            |
| `GET`    | `/api/v1/media/:id/download`           | Download a media file                             | Yes            |

### Health Check (`/api/v1/health`)

| Method | Path                     | Description                               | Authentication |
| :----- | :----------------------- | :---------------------------------------- | :------------- |
| `GET`  | `/api/v1/health`         | Check the health status of the API Gateway| No             |

## Configuration

The API Gateway is configured via `config/local.yml` and environment variables. Key configuration parameters include:

*   `HTTPPort`: The port on which the API Gateway listens for HTTP requests.
*   `JWTSecret`: The secret key used to validate JWT tokens. This **must** match the secret used by the User Service.
*   `UserServiceGRPCHost`, `UserServiceGRPCPort`: Address of the User Service gRPC endpoint.
*   `MediaServiceGRPCHost`, `MediaServiceGRPCPort`: Address of the Media Service gRPC endpoint.

## Building and Running

### Prerequisites

*   Go (version 1.25.3 or later)
*   `protoc` (Protocol Buffers compiler)
*   `protoc-gen-go` and `protoc-gen-go-grpc` plugins
*   Docker and Docker Compose (for running the entire project)

### Build

To build the API Gateway, navigate to the `api-gateway` directory and run the `build.sh` script:

```bash
cd api-gateway
./build.sh
```

This script will generate the necessary gRPC client code and compile the application.

### Run (Development)

The API Gateway can be run directly:

```bash
cd api-gateway
go run main.go
```

Or as part of the Docker Compose setup for the entire project.

### Run (Docker Compose)

The API Gateway is part of the `docker-compose.yml` setup. Ensure your `.env` file is configured correctly, then run:

```bash
docker-compose up --build api-gateway
```

---
