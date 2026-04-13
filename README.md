# 🏢 Meeting Room Booking Service

A highly concurrent, production-ready RESTful API for managing meeting room reservations. Built to scale with Go, Gin, GORM, and PostgreSQL.

## 🚀 The Approach & Engineering Highlights

- **Zero-Overlap Guarantee via Row-Level Locking:** Implemented strict concurrency control using PostgreSQL's `SELECT ... FOR UPDATE` locks. This guarantees data integrity and completely prevents overlapping bookings during high-traffic concurrent requests, eliminating the need for complex external distributed locking mechanisms (like Redis).
- **Bulletproof System Idempotency:** Engineered a resilient idempotency layer using SQL `INSERT ... ON CONFLICT DO NOTHING` combined with transaction state management. Network retries and duplicate API calls are handled fluidly with absolute certainty that no double-bookings or state corruption can occur.
- **Domain-Driven Layered Architecture:** The codebase is meticulously organized into decoupled Handlers, Services, and Repositories. This separation of concerns enforces clear contracts, streamlines business logic testing, and makes the system trivially extensible.

## 🛠 Tech Stack

- **Language:** Go (1.20+)
- **Web Framework:** [Gin](https://gin-gonic.com/) (High performance HTTP routing)
- **Database layer:** [GORM](https://gorm.io/) & PostgreSQL
- **Infrastructure:** Docker & Docker Compose

## ⚙️ Running Locally

The easiest way to get the service running is via Docker Compose, which spins up a fully configured PostgreSQL instance with the necessary extensions (`citext` and `pgcrypto`).

### 1. Start the Database
Ensure Docker is running, then execute:
```bash
docker-compose up -d
```

### 2. Run the Application
Start the Go application. It will automatically run database migrations on boot:
```bash
go run main.go
```
The server will start on port `8080` (or the port defined in your `.env` file).

## 📡 Core API Endpoints

### Rooms
- `POST /rooms` - Create a new meeting room.
- `GET /rooms` - List all meeting rooms.

### Bookings
- `POST /bookings` - Create a new booking (Supports `Idempotency-Key` header).
- `GET /bookings` - List all bookings.
- `POST /bookings/:id/cancel` - Cancel a booking (Enforces cancellation grace periods).

### Reports
- `GET /reports/room-utilization` - Generate room utilization percentage reports based precisely on standard business hours (Mon-Fri, 8 AM - 8 PM).

## 🔐 Database Design Notes
The database schema utilizes `citext` for conflict-free, case-insensitive room names (e.g., preventing "Apollo" and "apollo" from co-existing). Identifiers for public-facing records (like bookings) use UUIDs generated via `pgcrypto` to prevent ID enumeration attacks.
