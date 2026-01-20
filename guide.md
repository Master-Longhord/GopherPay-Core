# GopherPay-Core: High-Performance Distributed Ledger

GopherPay-Core is a transactional banking backend engineered for extreme data integrity and high-concurrency performance. Built with Go and PostgreSQL, it handles the "heavy lifting" of a fintech engine: atomic transfers, audit trails, and deadlock-proof financial transactions.

This project isn't just a simple API; it’s a demonstration of Scalable Backend Architecture designed to rival the core engines of platforms like Moniepoint or OPay.

---

## Tech Stack & Engineering Choices

- **Language:** [Go (Golang)](https://golang.org/) - Chosen for its ultra-fast concurrency model, efficient memory management, and strong type safety.
- **Database:** [PostgreSQL](https://www.postgresql.org/) - The industry standard for ACID compliance in fintech.
- **SQL Tool:** [SQLC](https://sqlc.dev/) - Generates type-safe Go code from raw SQL. Chosen over slow ORMs (like GORM) for maximum performance, lower overhead, and compile-time safety.
- **Router:** [Chi Router](https://github.com/go-chi/chi) - A lightweight, idiomatic router for Go that maintains 100% compatibility with the standard library.
- **Schema Management:** [Golang-Migrate](https://github.com/golang-migrate/migrate) - Professional version-controlled database schema migrations.
- **Containerization:** [Docker](https://www.docker.com/) - Used for local database parity and environment consistency.

---

## Core Features

### 1. Atomic Money Transfers (ACID Compliance)
The core of GopherPay is a multi-step database transaction. When money moves from Account A to Account B, the system ensures:
- A transfer record is created for the audit trail.
- Ledger entries (Credit/Debit) are recorded for both participants.
- Both account balances are updated simultaneously.
- **All or Nothing:** If any step fails (e.g., server crash or network drop), the entire transaction rolls back automatically. Money is never "lost" in the system.

### 2. Deadlock Prevention Logic
A common challenge in fintech is a circular dependency deadlock (e.g., User 1 sends money to User 2 at the exact moment User 2 sends money to User 1). GopherPay solves this using Consistent ID Ordering, ensuring the database always acquires locks in a predictable sequence.

### 3. Scalable Connection Pooling
Engineered to handle high traffic by implementing strict connection limits and idle timeouts. This prevents the application from overwhelming the database during peak transaction volumes.

### 4. Precision Accounting (No Float Bugs)
Financial systems should never use floating-point numbers. GopherPay stores all currency values as Integers (cents/kobo). This ensures absolute mathematical accuracy across all calculations.

---

## Project Architecture

The project follows the Standard Go Project Layout for scalability:

```text
├── cmd/api/            # Application entry point (Ignition)
├── internal/
│   ├── api/            # Controller Layer (HTTP Handlers & JSON Parsing)
│   ├── db/             # Service & Repository Layer (SQLC, Store, & Transactions)
│   └── middleware/     # Request Logging & Panic Recovery
├── sql/
│   ├── schema/         # DB Migrations (Versioned SQL scripts)
│   └── queries/        # Raw SQL Blueprints
├── Makefile            # Automation shortcuts for development
└── docker-compose.yaml # Local infrastructure definition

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

2. **Execute Database Migrations:**
```bash
make migrateup

3. **Generate Code and Launch**
make sqlc
make run

## API Specification
Method	Endpoint	Functionality
POST	/accounts	Initializes a new user account/wallet
GET	/accounts/{id}	Retrieves account metadata and current balance
POST	/accounts/{id}/deposit	Executes a credit operation on a specific account
POST	/transfers	Initiates an atomic transfer between two accounts
GET	/health	Validates API and database connectivity status

## Development Roadmap
Security Layer: Integration of JWT-based authentication and Bcrypt password hashing.
Reporting: Implementation of paginated transaction history and account statement generation.
Validation: Integration of advanced request validation for stricter data entry control.
Observability: Integration of structured logging and Prometheus metrics for performance monitoring.

Author: Master-Longhord
Focus: Backend Engineering / Distributed Systems / Fintech Infrastructure