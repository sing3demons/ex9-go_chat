# Chat Backend

A real-time chat application backend built with Go, MongoDB, and Redis.

## Features

- 🔐 JWT Authentication with JWKS (JSON Web Key Set)
- 💬 Real-time messaging with WebSocket
- 🏠 Room management and moderation
- 📚 Message history and persistence
- 🛡️ Clean architecture with dependency injection
- 🐳 Docker support for development

## Tech Stack

- **Go 1.21** - Backend language
- **Gin** - HTTP web framework
- **Gorilla WebSocket** - WebSocket implementation
- **MongoDB** - Primary database
- **Redis** - Caching and pub/sub
- **JWT with JWKS** - Authentication
- **Docker** - Containerization

## Project Structure

```
chat-backend/
├── cmd/                    # Application entry points
├── internal/               # Private application code
│   ├── domain/            # Business entities
│   ├── service/           # Business logic
│   ├── repository/        # Data access layer
│   ├── cache/             # Cache layer
│   ├── handler/           # HTTP & WebSocket handlers
│   ├── middleware/        # HTTP middleware
│   └── config/            # Configuration
├── pkg/                   # Public libraries
└── scripts/               # Database scripts
```

## Getting Started

### Prerequisites

- Go 1.21+
- Docker & Docker Compose

### Development Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd chat-backend
   ```

2. **Copy environment file**
   ```bash
   cp .env.example .env
   ```

3. **Start services with Docker**
   ```bash
   docker-compose up -d mongodb redis
   ```

4. **Run the application**
   ```bash
   go run cmd/main.go
   ```

5. **Test the health endpoint**
   ```bash
   curl http://localhost:8080/health
   ```

### Full Docker Setup

```bash
# Build and start all services
docker-compose up --build

# Stop services
docker-compose down

# View logs
docker-compose logs -f chat-backend
```

## API Endpoints

### Health Check
- `GET /health` - Health check endpoint

### Authentication (Coming Soon)
- `POST /auth/register` - User registration
- `POST /auth/login` - User login
- `POST /auth/refresh` - Refresh token
- `POST /auth/logout` - User logout
- `GET /.well-known/jwks.json` - JWKS public keys

### WebSocket (Coming Soon)
- `WS /ws` - WebSocket connection for real-time messaging

## Development

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o bin/chat-backend ./cmd
```

### Database Migration
The MongoDB database is automatically initialized with indexes when using Docker Compose.

## Architecture

This project follows Clean Architecture principles:

- **Domain Layer**: Business entities and rules
- **Service Layer**: Business logic and use cases  
- **Repository Layer**: Data access abstractions
- **Handler Layer**: HTTP and WebSocket handlers
- **Infrastructure**: External services (MongoDB, Redis)

## Contributing

1. Follow Go conventions and best practices
2. Write tests for new features
3. Update documentation as needed
4. Use meaningful commit messages

## License

MIT License