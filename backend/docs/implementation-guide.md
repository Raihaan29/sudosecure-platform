# Implementation Guide - SudoSecure Backend

This document explains the backend architecture and implementation details.

## Core Principles

### 1. Cryptographic Blindness
The backend **never** performs cryptographic operations. This is absolute.

- ✅ Store files as opaque binary blobs
- ✅ Accept and return public keys verbatim
- ✅ Trust client-side encryption/signing
- ❌ Never decrypt files
- ❌ Never verify signatures
- ❌ Never inspect file contents
- ❌ Never store private keys

### 2. Username-Based Identity
Users are identified by username throughout:

```go
// All ACL checks use username
canAccess, err := repo.CanAccessFile(fileID, username)

// Share operations reference username
repo.AddFileRecipient(fileID, recipientUsername)
```

Not UUIDs, not email, not cryptographic fingerprints for access control.

### 3. Upload Requirements
File uploads have strict validation:

```go
// Uploader MUST be in recipient list
uploaderInRecipients := false
for _, recipient := range metadata.Recipients {
    if recipient == username {
        uploaderInRecipients = true
        break
    }
}
if !uploaderInRecipients {
    return "Uploader must be in recipient list"
}
```

This ensures the uploader doesn't unintentionally exclude themselves.

## Request Flow Examples

### Registration

```
POST /api/auth/register
│
├─ Parse username, email, password, public_key
├─ Check if user exists
├─ Hash password with bcrypt
├─ Create user record
├─ Store public key verbatim
└─ Return 201 Created
```

### File Upload

```
POST /api/files/upload
│
├─ Extract username from JWT context
├─ Parse multipart form (encrypted_file, metadata)
├─ Validate: uploader in recipients list
├─ Generate UUID for file_id
├─ Stream file to storage (max 50MB)
├─ Create file record with metadata
├─ Add all recipients to file_recipients table
├─ Log UPLOAD event
└─ Return file_id
```

### File Download

```
GET /api/files/{file_id}/download
│
├─ Extract username from JWT
├─ Verify file exists
├─ Check ACL: username in file_recipients
├─ Stream file from storage to client
├─ Log DOWNLOAD event
└─ Close file handle
```

### File Share

```
POST /api/files/{file_id}/share
│
├─ Extract username from JWT (who's sharing)
├─ Get file metadata
├─ Verify: username == file.uploader
├─ Parse request body (username to add)
├─ Verify recipient user exists
├─ Insert into file_recipients table
├─ Log SHARE event (uploader logged)
└─ Return success
```

## Database Relationships

```
users
├─ PRIMARY KEY: username
└─ FOREIGN KEY TARGETS: public_keys, files (uploader), file_recipients, audit_logs

public_keys
├─ PRIMARY KEY: username
├─ FOREIGN KEY: users(username)
└─ Stores PGP keys verbatim (never touched)

files
├─ PRIMARY KEY: file_id (UUID)
├─ FOREIGN KEY: users(username) [uploader]
└─ Stores only metadata (filename, hash, size)

file_recipients (ACL)
├─ PRIMARY KEY: (file_id, username)
├─ FOREIGN KEY: files(file_id), users(username)
└─ Represents who can download

audit_logs
├─ PRIMARY KEY: id (auto-increment)
├─ FOREIGN KEY: files(file_id), users(username)
├─ Append-only (never delete/update)
└─ Actions: UPLOAD, DOWNLOAD, SHARE, REVOKE
```

## Key Implementation Patterns

### 1. JWT Authentication

```go
// Generate token on login
token, err := auth.GenerateToken(username)

// Verify token in middleware
claims, err := auth.VerifyToken(tokenString)

// Extract username in handlers
username := middleware.GetUsernameFromContext(r)
```

### 2. Streaming File Upload

