# Configuration System Implementation Summary

## Overview

The SudoSecure backend now has a **professional configuration system** using YAML files with environment variable overrides, replacing the previous environment-variable-only approach.

## Files Added/Modified

### New Files (5)

1. **`config.yaml`** - Development configuration file (auto-created, not in git)
2. **`../config.example.yaml`** - Template with all options and documentation
3. **`../internal/config/config.go`** - Configuration loader with validation
4. **`config.md`** - Detailed configuration reference
5. **`configuration.md`** - Configuration system overview

### Modified Files (6)

1. **`cmd/server/main.go`** - Now loads config from file with `-config` flag
2. **`docker-compose.yml`** - Uses config.yaml, supports env var overrides
3. **`Makefile`** - Added `make config` command
4. **`.gitignore`** - Added `config.yaml` and `server` binary
5. **`go.mod`** - Added `gopkg.in/yaml.v3` dependency
6. **`go.sum`** - Updated with yaml.v3 hashes
7. **`README.md`** - Updated with config instructions

## Key Features

### ✅ YAML Configuration File

```yaml
server:
  addr: ":8080"
  read_timeout: 30
  write_timeout: 30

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
```

### ✅ Environment Variable Overrides

```bash
export JWT_SECRET="production-secret"
export DATABASE_URL="prod:pass@tcp(db:3306)/sudosecure"
./server -config config.yaml
# Env vars override config file values
```

### ✅ Automatic Defaults

All settings have sensible defaults, so minimal config needed:

```yaml
database:
  dsn: ""
auth:
  jwt_secret: ""
```

### ✅ Validation

Server validates config on startup:

```
✓ Configuration loaded from config.yaml
✓ Connected to database
✓ Using storage directory: ./data/files
Server listening on :8080
```

### ✅ Security

- Config file is in `.gitignore` (secrets not in git)
- Template provided for reference (`config.example.yaml`)
- Production deployment uses env vars for secrets

## Configuration Precedence

1. **Defaults** - Built into code
2. **YAML File** - Overrides defaults
3. **Environment Variables** - Override everything

## How to Use

### Development

```bash
# Create config
cp config.example.yaml config.yaml

# Edit if needed
nano config.yaml

# Run
./server -config config.yaml

# Or use make
make config  # Creates config.yaml
make run     # Runs with config.yaml
```

### Docker

```bash
# Config automatically mounted
docker-compose up

# Override with env vars if needed
export JWT_SECRET=$(openssl rand -hex 32)
docker-compose up
```

### Production

```bash
# Generate strong secret
openssl rand -hex 32

# Create production config
cp config.example.yaml /etc/sudosecure/config.yaml

# Edit with production values
nano /etc/sudosecure/config.yaml

# Run with env var overrides for secrets
export JWT_SECRET="<generated-secret>"
export DATABASE_URL="prod:pass@tcp(prod-db:3306)/sudosecure"
./server -config /etc/sudosecure/config.yaml
```

## Configuration Options

### Server

- `addr` - Listen address (default: `:8080`)
- `read_timeout` - Request read timeout in seconds (default: 30)
- `write_timeout` - Response write timeout in seconds (default: 30)
- `idle_timeout` - Keep-alive timeout in seconds (default: 120)

### Database

- `dsn` - MySQL connection string
- `max_open_conns` - Connection pool size (default: 25)
- `max_idle_conns` - Idle connections (default: 5)
- `conn_max_lifetime` - Connection lifetime in seconds (default: 300)

### Authentication

- `jwt_secret` - JWT signing key (⚠️ **MUST CHANGE!**)
- `token_expiry_hours` - Token expiration (default: 24)
- Passwords are stored with bcrypt; legacy SHA-256 hashes are upgraded after successful login.

### Storage

- `directory` - File storage path (default: `./data/files`)
- `max_file_size_mb` - Max upload size (default: 50)
- `file_permissions` - File Unix permissions (default: 0o600)
- `dir_permissions` - Directory Unix permissions (default: 0o700)

### Audit

- `enabled` - Enable audit logging (default: true)
- `log_level` - Verbosity: DEBUG, INFO (default), WARN, ERROR

### CORS

- `allowed_origins` - Frontend domains
- `allowed_methods` - HTTP methods (GET, POST, OPTIONS)
- `allowed_headers` - Request headers
- `allow_credentials` - Enable credentials (default: true)

## Environment Variable Overrides

Supported:

| Env Var | Config Key | Purpose |
|---------|-----------|---------|
| `SERVER_ADDR` | `server.addr` | HTTP listen address |
| `DATABASE_URL` | `database.dsn` | MySQL connection |
| `JWT_SECRET` | `auth.jwt_secret` | JWT signing key |
| `STORAGE_DIR` | `storage.directory` | File storage path |
| `LOG_LEVEL` | `audit.log_level` | Logging verbosity |

## Validation

Server validates:

- ✅ JWT secret is set and changed from default
- ✅ Database DSN is configured
- ✅ Storage directory path is valid
- ✅ Max file size is positive
- ✅ Configuration syntax is valid YAML

Errors are shown immediately on startup.

## Security Checklist

- [x] Config file excluded from git (`.gitignore`)
- [x] Example template provided (`config.example.yaml`)
- [x] Supports environment variable secrets
- [x] Validates JWT secret changed
- [x] Supports restricted file permissions
- [x] CORS configurable per environment

## Development Workflow

```bash
# One-time setup
make config        # Creates config.yaml from template

# Daily workflow
make run           # Build and run with config.yaml
make docker-up     # Start Docker Compose
make docker-down   # Stop Docker Compose
make fmt           # Format code
```

## Migration from Environment Variables

Previous approach:
```bash
export DATABASE_URL="root:${MYSQL_ROOT_PASSWORD}@tcp(localhost:3306)/sudosecure"
export JWT_SECRET="key"
export SERVER_ADDR=":8080"
./server
```

New approach (both supported):
```bash
# Via config file
cp config.example.yaml config.yaml
./server -config config.yaml

# Via env vars (still works!)
export JWT_SECRET="key"
./server -config config.yaml
```

## Benefits

1. **Centralized** - All configuration in one file
2. **Documented** - Example template with comments
3. **Flexible** - YAML file + environment overrides
4. **Secure** - Config file in .gitignore, secrets in env vars
5. **Validated** - Server checks config on startup
6. **Portable** - Easy to move between environments
7. **Professional** - Industry-standard approach

## Files to Reference

- **[config.md](config.md)** - Detailed option reference
- **[configuration.md](configuration.md)** - System overview and examples
- **[config.example.yaml](../config.example.yaml)** - Template with comments
- **[config.go](../internal/config/config.go)** - Implementation

---

**Ready to use!** Start with `make config && make run` or `docker-compose up`.
