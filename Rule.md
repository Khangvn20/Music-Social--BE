# Music Social App - Clean Architecture Rules

> **⚠️ QUY TẮC BẮT BUỘC CHO AI**: 
> - Trước khi generate bất kỳ code nào, PHẢI đọc kỹ toàn bộ các quy tắc trong file này
> - Tuân thủ nghiêm ngặt Clean Architecture principles và cấu trúc đã định nghĩa
> - Kiểm tra checklist trước khi hoàn thành code generation
> - Không được tự ý thay đổi cấu trúc hoặc vi phạm Dependency Rule

## 📋 Tổng Quan Dự Án
Dự án **Music Social App** được xây dựng theo kiến trúc **Clean Architecture** với ngôn ngữ **Go**, framework **Gin**, và database **MongoDB/PostgreSQL**.

---

## 🏗️ Cấu Trúc Thư Mục

```
backend/
├── cmd/
│   └── api/                    # Entry point của ứng dụng
│       └── main.go
├── internal/
│   ├── domain/                 # Domain Layer (Business Logic Core)
│   │   ├── entity/            # Business Entities
│   │   ├── error/             # Domain Errors
│   │   ├── repository/        # Repository Interfaces
│   │   ├── service/           # Domain Services
│   │   └── valueobject/       # Value Objects
│   ├── usecase/               # Use Case Layer (Application Logic)
│   │   └── user/
│   │       └── dto/           # Data Transfer Objects
│   ├── interface/             # Interface Layer (Controllers, Presenters)
│   │   └── http/
│   │       ├── handler/       # HTTP Handlers
│   │       ├── middleware/    # HTTP Middlewares
│   │       └── router/        # Route Definitions
│   └── infrastructure/        # Infrastructure Layer (External Dependencies)
│       ├── config/            # Configuration
│       └── database/          # Database Implementations
│           └── mongoDb/
└── go.mod
```

---

## 🎯 Nguyên Tắc Clean Architecture

### 1. **Dependency Rule (Quy tắc phụ thuộc)**
- Các layer **bên ngoài** phụ thuộc vào các layer **bên trong**
- Các layer **bên trong** KHÔNG được phụ thuộc vào các layer **bên ngoài**
- Luồng phụ thuộc: `Infrastructure → Interface → UseCase → Domain`

### 2. **Phân Tầng Rõ Ràng**

#### **Domain Layer** (Tầng cốt lõi)
- **Vị trí**: `internal/domain/`
- **Nhiệm vụ**: Chứa business logic thuần túy, không phụ thuộc vào framework hay database
- **Thành phần**:
  - `entity/`: Business entities (User, Post, Song, Playlist, Comment, etc.)
  - `repository/`: Repository interfaces (không implement)
  - `service/`: Domain services (business rules phức tạp)
  - `valueobject/`: Value objects (Email, Password, URL, etc.)
  - `error/`: Domain-specific errors

#### **Use Case Layer** (Tầng ứng dụng)
- **Vị trí**: `internal/usecase/`
- **Nhiệm vụ**: Điều phối business logic, implement use cases cụ thể
- **Thành phần**:
  - Use case interfaces và implementations
  - DTOs (Data Transfer Objects)
  - Input/Output ports

#### **Interface Layer** (Tầng giao diện)
- **Vị trí**: `internal/interface/`
- **Nhiệm vụ**: Xử lý HTTP requests, responses, và các giao diện bên ngoài
- **Thành phần**:
  - `handler/`: HTTP handlers/controllers
  - `middleware/`: Authentication, logging, CORS, etc.
  - `router/`: Route definitions

#### **Infrastructure Layer** (Tầng hạ tầng)
- **Vị trí**: `internal/infrastructure/`
- **Nhiệm vụ**: Implement các dependencies bên ngoài
- **Thành phần**:
  - `database/`: Repository implementations
  - `config/`: Configuration management
  - External services (AWS S3, Redis, etc.)

---

## 📝 Quy Tắc Code Generation

### **1. Entity (Domain Layer)**

**Vị trí**: `internal/domain/entity/`

