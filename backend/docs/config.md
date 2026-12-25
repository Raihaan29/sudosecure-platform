# Configuration Guide

This document explains how to configure the SudoSecure backend using the `config.yaml` file.

## Quick Start

1. **Create config file from template:**
   ```bash
   cp config.example.yaml config.yaml
   ```

2. **Edit the configuration:**
   ```bash
   nano config.yaml  # or your preferred editor
   ```

3. **Run the server:**
   ```bash
   ./server -config config.yaml
   ```

## Configuration File Format

The configuration uses YAML format. All settings are optional and have sensible defaults.

### Server Configuration

```yaml
server:
  addr: ":8080"           # HTTP listen address
  read_timeout: 30        # Read timeout in seconds
  write_timeout: 30       # Write timeout in seconds
  idle_timeout: 120       # Idle timeout in seconds
```

**Options:**
- `addr` - HTTP server address (default: `:8080`)
  - Format: `":<port>"` or `"<host>:<port>"`
  - Example: `":8080"`, `"0.0.0.0:3000"`

- `read_timeout` - Maximum time to read HTTP request (default: 30s)
- `write_timeout` - Maximum time to write HTTP response (default: 30s)
- `idle_timeout` - Maximum time for keep-alive connection (default: 120s)

### Database Configuration

```yaml
database:
  dsn: ""
  max_open_conns: 25      # Maximum open connections
  max_idle_conns: 5       # Maximum idle connections
  conn_max_lifetime: 300  # Connection max lifetime in seconds
```

**Options:**
- `dsn` - MySQL connection string (Data Source Name)
  - Format: `username:password@tcp(host:port)/database`
  - Example: `"username:<password>@tcp(localhost:3306)/sudosecure"`
  - For Docker: `"username:<password>@tcp(mysql:3306)/sudosecure"`

- `max_open_conns` - Maximum number of open connections (default: 25)
  - Set based on your database capacity
  - Higher values = more concurrent requests

- `max_idle_conns` - Maximum idle connections in pool (default: 5)
  - Reduces connection overhead
  - Too high wastes database resources

- `conn_max_lifetime` - Connection lifetime in seconds (default: 300)
  - Closes and recreates connections after this time
  - Useful for cloud databases with connection limits

### Authentication Configuration

```yaml
auth:
  jwt_secret: ""
  token_expiry_hours: 24
```

**Options:**
- `jwt_secret` - Secret key for signing JWT tokens
  - Must contain at least 32 bytes; generate with `openssl rand -hex 32`.
  - The server refuses to start if this value is missing or shorter than 32 bytes.
  - Keep this secret - don't commit to version control

- `token_expiry_hours` - JWT token expiration in hours (default: 24)
  - Shorter = more secure, requires more re-logins
  - Longer = less secure, more convenience

- Passwords are stored with bcrypt. Existing SHA-256 password hashes are upgraded after a successful login.

### File Storage Configuration

```yaml
storage:
  directory: "./data/files"      # Storage directory path
  max_file_size_mb: 50           # Maximum file size in MB
  file_permissions: 0o600        # File permissions (octal)
  dir_permissions: 0o700         # Directory permissions (octal)
```

**Options:**
- `directory` - Where to store encrypted files (default: `./data/files`)
  - Can be absolute or relative path
  - Must have write permissions
  - Example: `/var/lib/sudosecure/files`

- `max_file_size_mb` - Maximum upload file size (default: 50MB)
  - Set to 0 for unlimited (not recommended)
  - Prevents storage exhaustion attacks

- `file_permissions` - Unix file permissions for stored files (default: `0o600`)
  - `0o600` = read/write for owner only (recommended)
  - `0o644` = read for all, write for owner

- `dir_permissions` - Unix directory permissions (default: `0o700`)
  - `0o700` = owner only (recommended)
  - `0o755` = everyone can read/execute

### Audit Logging Configuration

```yaml
audit:
  enabled: true              # Enable audit logging
  log_level: "INFO"          # Log level
```

**Options:**
- `enabled` - Enable/disable audit logging (default: true)
  - Should always be true in production

- `log_level` - Logging verbosity (default: "INFO")
  - Options: "DEBUG", "INFO", "WARN", "ERROR"
  - DEBUG = verbose, INFO = normal, ERROR = minimal

### CORS Configuration

```yaml
cors:
  allowed_origins:
    - "http://localhost:3000"
    - "https://example.com"
  allowed_methods:
    - "GET"
    - "POST"
    - "OPTIONS"
  allowed_headers:
    - "Content-Type"
    - "Authorization"
  allow_credentials: true
```

**Options:**
- `allowed_origins` - Allowed frontend domains
  - Add your frontend domain here
  - For local development: `"http://localhost:3000"`
  - For production: `"https://yourdomain.com"`

