# Root User & Group API Quick Reference

## Group Management Endpoints

### Create Group
```bash
POST /api/root/groups
Authorization: Bearer <JWT_ROOT>
Content-Type: application/json

{
  "name": "engineering"
}

# Response: 201 Created
{
  "group": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "engineering",
    "created_at": "2026-02-05T10:00:00Z"
  }
}
```

### List Groups
```bash
GET /api/root/groups
Authorization: Bearer <JWT_ROOT>

# Response: 200 OK
{
  "groups": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "engineering",
      "created_at": "2026-02-05T10:00:00Z"
    }
  ]
}
```

### Add User to Group
```bash
POST /api/root/groups/members/add
Authorization: Bearer <JWT_ROOT>
Content-Type: application/json

{
  "group_id": "550e8400-e29b-41d4-a716-446655440000",
  "username": "alice"
}

# Response: 200 OK
{
  "message": "User added to group successfully"
}
```

### Remove User from Group
```bash
POST /api/root/groups/members/remove
Authorization: Bearer <JWT_ROOT>
Content-Type: application/json

{
  "group_id": "550e8400-e29b-41d4-a716-446655440000",
  "username": "alice"
}

# Response: 200 OK
{
  "message": "User removed from group successfully"
}
```

### Get Group Members
```bash
POST /api/root/groups/members
Authorization: Bearer <JWT_ROOT>
Content-Type: application/json

{
  "group_id": "550e8400-e29b-41d4-a716-446655440000"
}

# Response: 200 OK
{
  "members": ["alice", "bob", "charlie"]
}
```

### Delete Group
```bash
POST /api/root/groups/delete
Authorization: Bearer <JWT_ROOT>
Content-Type: application/json

{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}

# Response: 200 OK
{
  "message": "Group deleted successfully"
}
```

## Root Admin Endpoints

### List All Files
```bash
GET /api/root/files
Authorization: Bearer <JWT_ROOT>

# Response: 200 OK
{
  "files": [
    {
      "file_id": "12345678-1234-5678-1234-567812345678",
      "uploader": "alice",
      "filename": "report.txt.encrypted",
      "created_at": "2026-02-05T10:00:00Z"
    }
  ]
}
```

### View All Audit Logs
```bash
GET /api/root/files/{file_id}/audit
Authorization: Bearer <JWT_ROOT>

# Response: 200 OK
{
  "audit_logs": [
    {
      "id": 1,
      "file_id": "12345678-1234-5678-1234-567812345678",
      "username": "alice",
      "action": "UPLOAD",
      "timestamp": "2026-02-05T10:00:00Z",
      "ip": "192.168.1.1"
    },
    {
      "id": 2,
      "file_id": "12345678-1234-5678-1234-567812345678",
      "username": "bob",
      "action": "DOWNLOAD",
      "timestamp": "2026-02-05T10:05:00Z",
      "ip": "192.168.1.2"
    }
  ]
}
```

## File Upload with Groups

### Upload with Group Recipients
```bash
POST /api/files/upload
Authorization: Bearer <JWT_TOKEN>
Content-Type: multipart/form-data

--boundary
Content-Disposition: form-data; name="encrypted_file"; filename="data.bin"
Content-Type: application/octet-stream

[BINARY ENCRYPTED DATA]
--boundary
Content-Disposition: form-data; name="metadata"
Content-Type: application/json

{
  "filename": "report.txt.encrypted",
  "recipients": ["alice", "bob"],
  "groups": ["engineering"],
  "hash_algorithm": "SHA256",
  "plaintext_hash": "abc123def456..."
}
--boundary--

# Response: 201 Created
{
  "file_id": "12345678-1234-5678-1234-567812345678",
  "message": "File uploaded successfully"
}
```

Backend automatically:
1. Expands "engineering" group to its members
2. Deduplicates the full recipient list
3. Stores only usernames in ACL (not group names)
4. Verifies uploader is in final recipient list

## Error Cases

### Not Root (403 Forbidden)
```json
{
  "error": "Access denied"
}
```

### Group Already Exists (409 Conflict)
```json
{
  "error": "Group already exists"
}
```

### Group Not Found (404 Not Found)
```json
{
  "error": "Group not found"
}
```

### User Not Found (404 Not Found)
```json
{
  "error": "User not found"
}
```

### Uploader Not in Recipients (400 Bad Request)
```json
{
  "error": "Uploader must be in recipient list"
}
```

## Important Notes

1. **Root cannot download:** Root user has no special download rights. Root is subject to same ACL checks.
2. **Groups expanded at upload:** Groups are converted to usernames once, not stored as group references.
3. **No re-encryption:** File sharing never modifies the encrypted file content.
4. **Immutable audit logs:** All group operations are logged and cannot be deleted.
5. **JWT includes is_root:** Login token contains `is_root` claim for fast authorization checks.

## Database Impact

- Users table: Added `is_root` boolean column
- New tables: `groups`, `group_members`
- Audit logs: Records group operations as regular file events

All cryptographic operations remain client-side only.
