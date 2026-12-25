# Configuration System Overview

## What Changed

The SudoSecure backend now uses a **configuration file system** instead of relying solely on environment variables.

### New Files

1. **`config.yaml`** - Development configuration (created from template, not in git)
2. **`config.example.yaml`** - Template with all available options
3. **`internal/config/config.go`** - Configuration loader and validator
4. **`config.md`** - Detailed configuration documentation

### Updated Files

- **`cmd/server/main.go`** - Now loads config from file with `-config` flag
- **`docker-compose.yml`** - Uses config.yaml and environment variable overrides
- **`Makefile`** - Added `make config` to create config file
- **`.gitignore`** - Added `config.yaml` to prevent committing secrets
- **`go.mod` & `go.sum`** - Added `gopkg.in/yaml.v3` dependency

## How to Use

### 1. Create Configuration

```bash
# Copy template to create config.yaml
cp config.example.yaml config.yaml

# Edit the configuration
nano config.yaml
```

### 2. Run with Configuration

```bash
# Using config file
./server -config config.yaml

# Or with default path
./server
```

### 3. Override with Environment Variables

```bash
export JWT_SECRET="production-key"
export DATABASE_URL="root:pass@tcp(db:3306)/sudosecure"
./server -config config.yaml
```

## Configuration Precedence

1. **Defaults** - Built into code
2. **Config File** - `config.yaml` or specified file
3. **Environment Variables** - Override everything

Example:
```yaml
# config.yaml
database:
  dsn: ""
```

```bash
# Environment override
export DATABASE_URL="prod_user:prod_pass@tcp(prod-db:3306)/sudosecure"
./server -config config.yaml
# Result: Uses prod_user/prod_pass from env var
```

## Configuration Structure

```
server:               # HTTP server settings
  addr              # Listen address (default: :8080)
  read_timeout      # Read timeout in seconds
  write_timeout     # Write timeout in seconds
  idle_timeout      # Idle timeout in seconds

database:           # MySQL settings
  dsn              # Connection string
  max_open_conns   # Connection pool size
  max_idle_conns   # Idle connections in pool
  conn_max_lifetime # Connection lifetime

auth:              # Authentication settings
  jwt_secret       # JWT signing secret (MUST CHANGE!)
  token_expiry_hours # Token expiration

storage:           # File storage settings
  directory        # Where to store files
  max_file_size_mb # Max upload size
  file_permissions # File Unix permissions
  dir_permissions  # Directory Unix permissions

audit:             # Audit logging settings
  enabled          # Enable/disable auditing
  log_level        # Log verbosity

cors:              # CORS settings
  allowed_origins  # Frontend domains
  allowed_methods  # Allowed HTTP methods
  allowed_headers  # Allowed headers
  allow_credentials # Enable credentials
```

## Environment Variables

Supported overrides:

| Environment Variable | Config File | Purpose |
|---------------------|------------|---------|
| `SERVER_ADDR` | `server.addr` | HTTP listen address |
| `DATABASE_URL` | `database.dsn` | MySQL connection string |
| `JWT_SECRET` | `auth.jwt_secret` | JWT signing key |
| `STORAGE_DIR` | `storage.directory` | File storage path |
| `LOG_LEVEL` | `audit.log_level` | Logging verbosity |

## Development Workflow

```bash
# First time setup
make config        # Creates config.yaml from template

# Edit if needed
nano config.yaml

# Run with config
make run           # Automatically uses config.yaml

# Or manually
./server -config config.yaml
```

## Production Deployment

### 1. Create production config

```bash
cp config.example.yaml /etc/sudosecure/config.yaml
```

### 2. Configure sensitive values

```yaml
auth:
  jwt_secret: ""  # Set a unique secret of at least 32 bytes before startup

database:
  dsn: "prod_user:strong_password@tcp(prod-db.internal:3306)/sudosecure"
```

### 3. Run with environment overrides

```bash
export JWT_SECRET=$(openssl rand -hex 32)
export DATABASE_URL="prod:pass@tcp(db:3306)/sudosecure"
./server -config /etc/sudosecure/config.yaml
```

### 4. Keep config.yaml out of git

```bash
# Already in .gitignore
cat .gitignore
# config.yaml
```

## Docker Usage

### With Config File

```bash
# Copy config into container
docker-compose up

# Or manually mount:
docker run -v ./config.yaml:/app/config.yaml backend ./server -config /app/config.yaml
```

### With Environment Variables

```bash
docker-compose up --env-file .env.production
```

Or in `docker-compose.yml`:

```yaml
environment:
  JWT_SECRET: ${JWT_SECRET}
  DATABASE_URL: ${DATABASE_URL}
  SERVER_ADDR: ${SERVER_ADDR}
```

## Configuration Examples

### Minimal (Uses all defaults)

```yaml
# Minimal config
database:
  dsn: ""

auth:
  jwt_secret: ""

storage:
  directory: "./data/files"
```

### Development (Full)

```yaml
server:
  addr: ":8080"
  read_timeout: 30
  write_timeout: 30
  idle_timeout: 120

database:
  dsn: ""
  max_open_conns: 25

auth:
  jwt_secret: ""
  token_expiry_hours: 24

storage:
  directory: "./data/files"
  max_file_size_mb: 50

cors:
  allowed_origins:
    - "http://localhost:3000"
    - "http://localhost:5173"
```

### Production (Secure)

```yaml
server:
  addr: ":8080"
  read_timeout: 60
  write_timeout: 60

database:
  dsn: "produser:strong_pass@tcp(prod-db.internal:3306)/sudosecure"
  max_open_conns: 50
  max_idle_conns: 10

auth:
  jwt_secret: ""
  token_expiry_hours: 24

storage:
  directory: "/var/lib/sudosecure/files"
  max_file_size_mb: 100
  file_permissions: 0o600
  dir_permissions: 0o700

cors:
  allowed_origins:
    - "https://sudosecure.example.com"
    - "https://www.sudosecure.example.com"
```

## Validation

The server validates configuration on startup:

```
✓ Configuration loaded from config.yaml
✓ Connected to database
✓ Using storage directory: ./data/files
Server listening on :8080
```

Validation errors are shown immediately:

```
Invalid configuration: auth.jwt_secret must be set and changed from default
```

## Migration from Environment Variables

If you're currently using environment variables:

1. Create config from template:
   ```bash
   cp config.example.yaml config.yaml
   ```

2. Transfer your values to config.yaml

3. Run either way (both work):
   ```bash
   # Using config file
   ./server -config config.yaml
   
   # Or with env var overrides
   export JWT_SECRET="your-secret"
   ./server -config config.yaml
   ```

## Troubleshooting

**"config.yaml: no such file"**
- Run: `cp config.example.yaml config.yaml`
- Or: `make config`

**"Invalid configuration"**
- Check all required fields are set
- Verify jwt_secret is changed from default
- See error message for which field is invalid

**"Failed to connect to database"**
- Verify `database.dsn` is correct
- Test MySQL connection separately
- Check MySQL is running

**Port already in use**
- Change `server.addr` to different port: `":3000"`
- Or kill process: `lsof -i :8080`

## Security Checklist

- [ ] Changed `jwt_secret` from default
- [ ] `config.yaml` is in `.gitignore`
- [ ] Database credentials are strong
- [ ] CORS origins are restricted
- [ ] File/directory permissions are secure (0o600/0o700)
- [ ] Production config not in git
- [ ] Environment variables for secrets in production
- [ ] Regular audit log review

---

See [config.md](config.md) for detailed configuration options.
