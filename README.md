# Go OTP Login Service

![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)
![Gin Framework](https://img.shields.io/badge/Gin-Web_Framework-00ADD8?style=flat)
![Redis](https://img.shields.io/badge/Redis-Storage-DC382D?style=flat&logo=redis)
![SendGrid](https://img.shields.io/badge/SendGrid-Email_Delivery-1A82E2?style=flat&logo=twilio)
![License](https://img.shields.io/badge/License-MIT-green?style=flat)

A lightweight authentication API built in **Go** that implements **email-based One-Time Password (OTP) login**.

The service generates secure OTPs, stores them in **Redis with expiration**, delivers them via **SendGrid**, and issues a **JWT token** after successful verification.

This project demonstrates a **clean backend architecture using Gin**, making it ideal for learning backend development and showcasing a production-style Go API in your portfolio.

---

## Features

- **Email-based OTP authentication**  
  Passwordless login system using one-time passwords.

- **Secure OTP generation**  
  OTPs are generated using cryptographically secure random values.

- **Redis-based OTP storage**  
  Temporary storage with a **5-minute expiration (TTL)**.

- **SendGrid email delivery**  
  Sends OTP emails using SendGrid’s API.

- **JWT token generation**  
  Issues authentication tokens after successful verification.

- **Clean modular structure**  
  Well-organized Go project architecture using `internal`, `pkg`, and `cmd`.

- **REST API with Gin**  
  High-performance HTTP API built with the Gin framework.

---

## Tech Stack

- **Go** – Backend programming language
- **Gin** – HTTP web framework
- **Redis** – Temporary OTP storage
- **SendGrid** – Email delivery service
- **JWT** – Authentication token generation

---

## Project Structure

```text
go-otp-login-service
│
├── cmd
│   └── main.go
│
├── internal
│   ├── auth
│   │   ├── handler.go
│   │   ├── service.go
│   │   └── model.go
│   │
│   ├── email
│   │   └── sendgrid.go
│   │
│   ├── otp
│   │   └── otp.go
│   │
│   ├── routes
│   │   └── routes.go
│   │
│   └── config
│       └── config.go
│
├── pkg
│   └── redis
│       └── redis.go
│
├── utils
│   └── jwt.go
│
├── go.mod
├── go.sum
└── README.md
```

---

## Authentication Flow

```
Client requests OTP
        ↓
Server generates OTP
        ↓
OTP stored in Redis with expiration (5 minutes)
        ↓
OTP sent via email using SendGrid
        ↓
User submits OTP
        ↓
Server verifies OTP
        ↓
JWT token issued
```

---

## API Endpoints

### Health Check

```
GET /
```

Response

```json
{
  "message": "Go Auth API Running"
}
```

---

### Request OTP

```
POST /auth/request-otp
```

Request Body

```json
{
  "email": "user@example.com"
}
```

Response

```json
{
  "message": "OTP sent successfully"
}
```

---

### Verify OTP

```
POST /auth/verify-otp
```

Request Body

```json
{
  "email": "user@example.com",
  "otp": "123456"
}
```

Response

```json
{
  "message": "Login successful",
  "token": "JWT_TOKEN"
}
```

---

## Environment Variables

Create a `.env` file in the root directory.

Example configuration:

```
SENDGRID_API_KEY=your_sendgrid_api_key
EMAIL_FROM=your_verified_email@example.com
REDIS_ADDR=localhost:6379
JWT_SECRET=your_secret_key
```

**Important**

- `EMAIL_FROM` must be verified in SendGrid.
- Redis must be running locally or accessible remotely.

---

## Installation

### Clone the repository

```bash
git clone https://github.com/HarukiDhruv/go-otp-login-service.git
```

### Navigate into the project directory

```bash
cd go-otp-login-service
```

### Install dependencies

```bash
go mod tidy
```

### Start Redis

```bash
redis-server
```

### Run the server

```bash
go run cmd/main.go
```

Server will start at:

```
http://localhost:8080
```

---

## Example Login Flow

1️⃣ Request OTP

```
POST /auth/request-otp
```

2️⃣ Check email or terminal (during development) for the OTP.

3️⃣ Verify OTP

```
POST /auth/verify-otp
```

4️⃣ Receive a **JWT token** for authenticated requests.

---

## Future Improvements

- OTP rate limiting
- OTP hashing before storing in Redis
- Refresh token support
- Database integration for users
- Middleware for protected routes
- Docker containerization
- CI/CD pipeline

---

## License

This project is licensed under the **MIT License**.

---

## Author

**Dhruba Hazarika**

GitHub:  
https://github.com/HarukiDhruv
