# GopherPay-Core: High-Performance Distributed Ledger

GopherPay-Core is a transactional banking backend engineered for extreme data integrity and high-concurrency performance. Built with Go and PostgreSQL, it handles the "heavy lifting" of a fintech engine: atomic transfers, audit trails, and deadlock-proof financial transactions.

This project is a demonstration of Scalable Backend Architecture designed to rival the core engines of modern fintech platforms like Moniepoint or OPay.

---

## Tech Stack & Engineering Choices

- **Language:** [Go (Golang)](https://golang.org/) - Ultra-fast concurrency model, efficient memory management, and strong type safety.
- **Database:** [PostgreSQL](https://www.postgresql.org/) - The industry standard for ACID compliance in fintech.
- **Security & Auth:** [JWT](https://jwt.io/) for session management and [Bcrypt](https://en.wikipedia.org/wiki/Bcrypt) for secure password/PIN hashing.
- **SQL Tool:** [SQLC](https://sqlc.dev/) - Generates type-safe Go code from raw SQL. Chosen over slow ORMs for maximum performance and compile-time safety.
- **Router:** [Chi Router](https://github.com/go-chi/chi) - A lightweight, idiomatic router for Go maintaining 100% compatibility with the standard library.
- **Schema Management:** [Golang-Migrate](https://github.com/golang-migrate/migrate) - Professional version-controlled database schema migrations.
- **Containerization:** [Docker](https://www.docker.com/) - Used for local database parity and environment consistency.

---

## Core Features

### 1. Atomic Money Transfers (ACID Compliance)
The core engine utilizes multi-step database transactions. When money moves from Account A to Account B, the system ensures a transfer record is created, ledger entries are recorded for both participants, and both balances are updated simultaneously. If any step fails, the entire transaction rolls back.

### 2. Multi-Level Security & Session Management (Updated)
- **Level A (Authentication):** Secure login via Bcrypt password hashing and Dual-Token session management (Short-lived Access Tokens + Long-lived Refresh Tokens).
- **Level C (Authorization):** Transaction-level security requiring a 4-digit hashed PIN for every money movement.
- **Persistent Sessions:** All logins are tracked in a `sessions` table, allowing for remote logout, device tracking (User-Agent/IP), and session revocation.
- **Token Rotation:** Implemented a secure "Renew Access Token" flow to mitigate the risk of stolen session tokens.

### 3. Deadlock Prevention Logic
Solves circular dependency deadlocks (e.g., User A sending to B while B sends to A) using Consistent ID Ordering, ensuring the database always acquires locks in a predictable, non-conflicting sequence.

### 4. Precision Accounting (No Float Bugs)
Financial systems should never use floating-point numbers. GopherPay stores all currency values as Integers (cents/kobo) to ensure absolute mathematical accuracy.

### 3. Advanced Data Integrity & Validation (New)
The system employs the industry-standard `go-playground/validator` to enforce strict data constraints at the entry point. This prevents "dirty data" from entering the ledger:
- **Username:** Must be alphanumeric (prevents script injections).
- **Email:** Strict RFC format validation.
- **PIN/Password:** Minimum length and exact numeric requirements for financial security.
- **Currency:** Custom internal validator ensuring only supported currencies (USD, NGN, EUR, GBP) are accepted.


---

## Project Architecture

The project follows the Standard Go Project Layout for scalability:

```text
├── cmd/api/            # Application entry point (Ignition)
├── internal/
│   ├── api/            # Controller Layer (HTTP Handlers, Middleware, & JSON Parsing)
│   ├── db/             # Service & Repository Layer (SQLC, Store, & Transactions)
│   └── util/           # Security Utilities (Hashing, JWT, Token Logic)
├── sql/
│   ├── schema/         # DB Migrations (Versioned SQL scripts)
│   └── queries/        # Raw SQL Blueprints
├── Makefile            # Automation shortcuts for development
└── docker-compose.yaml # Local infrastructure definition

```

## Installation and Deployment

### Prerequisites
- Go 1.23 or higher
- Docker and Docker Compose
- GNU Make

### Setup Procedure

1. **Initialize Infrastructure:**
```bash
make postgres
make createdb
```

2. **Execute Database Migrations:**
```bash
make migrateup
```
3. **Generate Code and Launch**
```bash
make sqlc
make run
```

## API Specification

| Method | Endpoint | Access | Functionality |
| :--- | :--- | :--- | :--- |
| **POST** | `/users` | Public | Create a new user profile with PIN |
| **POST** | `/users/login` | Public | Authenticate user and receive JWT |
| **POST** | `/accounts` | Protected | Initialize a new user wallet |
| **GET** | `/accounts/{id}` | Protected | Retrieve account details/balance |
| **POST** | `/accounts/{id}/deposit` | Protected | Fund an account |
| **POST** | `/transfers` | Protected | Execute atomic transfer (Requires PIN) |
| **GET** | `/transfers` | Protected | Retrieve paginated transaction history |
| **GET** | `/health` | Public | Validate API and DB connectivity |

## 🗺️ Development Roadmap

- [x] **Phase 1.1:** Basic Ledger and ACID Transactions.
- [x] **Phase 1.2:** JWT Authentication and Password Hashing.
- [x] **Phase 1.3:** Transaction PIN implementation (Level C Security).
- [x] **Phase 2.1:** Advanced Input Validation (Email/Username/Currency).
- [x] **Phase 2.2:** Refresh Tokens & Persistent Session Management.
- [ ] **Phase 2.3:** Multi-Factor Authentication (Email/SMS OTP).
- [ ] **Phase 3.1:** Velocity Checks & Rate Limiting for Fraud Prevention.

## Author: Master-Longhord
Focus: Backend Engineering / Distributed Systems / Fintech Infrastructure