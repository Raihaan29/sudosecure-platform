You are implementing the BACKEND ONLY for a secure file-sharing platform.

The repository contains `openapi.yaml`. You MUST read and implement the API exactly as defined there.

## ABSOLUTE RULES (NON-NEGOTIABLE)

1. DO NOT implement encryption, decryption, signing, or verification.
2. DO NOT handle, store, or request private keys.
3. Treat uploaded files as opaque binary blobs.
4. Enforce access control ONLY using metadata (usernames).
5. All cryptographic guarantees are client-side only.

Any cryptographic logic in the backend is a critical error.

## IMPLEMENTATION - Go Backend

**Tech Stack:** Go 1.27.5 | MySQL 8.0 | Local filesystem storage | JWT auth

**Key Directory:** `/backend/` with structure:
- `cmd/server/main.go` - HTTP server & router setup
- `internal/db/repository.go` - All database queries
- `internal/handlers/{auth,user,key,file}.go` - Endpoint handlers
- `internal/auth/jwt.go` - JWT + password hashing
- `internal/middleware/jwt.go` - JWT validation
- `internal/storage/filesystem.go` - File I/O (streaming)
- `internal/audit/logger.go` - Audit event logging
- `migrations/001_init_schema.sql` - MySQL schema

**Core Pattern - Repository Layer:**
```go
// Database ops through repo interface
repo.CreateUser(user), repo.GetUser(username), repo.UserExists(username)
repo.CreateFile(file), repo.GetFile(fileID)
repo.AddFileRecipient(fileID, username)     // ACL grant
repo.CanAccessFile(fileID, username)        // ACL check (CRITICAL)
repo.RemoveFileRecipient(fileID, username)  // ACL revoke
repo.LogAuditEvent(event)
```

**Critical ACL Implementation:**
ALL access checks use username-based ACL in `file_recipients` table:
```go
canAccess, _ := repo.CanAccessFile(fileID, username)  // NOT crypto-based
if !canAccess { return "Access denied", 403 }
```

## API ENDPOINTS

**No JWT:**
- `POST /api/auth/register` - username, email, password, public_key
- `POST /api/auth/login` - Returns JWT tokens (24hr expiration)

**All others (JWT required):**
- `GET /api/users` - List users (no keys)
- `GET /api/keys/{username}`, `POST /api/keys/bulk` - Get public keys
- `POST /api/files/upload` - Multipart: encrypted_file + metadata
- `GET /api/files/{file_id}/download` - Stream encrypted file to client
- `GET /api/files/{file_id}/metadata` - File + recipients
- `POST /api/files/{file_id}/share` - Add user to ACL (uploader only)
- `POST /api/files/{file_id}/revoke` - Remove user from ACL (uploader only)
- `GET /api/files/{file_id}/audit` - Audit log (uploader only)

## DATABASE SCHEMA

- `users(username, email, password_hash, created_at)` - PK: username
- `public_keys(username, public_key LONGTEXT, fingerprint)` - Stored verbatim
- `files(file_id, uploader, filename, size, plaintext_hash, hash_algorithm)` - File metadata
- `file_recipients(file_id, username)` - **ACL TABLE** - who can download
- `audit_logs(file_id, username, action, timestamp, ip)` - Append-only

## HANDLER TEMPLATE

```go
func (h *Handler) Endpoint(w http.ResponseWriter, r *http.Request) {
    username := middleware.GetUsernameFromContext(r)      // From JWT
    ip := middleware.GetClientIP(r)                       // For audit
    
    // Validate access using ACL
    canAccess, _ := h.repo.CanAccessFile(fileID, username)
    if !canAccess {
        http.Error(w, "Access denied", http.StatusForbidden); return
    }
    
    // Stream files with io.Copy, not buffering
    io.Copy(w, fileReader)
    
    // Log action
    h.auditLogger.LogDownload(fileID, username, ip)
}
```

## CONSTRAINTS

✓ **Uploader MUST be in recipients** on upload (validate before storing)
✓ **50MB file limit** using `io.LimitReader(file, 50*1024*1024)`
✓ **Stream all I/O** - never load files into memory
✓ **Store as raw binary** - never inspect/modify/re-encode
✓ **Share = ACL only** - never re-encrypt or modify file bytes
✓ **Append-only audit logs** - never delete or update records
✓ **Only uploader can share/revoke/audit** - enforce in handlers

## LOCAL DEVELOPMENT

```bash
cd backend/ && docker-compose up
# or: go mod download && go build -o server ./cmd/server && ./server
```

Env vars: `DATABASE_URL`, `JWT_SECRET`, `SERVER_ADDR`, `STORAGE_DIR`

See [backend/README.md](../backend/README.md) and [backend/docs/implementation-guide.md](../backend/docs/implementation-guide.md) for full docs.

## DO NOT IMPLEMENT

- Server-side encryption/decryption/signing
- Key management or escrow
- File inspection or validation
- Retroactive cryptographic revocation
- File re-encryption on share
- Crypto libraries
