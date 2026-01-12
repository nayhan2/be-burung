# SIRKEL API - Go Backend

Backend Go untuk aplikasi SIRKEL (Sistem Rental Gelas Ramah Lingkungan).

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL 14+

### Installation

1. Clone and setup environment:

```bash
cp .env.example .env
# Edit .env with your database credentials
```

2. Install dependencies:

```bash
go mod tidy
```

3. Install Swagger CLI:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

4. Generate Swagger docs:

```bash
swag init -g cmd/api/main.go -o docs
```

5. Run the server:

```bash
go run cmd/api/main.go
```

6. Open Swagger UI:

```
http://localhost:8080/swagger/index.html
```

## 📚 API Endpoints

### Authentication

- `POST /api/auth/register` - Register user
- `POST /api/auth/login` - Login user
- `POST /api/auth/logout` - Logout user

### Profile

- `GET /api/profile` - Get profile
- `PUT /api/profile` - Update profile
- `PUT /api/profile/balance` - Update balance

### Merchants

- `GET /api/merchants` - List merchants
- `GET /api/merchants/:id` - Get merchant

### Cups

- `GET /api/cups` - List cups
- `GET /api/cups/:id` - Get cup

### Transactions

- `GET /api/transactions` - User transactions
- `GET /api/transactions/active` - Active rentals
- `POST /api/transactions/borrow` - Borrow cup
- `POST /api/transactions/return/:id` - Return cup

### Challenges

- `GET /api/challenges` - List challenges
- `GET /api/user-challenges` - User challenges
- `POST /api/user-challenges/:challengeId/join` - Join challenge

## 🔐 Authentication

Use Bearer token in Authorization header:

```
Authorization: Bearer <your-jwt-token>
```
