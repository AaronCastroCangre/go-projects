# WebSocket Notification App

A real-time notification system built with Go, featuring WebSocket communication, RESTful API, and hexagonal architecture.

[![CI](https://github.com/jdiestra/websocket-notification-app/actions/workflows/ci.yml/badge.svg)](https://github.com/jdiestra/websocket-notification-app/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Installation](#installation)
  - [Running the Application](#running-the-application)
- [API Documentation](#api-documentation)
  - [REST Endpoints](#rest-endpoints)
  - [WebSocket](#websocket)
- [Configuration](#configuration)
- [Testing](#testing)
- [Deployment](#deployment)
  - [Docker](#docker)
  - [Kubernetes](#kubernetes)
  - [HTTPS/SSL](#httpsssl)
- [Development](#development)
- [Contributing](#contributing)
- [License](#license)

## Features

- **Real-time Notifications** - Push notifications via WebSocket
- **RESTful API** - Full CRUD operations for notifications
- **Hexagonal Architecture** - Clean separation of concerns
- **In-memory Storage** - Fast, easily swappable to any database
- **Structured Logging** - JSON logging with zerolog
- **OpenAPI 3.0 Documentation** - Interactive Swagger UI & ReDoc
- **Comprehensive Testing** - Unit tests with high coverage
- **Docker Ready** - Containerized deployment
- **CI/CD Pipeline** - GitHub Actions workflow

## Architecture

This project follows **Hexagonal Architecture** (Ports & Adapters):

```
┌─────────────────────────────────────────────────────────────────┐
│                        INPUT ADAPTERS                           │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐              │
│  │   HTTP API  │  │  WebSocket  │  │    gRPC     │              │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘              │
│         │                │                │                     │
│         └────────────────┼────────────────┘                     │
│                          ▼                                      │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │                    INPUT PORTS                            │  │
│  │              (Service Interfaces)                         │  │
│  └────────────────────────┬─────────────────────────────────┘  │
│                           │                                     │
│  ┌────────────────────────▼─────────────────────────────────┐  │
│  │                      CORE DOMAIN                          │  │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐          │  │
│  │  │  Entities  │  │  Services  │  │   Errors   │          │  │
│  │  └────────────┘  └────────────┘  └────────────┘          │  │
│  └────────────────────────┬─────────────────────────────────┘  │
│                           │                                     │
│  ┌────────────────────────▼─────────────────────────────────┐  │
│  │                   OUTPUT PORTS                            │  │
│  │            (Repository Interfaces)                        │  │
│  └────────────────────────┬─────────────────────────────────┘  │
│                           │                                     │
│         ┌─────────────────┼─────────────────┐                  │
│         ▼                 ▼                 ▼                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐            │
│  │   Memory    │  │ PostgreSQL  │  │    Redis    │            │
│  └─────────────┘  └─────────────┘  └─────────────┘            │
│                       OUTPUT ADAPTERS                          │
└─────────────────────────────────────────────────────────────────┘
```

## Project Structure

```
websocket-notification-app/
├── apps/
│   └── server/                      # Go notification server
│       ├── cmd/
│       │   └── server/
│       │       └── main.go          # Application entry point
│       ├── internal/
│       │   ├── core/                # Domain layer
│       │   │   ├── domain/          # Entities, value objects
│       │   │   ├── ports/           # Input/Output interfaces
│       │   │   │   ├── input/       # Service interfaces
│       │   │   │   └── output/      # Repository interfaces
│       │   │   └── services/        # Business logic
│       │   ├── adapters/            # Implementation layer
│       │   │   ├── input/
│       │   │   │   ├── http/        # REST API handlers
│       │   │   │   └── websocket/   # WebSocket hub
│       │   │   └── output/
│       │   │       └── memory/      # In-memory repositories
│       │   └── infrastructure/      # Technical concerns
│       │       ├── config/          # Configuration loading
│       │       ├── logger/          # Structured logging
│       │       └── validator/       # Request validation
│       ├── pkg/
│       │   └── apierror/            # API error responses
│       ├── docs/                    # OpenAPI specification
│       ├── postman/                 # Postman collection
│       ├── go.mod
│       ├── go.sum
│       ├── Makefile
│       ├── .env.example
│       └── .env
├── packages/                        # Shared packages (future)
├── deployments/
│   ├── docker/
│   │   ├── Dockerfile.server
│   │   └── docker-compose.yml
│   └── k8s/                         # Kubernetes manifests
├── scripts/                         # Utility scripts
├── docs/                            # Project documentation
├── .github/
│   └── workflows/
│       └── ci.yml                   # CI/CD pipeline
├── Makefile                         # Root Makefile
├── README.md
└── .gitignore
```

## Getting Started

### Prerequisites

- **Go 1.24+** - [Download](https://go.dev/dl/)
- **Make** - Build automation
- **Docker** (optional) - For containerized deployment

### Installation

```bash
# Clone the repository
git clone https://github.com/jdiestra/websocket-notification-app.git
cd websocket-notification-app

# Install dependencies
make server-deps
```

### Running the Application

#### Using Make (Recommended)

```bash
# From root directory
make server-run

# Or with hot reload (requires air)
make server-dev
```

#### Using Go directly

```bash
cd apps/server
go run ./cmd/server/main.go
```

#### Using Docker

```bash
make docker-build
make docker-run
```

The server will start at `http://localhost:8080`

## API Documentation

### Interactive Documentation

| Interface | URL |
|-----------|-----|
| Swagger UI | http://localhost:8080/docs |
| ReDoc | http://localhost:8080/docs/redoc |
| OpenAPI Spec | http://localhost:8080/docs/openapi.yaml |

### REST Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Health check |
| `GET` | `/api/v1/notifications` | List all notifications |
| `GET` | `/api/v1/notifications?user_id={id}` | List notifications by user |
| `GET` | `/api/v1/notifications/{id}` | Get notification by ID |
| `POST` | `/api/v1/notifications` | Create notification |
| `PATCH` | `/api/v1/notifications/{id}/read` | Mark as read |
| `DELETE` | `/api/v1/notifications/{id}` | Delete notification |

#### Create Notification

```bash
curl -X POST http://localhost:8080/api/v1/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "title": "New Message",
    "body": "You have a new notification",
    "type": "info",
    "user_id": "user123"
  }'
```

**Response:**
```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "New Message",
    "body": "You have a new notification",
    "type": "info",
    "user_id": "user123",
    "read": false,
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-01T00:00:00Z"
  }
}
```

#### Notification Types

| Type | Description |
|------|-------------|
| `info` | Informational messages |
| `warning` | Warning alerts |
| `error` | Error notifications |
| `success` | Success confirmations |

### WebSocket

#### Connection

```
ws://localhost:8080/ws?user_id=user123
```

#### JavaScript Example

```javascript
const ws = new WebSocket('ws://localhost:8080/ws?user_id=user123');

ws.onopen = () => {
  console.log('Connected to notification server');

  // Subscribe to notifications (optional, can use query param)
  ws.send(JSON.stringify({
    type: 'subscribe',
    payload: { user_id: 'user123' }
  }));
};

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);

  if (message.type === 'notification') {
    console.log('New notification:', message.payload);
    // Handle notification display
  }
};

ws.onclose = () => {
  console.log('Disconnected from server');
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
};
```

#### Message Format

**Incoming Notification:**
```json
{
  "type": "notification",
  "payload": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "New Message",
    "body": "You have a new notification",
    "type": "info",
    "user_id": "user123",
    "read": false,
    "created_at": "2025-01-01T00:00:00Z"
  }
}
```

**Subscribe Message:**
```json
{
  "type": "subscribe",
  "payload": {
    "user_id": "user123"
  }
}
```

## Configuration

Configuration is managed via environment variables. Copy `.env.example` to `.env`:

```bash
cp apps/server/.env.example apps/server/.env
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_HOST` | `0.0.0.0` | Server bind address |
| `SERVER_PORT` | `8080` | Server port |
| `SERVER_READ_TIMEOUT` | `15s` | HTTP read timeout |
| `SERVER_WRITE_TIMEOUT` | `15s` | HTTP write timeout |
| `SERVER_IDLE_TIMEOUT` | `60s` | HTTP idle timeout |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `LOG_FORMAT` | `json` | Log format (json, console) |
| `WEBSOCKET_READ_BUFFER_SIZE` | `1024` | WebSocket read buffer |
| `WEBSOCKET_WRITE_BUFFER_SIZE` | `1024` | WebSocket write buffer |
| `WEBSOCKET_PONG_WAIT` | `60s` | WebSocket pong timeout |
| `WEBSOCKET_PING_PERIOD` | `54s` | WebSocket ping interval |
| `WEBSOCKET_MAX_MESSAGE_SIZE` | `512` | Max message size (bytes) |

## Testing

```bash
# Run all tests
make server-test

# Run tests with coverage
make server-test-coverage

# Run tests with race detection
cd apps/server && go test -race ./...
```

### Test Coverage

```bash
make server-test-coverage
# Coverage report: apps/server/coverage.html
```

## Deployment

### Docker

#### Build Image

```bash
make docker-build
```

#### Run with Docker Compose

```bash
make docker-run
```

#### Stop Containers

```bash
make docker-down
```

### Kubernetes

Kubernetes manifests are located in `deployments/k8s/` (coming soon).

### HTTPS/SSL

#### Option 1: SSL Termination at Load Balancer (Recommended)

```
┌──────────┐     HTTPS      ┌──────────────┐     HTTP      ┌──────────┐
│  Client  │ ─────────────► │ Load Balancer│ ────────────► │  Server  │
│          │                │   (SSL/TLS)  │   (internal)  │  :8080   │
└──────────┘                └──────────────┘               └──────────┘
```

**Recommended for:**
- AWS ALB/ELB
- Nginx reverse proxy
- Traefik
- Cloudflare

**Nginx Example:**
```nginx
server {
    listen 443 ssl;
    server_name api.example.com;

    ssl_certificate /etc/ssl/certs/cert.pem;
    ssl_certificate_key /etc/ssl/private/key.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

#### Option 2: Application-Level TLS

For end-to-end encryption, TLS can be configured at the application level (contact maintainers for implementation).

## Development

### Available Commands

```bash
# Root level commands
make help                    # Show all commands
make build                   # Build all applications
make test                    # Test all applications
make clean                   # Clean all artifacts
make lint                    # Lint all code
make fmt                     # Format all code

# Server commands
make server-run              # Run server
make server-dev              # Run with hot reload
make server-build            # Build server binary
make server-test             # Run server tests
make server-test-coverage    # Run tests with coverage
make server-deps             # Install dependencies
make server-lint             # Lint server code

# Docker commands
make docker-build            # Build Docker images
make docker-run              # Run with Docker Compose
make docker-down             # Stop containers

# Documentation
make docs                    # Show documentation URLs
```

### Code Style

- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` for formatting
- Use `golangci-lint` for linting

```bash
make fmt
make lint
```

### Adding New Features

1. Define domain entities in `internal/core/domain/`
2. Create port interfaces in `internal/core/ports/`
3. Implement business logic in `internal/core/services/`
4. Create adapters in `internal/adapters/`
5. Write unit tests for each layer

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

Built with Go and WebSockets
