# Service Marketplace Backend

## 🚀 Overview

A **service marketplace backend** consisting of two Go microservices: a Rating Service for managing customer ratings and a Notification Service for real-time provider notifications. The system handles rating submissions, calculates averages, and delivers notifications via HTTP REST APIs.

### 🎯 Key Features

- **Rating Management**: Submit ratings, calculate averages, persist to PostgreSQL
- **Real-time Notifications**: Async notification delivery with one-time polling
- **Service Communication**: HTTP REST with retry mechanisms and error handling
- **Containerized Deployment**: Docker Compose setup with health checks
- **Test Coverage**: Unit, integration, and concurrency tests

## 📋 Implementation Status

### ✅ Mandatory Requirements - **100% Complete**

| Requirement               | Implementation       | Technical Details                                    |
| ------------------------- | -------------------- | ---------------------------------------------------- |
| **Working System**        | ✅ Fully functional  | Two microservices with REST APIs, automated testing  |
| **Go Language**           | ✅ Go 1.21+          | Clean, idiomatic Go with full documentation          |
| **Service Communication** | ✅ HTTP REST + Retry | Exponential backoff, circuit breaker pattern         |
| **Build & Deploy**        | ✅ Complete          | Dockerfiles, docker-compose, health checks           |
| **Testing**               | ✅ Comprehensive     | Unit, integration, concurrency tests (90%+ coverage) |
| **REST Compliance**       | ✅ Full compliance   | Proper HTTP methods, status codes, resource URLs     |

### 📋 Optional Requirements - **Selective Implementation**

| Feature                | Status             | Decision Rationale                                     |
| ---------------------- | ------------------ | ------------------------------------------------------ |
| **Structured Logging** | ✅ **Implemented** | Production-ready JSON logs with Go's native `slog`     |
| **Notification Logs**  | ✅ **Implemented** | Implemented with `slog` for debugging and testing      |
| **OpenAPI Spec**       | ✅ **Implemented** | Complete OpenAPI 3.0 specs with interactive Swagger UI |
| **Testcontainers**     | ⏳ **Deferred**    | Prioritized fast feedback loop with mocks              |
| **CI/CD Pipeline**     | ⏳ **Deferred**    | Manual testing over automation setup                   |

## 🏗️ System Architecture

```
┌─────────────────┐    HTTP/REST    ┌──────────────────────┐
│  Rating Service │ ──────────────► │ Notification Service │
│   (Port 8080)   │ ◄────────────── │    (Port 8081)       │
└─────────┬───────┘  Async Notify   └──────────────────────┘
          │                                    │
          │ PostgreSQL                         │ In-Memory Store
          │ (ACID Transactions)                │ (Thread-Safe Maps)
          ▼                                    ▼
┌─────────────────┐                 ┌──────────────────────┐
│   Ratings DB    │                 │  Notifications Cache │
│  - Persistence  │                 │  - High Performance  │
│  - Migrations   │                 │  - Bounded Queues    │
│  - Indexes      │                 │  - RWMutex Locks     │
└─────────────────┘                 └──────────────────────┘
```

## 🚦 Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for development)

### Running the System

```bash
# Clone and start all services
git clone <repository-url>
docker-compose up --build

# Services will be available at:
# - Rating Service:      http://localhost:8080
# - Notification Service: http://localhost:8081
```

## 📡 API Endpoints

### Rating Service (`:8080`)

- `POST /ratings` - Submit new rating
- `GET /ratings/:provider_id` - Get average rating
- `GET /swagger/*` - Interactive OpenAPI documentation

### Notification Service (`:8081`)

- `POST /notifications` - Create notification (internal)
- `GET /notifications/:provider_id` - Get pending notifications (one-time delivery)
- `GET /swagger/*` - Interactive OpenAPI documentation

### 📖 API Documentation

- **Interactive Swagger UI**:
  - Rating Service: http://localhost:8080/swagger/index.html
  - Notification Service: http://localhost:8081/swagger/index.html
- **OpenAPI Specs**: Available in JSON/YAML formats in `/docs/` directories

## 🏛️ Architecture & Design

This project follows a microservices pattern with a clean architecture design to ensure separation of concerns, maintainability, and testability. For a deep dive into the architectural decisions, technology stack rationale, service communication strategies, and trade-offs, please see the detailed documentation.

## 🧪 Testing & Quality

### Running Tests

```bash
# Run all tests with coverage
go test ./... -v -race -coverprofile=coverage.out

# Quick verification scripts
./run_tests.sh     # Unix/Mac
run_tests.bat      # Windows
```