- `allowed_methods` - Allowed HTTP methods
  - Typically: GET, POST, OPTIONS

- `allowed_headers` - Allowed request headers
  - Must include "Authorization" for JWT

- `allow_credentials` - Allow credentials in CORS (default: true)

## Environment Variable Overrides

Environment variables can override config file settings:

```bash
# These env vars override config.yaml
export DATABASE_URL="root:${MYSQL_ROOT_PASSWORD}@tcp(db:3306)/sudosecure"
export JWT_SECRET="production-secret-key"
export SERVER_ADDR=":3000"
export STORAGE_DIR="/var/lib/sudosecure/files"
export LOG_LEVEL="DEBUG"

./server -config config.yaml
```

## Development Configuration

For local development, use the provided `config.yaml`:

```bash
make config  # Creates config.yaml from template
make run     # Runs with config.yaml
```

## Production Configuration

Before deploying to production:

1. **Change JWT secret:**
   ```bash
   openssl rand -hex 32
   # Copy the output and paste into config.yaml
   ```

2. **Configure database:**
   ```yaml
   database:
     dsn: "prod_user:strong_password@tcp(prod-db.example.com:3306)/sudosecure"
     max_open_conns: 50
     max_idle_conns: 10
   ```

3. **Set storage path:**
   ```yaml
   storage:
     directory: "/var/lib/sudosecure/files"
     max_file_size_mb: 100  # Adjust based on your needs
   ```

4. **Configure CORS:**
   ```yaml
   cors:
     allowed_origins:
       - "https://yourdomain.com"
       - "https://www.yourdomain.com"
   ```

5. **Use environment variables for secrets:**
   ```bash
   export JWT_SECRET=$(openssl rand -hex 32)
   export DATABASE_URL="prod_user:strong_password@tcp(prod-db:3306)/sudosecure"
   ```

6. **Run with production config:**
   ```bash
   ./server -config /etc/sudosecure/config.yaml
   ```

## Docker Deployment

For Docker Compose:

```bash
# Edit config for Docker
cp config.example.yaml config.yaml
nano config.yaml

# Update database DSN to use MySQL container name:
# dsn: "root:${MYSQL_ROOT_PASSWORD}@tcp(mysql:3306)/sudosecure"

# Run
docker-compose up
```

## Configuration Validation

The server validates the configuration on startup:

```
✓ Configuration loaded from config.yaml
✓ Connected to database
✓ Using storage directory: ./data/files
Server listening on :8080
```

Errors will be shown if configuration is invalid:

```
Invalid configuration: auth.jwt_secret must be set and changed from default
```

## Security Best Practices

1. **Never commit secrets to version control:**
   ```bash
   echo "config.yaml" >> .gitignore
   ```

2. **Use strong JWT secret:**
   ```bash
   openssl rand -hex 32
   ```

3. **Restrict file permissions:**
   ```yaml
   storage:
     file_permissions: 0o600
     dir_permissions: 0o700
   ```

4. **Limit file size:**
   ```yaml
   storage:
     max_file_size_mb: 50
   ```

5. **Configure CORS properly:**
   - Only allow trusted origins
   - Don't use `*` in production

6. **Set appropriate timeouts:**
   - Read/write: 30 seconds (adjust based on file sizes)
   - Idle: 120 seconds

## Configuration Examples

### Local Development
```yaml
server:
  addr: ":8080"
database:
  dsn: ""
auth:
  jwt_secret: ""
storage:
  directory: "./data/files"
```

### Docker Development
```yaml
server:
  addr: ":8080"
database:
  dsn: ""
auth:
  jwt_secret: ""
storage:
  directory: "/app/data/files"
```

### Production
```yaml
server:
  addr: ":8080"
  read_timeout: 60
  write_timeout: 60
database:
  dsn: "prod_user:strong_pass@tcp(prod-db.internal:3306)/sudosecure"
  max_open_conns: 50
auth:
  jwt_secret: ""
storage:
  directory: "/var/lib/sudosecure/files"
  max_file_size_mb: 100
cors:
  allowed_origins:
    - "https://sudosecure.example.com"
```

## Troubleshooting

**"config.yaml: no such file"**
- Run `make config` to create from template
- Or specify path: `./server -config /path/to/config.yaml`

**"Invalid configuration"**
- Check JWT secret is set and changed from default
- Verify database DSN is correct
- Ensure storage directory exists or is writable

**"Failed to connect to database"**
- Check database DSN
- Verify MySQL is running
- Test connection: `mysql -u root -p -h localhost sudosecure`

**"Permission denied" on storage directory**
- Ensure directory has write permissions
- Check file/dir permissions in config match actual permissions

---

For more information, see the [backend README](../README.md) and [implementation guide](implementation-guide.md).
