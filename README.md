# Identity Service

A Go-based, multi-tenant Identity Service for secure authentication and Role-Based Access Control (RBAC). Supports Email/Phone/Username login, JWT issuance, and Redis caching. Exposes HTTP (Gin) and gRPC APIs. Modular design inspired by Kubernetes, ready for microservices like notification/mail, with API Gateway support. Ideal for learning Go microservices.

## 🚀 Features

- **Multi-Credential Authentication**: Login with email, phone, or username
- **Secure Password Hashing**: Using bcrypt with salt
- **JWT Token Management**: Secure token generation and validation
- **Role-Based Access Control (RBAC)**: Flexible permission system
- **PostgreSQL Database**: Robust data persistence with GORM
- **Clean Architecture**: Well-structured, testable codebase
- **Docker Support**: Containerized deployment
- **Comprehensive Testing**: Unit tests with mocking
- **API Documentation**: OpenAPI/Swagger ready

## 📋 Prerequisites

- Go 1.23.4 or higher
- PostgreSQL 15 or higher
- Redis 7 or higher (for future caching)
- Docker & Docker Compose (optional)

## 🛠️ Quick Start

### Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd identity-service
   ```

2. **Start the services**
   ```bash
   docker-compose up -d
   ```

3. **Verify the services**
   ```bash
   docker-compose ps
   ```

4. **Test the API**
   ```bash
   # Signup a new user
   curl -X POST http://localhost:8080/v1/auth/signup \
     -H "Content-Type: application/json" \
     -d '{
       "email": "user@example.com",
       "password": "securepassword123",
       "first_name": "John",
       "last_name": "Doe"
     }'

   # Login
   curl -X POST http://localhost:8080/v1/auth/login \
     -H "Content-Type: application/json" \
     -d '{
       "email": "user@example.com",
       "password": "securepassword123"
     }'
   ```

### Manual Setup

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up PostgreSQL**
   ```bash
   # Using Docker
   docker run --name identity-postgres \
     -e POSTGRES_DB=identity \
     -e POSTGRES_USER=postgres \
     -e POSTGRES_PASSWORD=postgres \
     -p 5432:5432 \
     -d postgres:15
   ```

3. **Update configuration**
   ```bash
   # Edit configs/configs.yaml with your database settings
   ```

4. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

## 📁 Project Structure

```
identity-service/
├── cmd/                    # Application entry points
│   └── server/            # Main server application
├── internal/              # Private application code
│   ├── auth/              # Authentication business logic
│   ├── config/            # Configuration management
│   ├── db/                # Database layer
│   ├── models/            # Data models
│   └── server/            # HTTP server setup
├── api/                   # API definitions
├── configs/              # Configuration files
├── scripts/              # Database scripts
├── tests/                # Test files
├── Dockerfile            # Container configuration
├── docker-compose.yml    # Development environment
├── Makefile              # Build and development tasks
└── README.md             # This file
```

## 🔧 Development

### Available Make Commands

```bash
# Build the application
make build

# Run the application
make run

# Run with hot reload (requires air)
make dev

# Run tests
make test

# Run tests with coverage
make test-coverage

# Format code
make fmt

# Run linter
make lint

# Run security scan
make security

# Setup development environment
make setup

# Show all available commands
make help
```

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/auth/signup` | User registration |
| POST | `/v1/auth/login` | User authentication |

### Configuration

The application uses YAML configuration:

```yaml
server:
  port: 8080
database:
  url: "postgres://postgres:postgres@localhost:5432/identity"
redis:
  addr: "localhost:6379"
jwt:
  secret: "your-secret-key"
  expiry: 900 # 15 minutes
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./internal/auth -v

# Run benchmarks
go test -bench=. ./...
```

## 🔒 Security Features

- **Password Hashing**: bcrypt with salt
- **JWT Tokens**: HMAC-SHA256 signing
- **Input Validation**: Struct-based validation
- **SQL Injection Protection**: GORM parameterized queries
- **CORS Ready**: Configurable CORS headers
- **Rate Limiting Ready**: Middleware support

## 🚀 Deployment

### Docker

```bash
# Build image
docker build -t identity-service .

# Run container
docker run -p 8080:8080 identity-service
```

### Kubernetes

```bash
# Apply Kubernetes manifests
kubectl apply -f k8s/
```

## 📈 Monitoring

The service includes health check endpoints and is ready for:

- Prometheus metrics
- Distributed tracing
- Structured logging
- Error tracking

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run the test suite
6. Submit a pull request

## 📝 License

This project is licensed under the terms specified in the LICENSE file.

## 🆘 Support

For questions and support:

- Create an issue in the repository
- Check the documentation in `PROJECT_STRUCTURE.md`
- Review the code comments for implementation details

## 🔮 Roadmap

- [ ] Email verification
- [ ] Password reset functionality
- [ ] Two-factor authentication
- [ ] OAuth integration
- [ ] gRPC API endpoints
- [ ] Redis session caching
- [ ] API rate limiting
- [ ] OpenAPI documentation
- [ ] Kubernetes manifests
- [ ] CI/CD pipeline 