**Quy tắc**:
- Pure Go structs, không có dependency external
- Chỉ chứa business logic thuần túy
- Không có database tags (bson, json trong struct definition)
- Method names: Business-oriented (VD: `Publish()`, `Archive()`, `AddComment()`)
- Có constructor function `New{EntityName}()`
- Sử dụng `uuid.UUID` cho ID
- Có `CreatedAt` và `UpdatedAt` fields

### **2. Repository Interface (Domain Layer)**

**Vị trí**: `internal/domain/repository/`

**Quy tắc**:
- Chỉ định nghĩa interface, KHÔNG implement
- Method names: CRUD operations (Create, GetByID, Update, Delete, List)
- Return domain entities
- Sử dụng `context.Context` cho mọi method
- Methods chuẩn: `Create()`, `GetByID()`, `Update()`, `Delete()`, `List()`
- Có thể có thêm query methods như `GetByEmail()`, `GetByUsername()`
- List method có `offset` và `limit` parameters

### **3. Value Object (Domain Layer)**

**Vị trí**: `internal/domain/valueobject/`

**Quy tắc**:
- Immutable (private value field)
- Có validation logic trong constructor
- Constructor `New{ValueObject}()` trả về `(*Type, error)`
- Method `String()` để lấy giá trị
- Method `Equals()` để so sánh
- Sử dụng regex hoặc custom validation

### **4. Domain Error (Domain Layer)**

**Vị trí**: `internal/domain/error/`

**Quy tắc**:
- Define custom error type `DomainError` với `Code` và `Message`
- Implement error interface với method `Error()`
- Define các error constants (VD: `ErrUserNotFound`, `ErrInvalidEmail`)
- Error codes: UPPER_SNAKE_CASE
- Error messages: Human-readable

### **5. Use Case (Use Case Layer)**

**Vị trí**: `internal/usecase/{feature}/`

**Quy tắc**:
- Một use case cho một business action
- Struct name: `{Action}{Entity}UseCase` (VD: `CreateUserUseCase`)
- Inject repositories qua constructor `New{UseCase}()`
- Method `Execute(ctx context.Context, input DTO) (output DTO, error)`
- Validate input DTO trước khi xử lý
- Gọi repository để persist data
- Return output DTO từ entity

### **6. DTO (Use Case Layer)**

**Vị trí**: `internal/usecase/{feature}/dto/`

**Quy tắc**:
- Input DTO: 
  - Struct name: `{Action}{Entity}Input`
  - Có JSON tags và Gin binding tags
  - Có method `Validate() error`
- Output DTO:
  - Struct name: `{Entity}Output`
  - Có JSON tags với `omitempty` cho optional fields
  - Có constructor `New{Entity}Output(entity) *Output`
  - Map từ domain entity sang DTO

### **7. HTTP Handler (Interface Layer)**

**Vị trí**: `internal/interface/http/handler/`

**Quy tắc**:
- Struct name: `{Entity}Handler`
- Inject use cases qua constructor `New{Entity}Handler()`
- Method signature: `func (h *Handler) {Action}(c *gin.Context)`
- Flow: Parse request → Call use case → Return response
- Sử dụng `c.ShouldBindJSON()` để parse body
- Handle errors với appropriate HTTP status codes
- Không chứa business logic
- Response format: `gin.H{"error": "message"}` hoặc DTO object

### **8. Repository Implementation (Infrastructure Layer)**

**Vị trí**: `internal/infrastructure/database/{db_type}/`

**Quy tắc**:
- Struct name: `{Entity}Repository{DBType}` (VD: `UserRepositoryMongo`)
- Implement repository interfaces từ domain
- Có database model struct private với tags (bson, gorm, etc.)
- Model struct name: `{entity}Model` (lowercase first letter)
- Constructor `New{Entity}Repository{DBType}()` return interface type
- Có 2 helper functions:
  - `to{Entity}Model(*entity.Entity) *model`
  - `to{Entity}Entity(*model) *entity.Entity`
- Inject database connection qua constructor
- Sử dụng collection/table name theo plural form

### **9. Router (Interface Layer)**

**Vị trí**: `internal/interface/http/router/`

**Quy tắc**:
- Function `SetupRouter()` return `*gin.Engine`
- Inject tất cả handlers qua parameters
- API version prefix: `/api/v1`
- Group routes theo feature hoặc access level
- Public routes: Không có middleware authentication
- Protected routes: Apply authentication middleware
- RESTful conventions:
  - POST: Create resource
  - GET: Retrieve resource
  - PUT/PATCH: Update resource
  - DELETE: Delete resource

