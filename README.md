```markdown
# 🧩 CodeNeeTi Auth Service

The **Auth Service** is the first microservice in the **CodeNeeTi EdTech Platform**.  
It provides secure **user authentication and authorization** using **Golang**, **Gin**, **Redis**, and **JWT**.

---

## 🚀 Overview

This service manages:
- 🧾 User **Signup** and **Login**
- 🔐 **JWT token generation** for secure access
- ✅ **Token validation** for protected routes
- 👩‍🏫 Role-based access (Student / Instructor)

All user data is stored in **Redis**, and passwords are **bcrypt-hashed**.

---

## 🏗 Architecture

```

+----------------+          +---------------+
|  Client (UI)   |  --->    |  Auth Service |
+----------------+          +---------------+
|
v
+--------+
| Redis  |
+--------+

```

---

## ⚙️ Tech Stack

| Component | Technology |
|------------|-------------|
| Language | Go (1.21+) |
| Framework | Gin |
| Database | Redis |
| Auth | JWT (HMAC SHA256) |
| Config | Viper |
| Logger | Uber Zap |

---

## 🗂 Folder Structure

```

auth-service/
├── cmd/
│   └── main.go                    # Entry point
├── internal/
│   ├── handler/                   # HTTP route handlers
│   │   └── auth_handler.go
│   ├── service/                   # Business logic
│   │   └── auth_service.go
│   ├── repository/                # Redis data layer
│   │   └── redis_repository.go
│   ├── model/                     # Domain models
│   │   └── user.go
│   └── middleware/                # JWT validation (future)
│       └── jwt_middleware.go
├── pkg/
│   ├── jwt/                       # JWT helper utilities
│   │   └── jwt.go
│   ├── logger/                    # Zap logger setup (future)
│   └── config/                    # Config loader (future)
├── Dockerfile
├── go.mod
├── go.sum
└── README.md

````

---

## 🗄 Redis Schema

| Key | Description |
|-----|--------------|
| `user:{email}` | Stores user info as JSON |
| `users` | Set of all registered user emails |

Example:
```json
{
  "id": "uuid",
  "name": "Arjun Singh",
  "email": "arjun@codeneeti.com",
  "password": "$2a$10$hash",
  "role": "student",
  "created_at": "2025-11-11T10:00:00Z"
}
````

---

## 🔑 API Endpoints

### 1️⃣ **POST /signup**

Registers a new user.

```bash
curl -X POST http://localhost:8000/signup \
-H 'Content-Type: application/json' \
-d '{
  "name": "Arjun",
  "email": "arjun@codeneeti.com",
  "password": "123456",
  "role": "student"
}'
```

**Response:**

```json
{
  "message": "signup successful",
  "token": "<jwt-token>"
}
```

---

### 2️⃣ **POST /login**

Logs in an existing user.

```bash
curl -X POST http://localhost:8000/login \
-H 'Content-Type: application/json' \
-d '{
  "email": "arjun@codeneeti.com",
  "password": "123456"
}'
```

**Response:**

```json
{
  "token": "<jwt-token>",
  "user": {
    "id": "uuid",
    "email": "arjun@codeneeti.com",
    "role": "student"
  }
}
```

---

### 3️⃣ **GET /validate**

Validates JWT token.

```bash
curl -X GET http://localhost:8000/validate \
-H "Authorization: Bearer <jwt-token>"
```

**Response:**

```json
{
  "claims": {
    "sub": "uuid",
    "email": "arjun@codeneeti.com",
    "role": "student",
    "exp": 1736726400
  }
}
```

---

## 🐳 Docker Setup

**Dockerfile**

```dockerfile
FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
RUN go mod download && go build -o auth-service ./cmd

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/auth-service .
EXPOSE 8000
CMD ["./auth-service"]
```

**Run Redis and Service**

```bash
docker run -d -p 6379:6379 redis:7
go run cmd/main.go
```

---

## 🧩 Environment Variables

| Variable     | Default                         | Description    |
| ------------ | ------------------------------- | -------------- |
| `PORT`       | `8000`                          | Service port   |
| `REDIS_ADDR` | `localhost:6379`                | Redis address  |
| `JWT_SECRET` | `supersecretkey-change-in-prod` | JWT secret key |

---

## 🧪 Testing the Flow

1. Start Redis:

   ```bash
   docker run -d -p 6379:6379 redis:7
   ```
2. Run the service:

   ```bash
   go run cmd/main.go
   ```
3. Test signup, login, and validate using Postman or curl.

---

## 🧭 Future Enhancements

* 🔁 Refresh token support
* 🧱 Persistent DB (PostgreSQL)
* 🧩 Role-based middleware
* 🧠 Centralized config management
* 📊 Add Prometheus metrics

---

## 💡 Summary

✅ Independent microservice
✅ Secure JWT-based authentication
✅ Redis as lightweight datastore
✅ Scalable, production-style folder structure
✅ Ready for containerization

---

**Maintained by:** Arjun Singh
**Project:** CodeNeeTi — Phase 1 (Microservices, No Kafka)
**Service:** Auth Service
**Version:** v1.0.0

```

---


```
# Auth Service (JWT) - Go (Gin + Redis)

Simple centralized authentication service using JWT (HS256). Implements:
- Access tokens (short-lived)
- Refresh tokens (long-lived, stored in Redis)
- Token rotation on refresh
- Logout (deletes refresh token + blacklists access token)

## Quickstart

1. Start Redis (local):
```bash
docker run -p 6379:6379 -d redis
