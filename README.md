# Music Social App - Backend Setup

## 🚀 Quick Start

### Prerequisites
- Go 1.25+ installed
- MongoDB installed and running
- Git

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/Khangvn20/Music-Social--BE.git
cd Music-Social--BE
```

2. **Install dependencies**
```bash
go mod download
```

3. **Setup environment variables**
```bash
cp .env.example .env
# Edit .env file with your configurations
```

4. **Start MongoDB**
```bash
# If using Docker
docker run -d -p 27017:27017 --name mongodb mongo:latest

# Or start local MongoDB service
mongod
```

5. **Run the application**
```bash
go run cmd/api/main.go
```

The server will start at `http://localhost:8080`

## 📁 Project Structure

```
backend/
├── cmd/
│   └── api/                    # Application entry point
│       └── main.go
├── internal/
│   ├── domain/                 # Domain Layer (Business Logic)
│   │   ├── entity/            # Business Entities
│   │   ├── error/             # Domain Errors
│   │   ├── repository/        # Repository Interfaces
│   │   ├── service/           # Domain Services
│   │   └── valueobject/       # Value Objects
│   ├── usecase/               # Use Case Layer
│   │   └── user/
│   │       └── dto/
│   ├── interface/             # Interface Layer
│   │   └── http/
│   │       ├── handler/       # HTTP Handlers
│   │       ├── middleware/    # Middlewares
│   │       └── router/        # Routes
│   └── infrastructure/        # Infrastructure Layer
│       ├── config/            # Configuration
│       └── database/          # Database
│           └── mongodb/
├── docs/                      # Documentation
├── .env                       # Environment variables
├── .env.example              # Example environment file
├── go.mod                    # Go modules
└── README.md
```

## 🏗️ Architecture

This project follows **Clean Architecture** principles:

- **Domain Layer**: Core business logic (independent)
- **Use Case Layer**: Application-specific business rules
- **Interface Layer**: HTTP handlers, controllers
- **Infrastructure Layer**: External dependencies (DB, APIs)

## 🔌 API Endpoints

### Health Check
```
GET /health - Server health check
GET /api/v1/ping - API availability check
```

### User Management (Coming Soon)
```
POST /api/v1/auth/register - User registration
POST /api/v1/auth/login - User login
GET /api/v1/users/:id - Get user profile
```

## ⚙️ Configuration

Key environment variables in `.env`:

```env
# Server
SERVER_PORT=8080
SERVER_HOST=localhost
GIN_MODE=debug

# MongoDB
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=music_social_db

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRATION=24h
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/domain/entity/...
```

## 📦 Build

```bash
# Build binary
go build -o bin/server cmd/api/main.go

# Run binary
./bin/server
```

## 🐳 Docker

```bash
# Build Docker image
docker build -t music-social-api .

# Run with Docker Compose
docker-compose up
```

## 📝 Development

### Code Generation Rules

Before generating code, always read `Rule.md` for Clean Architecture guidelines.

### Adding New Features

1. Define entity in `internal/domain/entity/`
2. Create repository interface in `internal/domain/repository/`
3. Implement use case in `internal/usecase/`
4. Create handler in `internal/interface/http/handler/`
5. Add routes in `internal/interface/http/router/`

## 🤝 Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## 📄 License

This project is licensed under the MIT License.

## 👥 Team

- Backend Developer: [Your Name]
- Database: MongoDB
- Framework: Gin (Go)

## 🔗 Links

- [Documentation](./docs/)
- [Database Schema](./docs/database-schema.dbml)
- [API Endpoints](./docs/api-endpoints.md)
