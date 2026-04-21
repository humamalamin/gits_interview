# Gits Interview - Go REST API 🚀

A production-ready REST API built with Go, Gin framework, GORM, Redis, and strictly adhering to Clean Architecture (Hexagonal). This project demonstrates modern backend engineering capabilities, including JWT Authentication, Redis caching, Database Seeding, Swagger Open API documentation, Dockerization, and advanced error handling.

---

## 🌟 Features

- **Clean Architecture**: Domain, Usecase, Repository, and Handler layers perfectly decoupled. 
- **PostgreSQL & GORM**: Complete with automated schema migrations and `uuid-ossp` integration.
- **Redis Caching**: Frequently accessed lists (Books/Authors) are cached out-of-the-box (5-minute TTL). Invalidations occur automatically upon create/update/delete.
- **JWT Authentication**: Secured endpoints mapping users via `bcrypt` hashing.
- **Dynamic Seeder**: Automatically infuses mock data (Harry Potter / Game of Thrones books + Admin User) continuously on empty boot.
- **Robust Custom Error Handling**: Elegant abstraction of domain-level errors natively converting into contextual HTTP status codes natively.
- **Interactive API Docs**: Real-time interactive UI powered by Swagger `swaggo`. 
- **Docker Ready**: Ships directly with a multi-stage Dockerfile and Docker Compose orchestration. 

---

## 🛠 Prerequisites

Ensure you have the following installed to run this project smoothly:
- **Go** (v1.20+)
- **Docker** & **Docker Compose**
- **Make** (Optional but highly recommended)

---

## 🚀 Step-by-Step Installation

### 1. Configure the Environment
Clone or download the project, then configure your environment variables:
```bash
cp .env.example .env
```
*(You can leave the default values inside `.env` untouched if you wish to run the app alongside its provided Docker databases.)*

### 2. Download Dependencies
Ensure you resolve all third-party libraries:
```bash
go mod tidy
```

### 3. Generate Swagger Docs (Important!)
Since handlers were annotated meticulously, you can build/refresh your docs directory natively using `swag`. If you don't have the Swagger CLI installed, run `go install github.com/swaggo/swag/cmd/swag@latest` first.
```bash
make swagger
```

### 4. Run the Application via Docker 🐳
For the easiest testing experience, spin up the entire application (Go Server, PostgreSQL, Redis) synchronously via Docker Compose:
```bash
make docker-up

# Alternatively, if you don't use 'make':
# docker-compose up --build -d
```
The application will expose itself on **`localhost:8080`**.

> **Note**: To tear down the docker environment gracefully, you can run `make docker-down`.

---

## 🧪 Testing the API

### Interacting with Swagger
Once the application is running, the fastest way to verify and interact with the endpoints is via the onboard Swagger UI:

👉 **[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**

### Pre-Seeded Data
The app features an automated seeder to get you working instantly. 

Upon initial deployment (the database is empty), a `admin` user is natively generated for you. You can authenticate against the login route out-of-the-box!

**🔑 Login Credentials:**
- **Email**: `admin@example.com`
- **Password**: `password123`

Upon execution via Swagger or Postman (`POST /api/v1/auth/login`), you will receive a JWT `Token`. You must pass this into the `Authorization` header (`Bearer <YOUR_TOKEN>`) or click "Authorize" on the Swagger UI in order to fetch your natively seeded Authors, Books, and Publishers!

---

## 🏃‍♂️ Useful Make Commands

A comprehensive suite of shortcuts has been authored via the `Makefile` for your convenience:

- `make run` - Spools up the web server locally (requires local Postgres & Redis).
- `make build` - Compiles the Go application cleanly into `./bin/server`.
- `make docker-up` - Composes detached environments of App + Postgres + Redis.
- `make docker-down` - Dismantles the Docker environments cleanly.
- `make swagger` - Instantiates the `swag init` command parsing all inline Gin comments.
- `make test` - Bootstraps automated domain and usecase unit tests checking application resilience.

---

## 📁 Clean Architecture Folder Layout

```
gits-interview/
├── cmd/server           # Application orchestrator, DB injection & HTTP binding
├── internal/
│   ├── config           # Viper/godotenv variable loading
│   ├── domain           # Core data structures (User, Book) & Repository/Usecase Interfaces
│   ├── usecase          # Abstract business logic layer + Caching
│   ├── repository       # Gorm persistence mapping interface implementations
│   ├── handler          # Incoming Gin HTTP logic handling
│   ├── middleware       # Interceptors (JWT parsing, Zap logging)
│   └── infrastructure   # DB orchestration + Redis Setup + Seeders
├── docs/                # Generated Swagger artifacts
├── pkg/logger           # Go Uber Zap production-ready configuration
├── Dockerfile           # Minimal alpine Multi-stage build context
├── docker-compose.yml   # Multi-container orchestration layer
└── Makefile             # Command encapsulation rules
```
