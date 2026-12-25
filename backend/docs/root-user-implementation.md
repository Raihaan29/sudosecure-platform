# Root User & Group Management Implementation

## Overview
Implemented complete root user functionality and group-based file sharing for the SudoSecure backend.

## Changes Made

### 1. Database Schema (`migrations/001_init_schema.sql`)

**Added `is_root` column to `users` table:**
```sql
is_root BOOLEAN DEFAULT FALSE
INDEX idx_is_root (is_root)
```

**Created `groups` table:**
```sql
id VARCHAR(36) PRIMARY KEY
name VARCHAR(255) UNIQUE
created_at TIMESTAMP
```

**Created `group_members` table:**
```sql
group_id VARCHAR(36) (FK to groups)
username VARCHAR(255) (FK to users)
Composite PK: (group_id, username)
```

### 2. Authentication Updates

**JWT Claims now include `is_root`:**
```go
type Claims struct {
    Username string
    IsRoot   bool  // NEW
    jwt.RegisteredClaims
}
```

**GenerateToken signature updated:**
```go
// Before: GenerateToken(username string) (string, error)
// After:  GenerateToken(username string, isRoot bool) (string, error)
```

All token generation calls updated to pass `is_root` from user record.

### 3. Middleware Enhancements

**JWT middleware now extracts `is_root` claim:**
```go
ctx = context.WithValue(ctx, "is_root", claims.IsRoot)
```

**New context helper:**
```go
func GetIsRootFromContext(r *http.Request) bool
```

### 4. Database Repository (`internal/db/repository.go`)

**User struct enhanced:**
```go
type User struct {
    Username  string
    Email     string
    Password  string
    IsRoot    bool  // NEW
    CreatedAt time.Time
}
```

**New types:**
```go
type Group struct {
    ID   string
    Name string
    CreatedAt time.Time
}

type GroupMember struct {
    GroupID   string
    Username  string
    CreatedAt time.Time
}
```

**New repository methods:**
- `CreateGroup(group *Group) error`
- `GetGroup(name string) (*Group, error)`
- `GetGroupByID(id string) (*Group, error)`
- `ListGroups() ([]*Group, error)`
- `DeleteGroup(id string) error`
- `AddGroupMember(groupID, username string) error`
- `RemoveGroupMember(groupID, username string) error`
- `GetGroupMembers(groupID string) ([]string, error)`
- `GetGroupMembersForNames(groupNames []string) ([]string, error)` - Batch expand
- `ListAllFiles() ([]*FileListItem, error)` - For root user
- `GetAllAuditLogs() ([]*AuditLog, error)` - For root user

### 5. Root Handler (`internal/handlers/root.go`)

**New handler with root-only operations:**

**File Management (root only):**
- `ListFiles()` - GET /api/root/files - Lists all files
- `GetAudit()` - GET /api/root/files/{file_id}/audit - All audit logs

**Group Management (root only):**
- `CreateGroup()` - POST /api/root/groups - Create group
- `ListGroups()` - GET /api/root/groups - List all groups
- `DeleteGroup()` - POST /api/root/groups/delete - Delete group
- `AddGroupMember()` - POST /api/root/groups/members/add - Add user to group
- `RemoveGroupMember()` - POST /api/root/groups/members/remove - Remove user from group
- `GetGroupMembers()` - POST /api/root/groups/members - List group members

All endpoints check `middleware.GetIsRootFromContext(r)` and return 403 Forbidden if not root.

### 6. File Upload Enhancement (`internal/handlers/file.go`)

**Groups support in file sharing:**

Metadata now accepts:
```json
{
    "filename": "...",
    "recipients": ["user1", "user2"],
    "groups": ["engineering", "management"],  // NEW
    "hash_algorithm": "SHA256",
    "plaintext_hash": "..."
}
```

**Group expansion logic:**
1. Accept both `recipients` (usernames) and `groups` (group names)
2. Expand group names to usernames via `GetGroupMembersForNames()`
3. Deduplicate combined list
4. Validate uploader is in final recipient list
5. Store only usernames in ACL (groups not stored, only expanded)

**Backend never:**
- Re-encrypts files when sharing
- Modifies file contents
- Stores group references in ACL

### 7. Router Updates (`cmd/server/main.go`)

**Registered root handler:**
```go
rootHandler := handlers.NewRootHandler(dbRepo)
```

**Added protected root endpoints:**
```
GET    /api/root/files
GET    /api/root/files/{file_id}/audit
GET    /api/root/groups
POST   /api/root/groups
POST   /api/root/groups/delete
POST   /api/root/groups/members/add
POST   /api/root/groups/members/remove
POST   /api/root/groups/members
```

All require `is_root = true` in JWT token.

## Access Control Rules

### Root User Privileges
- ✅ Create/delete groups
- ✅ Assign/remove users from groups
- ✅ List all files
- ✅ View all audit logs
- ❌ Cannot download files (ACL-based)
- ❌ Cannot decrypt files

### Regular User Privileges
- ✅ Upload files (with recipient list)
- ✅ Download shared files (ACL-based)
- ✅ Manage own file ACLs (share/revoke)
- ✅ View own audit logs
- ❌ Cannot create groups
- ❌ Cannot view other users' audit logs

### File Sharing Rules
- Uploader **must** be in recipient list on upload
- Can share with individual users or groups
- Groups are expanded to usernames before storage
- Share/revoke only modify ACL (never touch encrypted file)
- Uploader can only share/revoke own files

## Example Workflows

### Create Group and Share File with It
1. Root creates group: `POST /api/root/groups` → {"name": "engineering"}
2. Root adds users: `POST /api/root/groups/members/add` → {"group_id": "...", "username": "alice"}
3. User uploads file with groups: `POST /api/files/upload` → {"recipients": ["alice"], "groups": ["engineering"]}
4. Backend expands group, stores unique usernames in ACL

### Root Views All Files
1. Root calls: `GET /api/root/files`
2. Returns all file metadata (filename, uploader, date)
3. Can view audit logs: `GET /api/root/files/{file_id}/audit`
4. Cannot download (no ACL entry)

## Security Properties

- ✅ Root cannot bypass ACL (no special download privileges)
- ✅ Root cannot decrypt files (no key access)
- ✅ Groups expanded at upload time, not stored
- ✅ All group operations logged to audit
- ✅ Access control enforced in every handler
- ✅ JWT claims verified before context use
- ✅ No cryptographic operations in backend

## Testing Checklist

- [ ] Create user with `is_root = true`
- [ ] Login and verify JWT contains `is_root: true`
- [ ] Non-root cannot access /api/root/* endpoints
- [ ] Root can create/list/delete groups
- [ ] Root can add/remove group members
- [ ] Root can list all files
- [ ] Root can view all audit logs
- [ ] File upload with groups expands correctly
- [ ] Groups deduplicated in recipients
- [ ] Uploader must be in recipients (including group members)
- [ ] Non-root cannot see /api/root/* endpoints
- [ ] Share/revoke only modify ACL, not files

## Build Status
✅ Compilation successful - No errors
✅ Binary size: 11M
✅ All dependencies resolved