```go
// Parse multipart form with size limit
r.ParseMultipartForm(50 * 1024 * 1024)

// Get file handle
file, _, err := r.FormFile("encrypted_file")
defer file.Close()

// Stream to storage (with LimitReader for enforcing max size)
limitedReader := io.LimitReader(file, 50*1024*1024)
written, err := fs.storage.SaveFile(fileID, limitedReader)
```

### 3. Streaming File Download

```go
// Get file reader from storage
fileReader, err := h.storage.GetFile(fileID)
defer fileReader.Close()

// Stream to HTTP response
w.Header().Set("Content-Type", "application/octet-stream")
io.Copy(w, fileReader)
```

### 4. Access Control

```go
// Check if user can access file
canAccess, err := h.repo.CanAccessFile(fileID, username)
if !canAccess {
    return "Access denied"
}
```

### 5. Audit Logging

```go
// Log action with user, timestamp, IP
event := &db.AuditLog{
    FileID:    fileID,
    Username:  username,
    Action:    "UPLOAD",
    Timestamp: time.Now(),
    IP:        middleware.GetClientIP(r),
}
h.repo.LogAuditEvent(event)
```

## Error Handling Strategy

- **401 Unauthorized:** Missing/invalid JWT token
- **403 Forbidden:** User lacks permission (not in ACL, not uploader)
- **404 Not Found:** File/user/key doesn't exist
- **409 Conflict:** User already exists (on register)
- **400 Bad Request:** Invalid request format or missing fields
- **413 Payload Too Large:** File exceeds 50MB
- **500 Internal Server Error:** Database/storage errors

## Security Hardening

### Current Implementation
- bcrypt password hashing with legacy SHA-256 hash upgrades
- 600 permissions on stored files
- Append-only audit logs
- Username-based ACL (simple, sufficient for spec)

### Production Recommendations
- Store passwords with bcrypt and upgrade legacy SHA-256 hashes after successful login.
- Implement rate limiting on auth endpoints
- Add HTTPS/TLS support
- Rotate JWT secret regularly
- Monitor audit logs for suspicious activity
- Add request logging/tracing
- Implement token refresh mechanism
- Add CORS headers (if frontend is separate)

## Common Pitfalls to Avoid

1. **❌ Never re-encrypt files on share**
   - Files are immutable encrypted blobs
   - Share only updates ACL

2. **❌ Never inspect file contents**
   - Just store as binary
   - Don't try to validate format

3. **❌ Never assume crypto access = download permission**
   - ACL is username-based, not cryptographic
   - A client might have the correct key but no download access

4. **❌ Never allow uploader to exclude themselves**
   - Validate uploader is in recipients

5. **❌ Never delete audit logs**
   - Logs are append-only
   - If you need to remove events, that's a new audit entry

## Testing Checklist

- [ ] User registration with validation
- [ ] User login with correct/incorrect passwords
- [ ] JWT token generation and validation
- [ ] File upload with uploader validation
- [ ] File upload rejects uploader not in recipients
- [ ] File download requires ACL membership
- [ ] File metadata returns only to authorized users
- [ ] Share operation only works for uploader
- [ ] Revoke operation only works for uploader
- [ ] Audit logs are append-only
- [ ] Audit logs include timestamp and IP
- [ ] File size limit (50MB) is enforced
- [ ] Files stored as binary (no re-encoding)
- [ ] Concurrent uploads/downloads don't corrupt files
- [ ] Database transactions maintain integrity

## Future Enhancements

If requirements expand:

1. **File versioning** - Track multiple versions of files
2. **Expiration** - Auto-delete files after N days
3. **Rate limiting** - Prevent DoS attacks
4. **Webhook notifications** - Notify on share/revoke
5. **Search** - Find files by name/uploader
6. **Batch operations** - Share with multiple users at once
7. **Key rotation** - Maintain multiple public keys per user
8. **Time-limited access** - Temporary file sharing
9. **View-only mode** - Prevent client from decrypting
10. **Compliance reporting** - Generate audit reports

All enhancements must maintain the cryptographic blindness principle.