### **10. Main.go (Entry Point)**

**Vị trí**: `cmd/api/main.go`

**Quy tắc**:
- Dependency injection thứ tự:
  1. Load config
  2. Connect to database
  3. Initialize repositories
  4. Initialize use cases
  5. Initialize handlers
  6. Setup router
  7. Start server
- Sử dụng `defer` để close connections
- Handle errors với `log.Fatal()`
- Server port từ config

---

## ✅ Checklist Khi Generate Code

Khi generate code cho bất kỳ feature nào, đảm bảo:

### Domain Layer
- [ ] Entity được định nghĩa trong `internal/domain/entity/`
- [ ] Entity chỉ chứa business logic thuần túy
- [ ] Repository interface được định nghĩa trong `internal/domain/repository/`
- [ ] Repository interface KHÔNG có implementation
- [ ] Value objects (nếu cần) trong `internal/domain/valueobject/`
- [ ] Domain errors trong `internal/domain/error/`

### Use Case Layer
- [ ] Use case trong `internal/usecase/{feature}/`
- [ ] Input DTO có method `Validate()`
- [ ] Output DTO mapping từ entity
- [ ] Use case inject repository qua constructor
- [ ] Method Execute() có context.Context parameter

### Interface Layer
- [ ] Handler trong `internal/interface/http/handler/`
- [ ] Handler không chứa business logic
- [ ] Handler chỉ parse request và gọi use case
- [ ] Router định nghĩa trong `internal/interface/http/router/`

### Infrastructure Layer
- [ ] Repository implementation trong `internal/infrastructure/database/`
- [ ] Có database model struct với tags
- [ ] Có conversion functions giữa entity và model
- [ ] Implement đầy đủ interface methods

---

## 🚫 Anti-Patterns Cần Tránh

1. **❌ KHÔNG** để entity phụ thuộc vào database tags
2. **❌ KHÔNG** gọi repository trực tiếp từ handler
3. **❌ KHÔNG** để business logic trong handler
4. **❌ KHÔNG** return database model từ repository (phải return entity)
5. **❌ KHÔNG** implement repository interface trong domain layer
6. **❌ KHÔNG** import infrastructure packages vào domain layer
7. **❌ KHÔNG** import use case packages vào domain layer
8. **❌ KHÔNG** hardcode configuration values

---

## 🎨 Naming Conventions

### Files
- **Entity**: `user.go`, `post.go`, `song.go`
- **Repository Interface**: `user_repository.go`
- **Repository Impl**: `user_repository_mongo.go`
- **Use Case**: `create_user.go`, `get_user.go`
- **Handler**: `user_handler.go`
- **DTO**: `user_dto.go`

### Structs/Interfaces
- **Entity**: `User`, `Post`, `Song`
- **Repository Interface**: `UserRepository`
- **Repository Impl**: `UserRepositoryMongo`
- **Use Case**: `CreateUserUseCase`
- **Handler**: `UserHandler`
- **DTO Input**: `CreateUserInput`
- **DTO Output**: `UserOutput`

### Methods
- **Repository**: `Create`, `GetByID`, `Update`, `Delete`, `List`
- **Use Case**: `Execute`
- **Handler**: HTTP verb + resource (`CreateUser`, `GetUser`)

---

## 📦 Dependency Injection Order

```
1. Config
2. Database Connection
3. Repositories (Infrastructure)
4. Use Cases (inject repositories)
5. Handlers (inject use cases)
6. Router (inject handlers)
7. Server Start
```

---

## 🧪 Testing Strategy

- **Domain Layer**: Unit tests, không cần mock
- **Use Case Layer**: Unit tests với mock repositories
- **Handler Layer**: Integration tests với test database
- **Repository Layer**: Integration tests với test database

---

## 📖 Tài Liệu Tham Khảo

- [Clean Architecture by Uncle Bob](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [SOLID Principles in Go](https://dave.cheney.net/2016/08/20/solid-go-design)

---

**Version**: 1.0  
**Last Updated**: November 19, 2025  
**Project**: Music Social App Backend