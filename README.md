# SudoSecure

SudoSecure is a file-sharing application with a React client and a Go API. The client encrypts and signs files with OpenPGP before upload; the API stores ciphertext and applies access controls without decrypting file contents.

This repository brings the frontend and backend together in one place:

| Area | Path | Purpose |
| --- | --- | --- |
| Frontend | [`frontend/`](./frontend/) | React, Vite, OpenPGP client, and local mock API |
| Backend | [`backend/`](./backend/) | Go REST API, MySQL persistence, filesystem/S3 storage |
| Frontend guides | [`frontend/docs/`](./frontend/docs/) | Local setup and testing walkthrough |
| Backend guides | [`backend/docs/`](./backend/docs/) | Configuration, architecture, admin, and S3 guides |
| API contracts | [`frontend/openapi.yaml`](./frontend/openapi.yaml), [`backend/openapi.yaml`](./backend/openapi.yaml) | API specifications for the respective implementations |

## Security model

The browser is responsible for key generation, file encryption, and signing. The backend receives ciphertext and metadata and should never receive users' private keys or plaintext files. Access-control changes decide who can download a stored file; they do not grant decryption keys retroactively. A recipient must have been included during encryption to decrypt a file.

This project is not production-ready as configured. The frontend mock API is for local demonstration only: it uses in-memory storage, plaintext password comparison, and unsigned mock tokens. The Go backend stores passwords with bcrypt and upgrades legacy SHA-256 hashes after successful login. Configure unique secrets, HTTPS, database and storage access controls, backups, rate limiting, and monitoring before handling real data.

## Repository layout

```text
.
├── backend/
│   ├── cmd/server/         # Go server entry point
│   ├── internal/           # API handlers, auth, database, storage, middleware
│   ├── migrations/         # MySQL schema
│   ├── docs/               # Backend documentation (lowercase kebab-case)
│   └── openapi.yaml        # Backend API contract
├── frontend/
│   ├── src/                # React application
│   ├── docs/               # Getting-started and testing guides
│   ├── mock-server.js      # Local-only Express API
│   └── openapi.yaml        # Frontend-facing API contract
└── .github/                # Repository guidance
```

## Run the frontend demo

Requirements: Node.js 20+ and npm.

From `frontend`, install dependencies:

```powershell
Set-Location frontend
npm ci
```

Start the mock API in one terminal and the frontend in another:

```powershell
npm run mock-server
```

```powershell
npm run dev
```

Open [http://localhost:3000](http://localhost:3000). Vite proxies `/api` requests to the mock server on port `3001`. Use throwaway accounts and non-sensitive test files only.

With both servers running, the registration/login smoke test and production build are:

```powershell
npm run test:e2e
npm run build
```

See [`frontend/docs/testing.md`](./frontend/docs/testing.md) for the manual file-sharing walkthrough and test limitations.

## Run the Go backend

Requirements: Go 1.27.5+ and MySQL 8.0, or Docker with the Compose plugin.

Create a local configuration file (it is ignored by Git) and edit it to use local credentials and a unique JWT secret:

```powershell
Copy-Item backend\config.example.yaml backend\config.yaml
Set-Location backend
go test ./...
go build ./cmd/server
go run ./cmd/server -config config.yaml
```

The example server address is `:8080`. For Docker Compose, from the repository root, copy `backend\.env.example` to `backend\.env`, set a unique database password and JWT secret, create `backend\config.yaml` as above, then:

```powershell
Set-Location backend
docker compose up --build
```

Compose exposes the API on port `8081` and binds MySQL to `127.0.0.1:3306`. It refuses to start without explicit database and JWT secrets. See [`backend/docs/config.md`](./backend/docs/config.md) before changing deployment settings.

The Go suite includes focused tests for JWT-secret configuration, token verification, bcrypt hashes, legacy password-hash upgrades, and long passwords; `go test ./...` also checks that all packages compile.

## Documentation

- [Frontend README](./frontend/README.md)
- [Frontend getting started](./frontend/docs/getting-started.md)
- [Frontend testing guide](./frontend/docs/testing.md)
- [Backend README](./backend/README.md)
- [Backend documentation index](./backend/docs/README.md)
- [Security workflow](./.github/workflows/security.yml)

