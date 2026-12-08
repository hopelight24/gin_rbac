# base

Golang + Gin + GORM + PostgreSQL REST API starter with Super Admin, Company, and Customer auth and RBAC (Casbin).

## Quick start

```bash
cd base
go mod tidy

# Set env vars (example)
export DATABASE_URL='host=localhost user=postgres password=postgres dbname=base port=5432 sslmode=disable'
export JWT_SECRET='change-me'

go run main.go
```

Main routes (all JSON REST):

- `POST /api/v1/auth/register/company`
- `POST /api/v1/auth/register/customer`
- `POST /api/v1/auth/verify-otp`

Super admin:

- `POST /api/v1/admin/login`
- `POST /api/v1/admin/forgot-password`
- `POST /api/v1/admin/reset-password`
- `GET  /api/v1/admin/profile`
- `PUT  /api/v1/admin/profile`
- `GET  /api/v1/admin/logout`

Company:

- `POST /api/v1/company/login`
- `POST /api/v1/company/forgot-password`
- `POST /api/v1/company/reset-password`
- `GET  /api/v1/company/profile`
- `PUT  /api/v1/company/profile`
- `GET  /api/v1/company/logout`

Customer:

- `POST /api/v1/customer/login`
- `POST /api/v1/customer/forgot-password`
- `POST /api/v1/customer/reset-password`
- `GET  /api/v1/customer/profile`
- `PUT  /api/v1/customer/profile`
- `GET  /api/v1/customer/logout`

Use `sql/schema.sql` if you prefer manual schema instead of GORM automigrate.
```