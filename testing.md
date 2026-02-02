# GopherPay API Documentation: Testing Guide

This guide provides the necessary curl commands to test the core banking functionality of GopherPay, including the newly implemented transaction-level security (PIN).

---

## 1. User Management

### Create a New User
Initializes a user profile with a login password and a 4-digit transaction PIN.

```bash
curl -X POST http://localhost:8080/users \
-H "Content-Type: application/json" \
-d '{
  "username": "Ben10",
  "password": "password123!",
  "pin": "1234",
  "full_name": "Ben Tennyson",
  "email": "tennyson@gopherpay.com"
}
```
---
##  User Login

Authenticates the user and returns an access token. This token is required for all protected endpoints.

```bash
curl -X POST http://localhost:8080/users/login \
-H "Content-Type: application/json" \
-d '{
  "username": "Ben10",
  "password": "password123!"
}'
```

## 2. Account Management

## Create a Bank Account
Creates a currency-specific wallet for the authenticated user.
Replace <TOKEN> with the access_token received from the login response.

```bash
curl -X POST http://localhost:8080/accounts \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <TOKEN>" \
-d '{
  "owner": "BenTennyson",
  "currency": "USD"
}'
```

## Deposit Funds
Credits a specific account. This is used for initial funding in the development environment.

```bash
curl -X POST http://localhost:8080/accounts/1/deposit \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <TOKEN>" \
-d '{
  "amount": 10000
}'
```

## 3. Financial Transacctions
## Execute Atomic Transfer
Performs a secure money transfer between two accounts. This requires the 4-digit transaction PIN.

``` bash
curl -X POST http://localhost:8080/transfers \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <TOKEN>" \
-d '{
  "from_account_id": 1,
  "to_account_id": 2,
  "amount": 2500,
  "pin": "1234"
}'
```

## List Transaction History
Retrieves a paginated list of all transfers associated with a specific account.

```bash
curl -G http://localhost:8080/transfers \
-H "Authorization: Bearer <TOKEN>" \
-d "account_id=1" \
-d "page_id=1" \
-d "page_size=10"
```

## 4. System Utilities
## Health check 
Verifies that the API server and the PostgreSQL database connection are operational.

```bash
curl -i http://localhost:8080/health
```

## 5. Session Management (Token Renewal)

### Renew Access Token
When your `access_token` expires, use the `refresh_token` to get a new one without re-entering your password.

```bash
curl -X POST http://localhost:8080/tokens/renew_access \
-H "Content-Type: application/json" \
-d '{
  "refresh_token": "PASTE_YOUR_REFRESH_TOKEN_HERE"
}'
```

## Technical Notes
Authorization Header: All protected routes require the Authorization header in the format: Bearer <your_jwt_token>.
Precision: All amount values are handled as integers (cents/kobo) to ensure 100% mathematical accuracy.
Security: If an incorrect PIN is provided during a transfer, the system will return a 401 Unauthorized status and the transaction will be aborted.
Environment: These commands are optimized for Git Bash on Windows or standard Unix terminals.