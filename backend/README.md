# SudoSecure Backend

A secure file-sharing platform backend built in Go with JWT authentication, MySQL database, and end-to-end encryption support (client-side only).

## Architecture

- **Language:** Go 1.27.5
- **Database:** MySQL 8.0
- **Storage:** Local filesystem (streaming)
- **Authentication:** JWT tokens
- **API Framework:** Gorilla Mux
- **HTTP Server:** Standard library (streaming support)

## Project Structure

```
backend/
├── cmd/server/           # Application entry point
├── internal/
│   ├── auth/            # JWT and password utilities
│   ├── db/              # Database layer (repository pattern)
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # Middleware (JWT auth)
│   ├── storage/         # File storage layer (filesystem)
│   └── audit/           # Audit logging
├── migrations/          # SQL schema migrations
├── go.mod              # Go module definition
├── go.sum              # Go module checksums
├── Dockerfile          # Container build
└── docker-compose.yml  # Local development stack
```

## Key Design Decisions

### 1. **No Cryptographic Operations in Backend**
The backend is **cryptographically blind** - it never:
- Encrypts, decrypts, or verifies signatures
- Handles private keys
- Inspects file contents
- Modifies encrypted data

All cryptographic guarantees are implemented client-side using OpenPGP.

### 2. **Username-Based Access Control**
- File recipients are stored by username in the `file_recipients` table
- Access checks use simple username lookups, not cryptographic verification
- Share/revoke operations only update the ACL

### 3. **Streaming File Handling**
- Uploads/downloads stream directly to/from disk
- Files stored as raw binary blobs (never re-encoded)
- Max file size: 50MB (enforced via `io.LimitReader`)

### 4. **Append-Only Audit Logs**
- Immutable audit trail for UPLOAD, DOWNLOAD, SHARE, REVOKE actions
- Includes username, timestamp, IP address
- Indexed for efficient querying

### 5. **Database Schema**
- **users:** User credentials (password stored as bcrypt hash; legacy SHA-256 hashes upgrade after successful login)
- **public_keys:** PGP public keys (stored verbatim)
- **files:** File metadata (filename, hash, uploader)
- **file_recipients:** ACL entries (file → user mappings)
- **audit_logs:** Append-only event log

## API Endpoints

All endpoints require JWT authentication (except `/api/auth/*`):

### Authentication
- `POST /api/auth/register` - Register user with public key
- `POST /api/auth/login` - Login and get tokens

### User Directory
- `GET /api/users` - List users (without public keys)

### Public Keys
- `GET /api/keys/{username}` - Get public key by username
- `POST /api/keys/bulk` - Batch fetch public keys

### Files
- `POST /api/files/upload` - Upload encrypted file (multipart)
- `GET /api/files/{file_id}/download` - Download encrypted file
- `GET /api/files/{file_id}/metadata` - Get file metadata
- `POST /api/files/{file_id}/share` - Add user to ACL
- `POST /api/files/{file_id}/revoke` - Remove user from ACL
- `GET /api/files/{file_id}/audit` - View audit log

## Constraints Enforced

1. **Upload Validation:** Uploader MUST be in recipient list
2. **Access Control:** Download access based on ACL membership
3. **File Size:** Maximum 50MB per file
4. **Share Operations:** Only uploader can share/revoke
5. **Audit Access:** Only uploader can view audit logs
6. **No Re-encryption:** Share operations never modify encrypted data

## Running the Backend

### Local Development with Docker Compose

From the repository root, copy `backend/.env.example` to `backend/.env` and set both required values. Then create `backend/config.yaml` from the configuration example:

```bash
cp backend/.env.example backend/.env
cp backend/config.example.yaml backend/config.yaml
```

Edit both files before starting the services:

```bash
cd backend
docker compose up --build
```

This starts:
- MySQL database (port 3306)
- Go backend server (port 8081 on the host)

### Manual Setup

1. Start MySQL:
```bash
mysql -u root -p < migrations/001_init_schema.sql
```

2. Create configuration:
```bash
cp config.example.yaml config.yaml
# Edit config.yaml and set the database DSN and a unique JWT secret.
```

3. Build and run:
```bash
go build -o server ./cmd/server
./server -config config.yaml
```

### Using Environment Variables

Instead of config file, you can use environment variables:

```bash
export MYSQL_ROOT_PASSWORD="<set-a-local-database-password>"
export DATABASE_URL="root:${MYSQL_ROOT_PASSWORD}@tcp(localhost:3306)/sudosecure"
export JWT_SECRET="$(openssl rand -hex 32)"
export SERVER_ADDR=":8080"
export STORAGE_DIR="./data/files"

./server -config config.yaml  # Env vars override config file
```

## Testing

```bash
# Register user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "email": "alice@example.com",
    "password": "secret",
    "public_key": "-----BEGIN PGP PUBLIC KEY BLOCK-----..."
  }'

# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "alice", "password": "secret"}'

# List users
curl -H "Authorization: Bearer <token>" http://localhost:8080/api/users
```

## Security Considerations

### Backend-Enforced Constraints
- JWT tokens expire after 24 hours
- Passwords are stored with bcrypt; legacy SHA-256 hashes are upgraded after a successful login.
- File storage restricted to 0600 permissions
- Audit logs are append-only (cannot be deleted/modified)
- Access control is purely metadata-based (usernames)

### Client-Side Responsibilities
- Generate and manage PGP key pairs
- Encrypt files before upload
- Verify file integrity (using plaintext_hash)
- Decrypt files after download
- Verify signatures

## Dependencies

- `github.com/golang-jwt/jwt/v5` - JWT token generation/verification
- `github.com/google/uuid` - UUID generation for file IDs
- `github.com/gorilla/mux` - HTTP router
- `github.com/go-sql-driver/mysql` - MySQL driver

The backend uses `golang.org/x/crypto/bcrypt` for password hashing and `github.com/golang-jwt/jwt/v5` for signed tokens.

## Configuration

The backend uses a YAML configuration file. See the [configuration guide](docs/config.md) for details.

### Quick Start

```bash
# Create config from template
cp config.example.yaml config.yaml

# Edit and customize (change jwt_secret especially!)
nano config.yaml

# Run with config
./server -config config.yaml
```

### Configuration Files

- `config.example.yaml` - Template with all available options
- `config.yaml` - Your configuration (not committed to git)

### Environment Variables

Environment variables can override config file settings:

- `DATABASE_URL` - MySQL connection string
- `JWT_SECRET` - JWT signing secret
- `SERVER_ADDR` - HTTP server address
- `STORAGE_DIR` - File storage directory
- `LOG_LEVEL` - Logging verbosity

Example:
```bash
export JWT_SECRET="production-secret-key"
./server -config config.yaml
```

## License

[Add your license here]
