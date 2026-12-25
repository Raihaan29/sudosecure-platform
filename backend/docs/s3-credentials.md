# S3 Credentials Configuration Guide

## Overview

SudoSecure supports two methods for configuring S3 credentials:

1. **Config File** (Recommended) - Store credentials directly in `config.s3.yaml`
2. **Environment Variables** - Use `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`

You can mix both approaches - some buckets can use config file credentials while others use environment variables.

## Credentials Precedence

If both config file and environment variable credentials are provided:
- **Config file credentials take priority** over environment variables

This allows:
- Default credentials via environment variables (for backward compatibility)
- Per-bucket overrides in config file (for multi-account setups)

## Method 1: Config File Credentials (Recommended)

Store credentials directly in your S3 configuration:

```yaml
storage:
  type: "s3"
  max_file_size_mb: 50
  
  s3:
    enabled: true
  
  buckets:
    - name: "sudosecure-primary"
      region: "us-east-1"
      priority: 100
      # endpoint: ""  # Empty for AWS S3
      access_key: "REPLACE_WITH_AWS_ACCESS_KEY"
      secret_key: "REPLACE_WITH_AWS_SECRET_ACCESS_KEY"
    
    - name: "sudosecure-backup"
      region: "us-west-2"
      priority: 90
      endpoint: "https://r2.example.com"
      access_key: "r2_access_key_here"
      secret_key: "r2_secret_key_here"
```

### Advantages

✅ **Per-bucket credentials** - Different buckets can use different AWS accounts
✅ **Multi-tenancy** - Run multiple deployments with isolated credentials
✅ **Audit trail** - Credentials tracked in config (with file permissions)
✅ **No environment pollution** - Cleaner environment variable namespace

### Security Considerations

⚠️ **File Permissions** - Protect your config file:

```bash
# Restrict to owner only
chmod 600 config.s3.yaml

# Verify permissions
ls -la config.s3.yaml
# Should show: -rw------- (600)

# Check if readable by other users
stat config.s3.yaml
```

⚠️ **Git Handling** - Never commit `config.s3.yaml` with real credentials:

```bash
# Add to .gitignore
echo "config.s3.yaml" >> .gitignore

# Keep example file instead
cp config.s3.yaml config.s3.example.yaml
git add config.s3.example.yaml
```

⚠️ **Temporary Files** - Don't leave credentials in temp or logs

## Method 2: Environment Variables

Set credentials via environment variables (single account):

```bash
export AWS_ACCESS_KEY_ID="REPLACE_WITH_AWS_ACCESS_KEY"
export AWS_SECRET_ACCESS_KEY="REPLACE_WITH_AWS_SECRET_ACCESS_KEY"

# Leave config file empty
cat > config.s3.yaml << EOF
buckets:
  - name: "sudosecure-primary"
    region: "us-east-1"
    priority: 100
    # Leave access_key and secret_key empty
    access_key: ""
    secret_key: ""
EOF

./server -config config.s3.yaml
```

### Advantages

✅ **Simple** - Single credential pair for all buckets
✅ **Standard** - Follows AWS SDK conventions
✅ **Container-friendly** - Works well with Docker/Kubernetes
✅ **CI/CD integration** - Seamless with GitHub Actions, GitLab CI, etc.

### Disadvantages

❌ **Single account** - Can't use different credentials for different buckets
❌ **Global scope** - Credentials apply to all S3 operations
❌ **Less flexibility** - Can't override per-bucket

## Method 3: Hybrid (Mixed Credentials)

Use environment variables as default, override specific buckets in config:

```bash
# Set default credentials
export AWS_ACCESS_KEY_ID="default-access-key"
export AWS_SECRET_ACCESS_KEY="default-secret-key"
```

```yaml
buckets:
  # Uses environment variables (empty config)
  - name: "sudosecure-primary"
    region: "us-east-1"
    priority: 100
    access_key: ""
    secret_key: ""
  
  # Overrides with config file credentials
  - name: "sudosecure-backup-cloudflare"
    region: "auto"
    priority: 90
    endpoint: "https://abc123.r2.cloudflarestorage.com"
    access_key: "REPLACE_WITH_CLOUDFLARE_ACCESS_KEY"
    secret_key: "REPLACE_WITH_CLOUDFLARE_SECRET_KEY"
  
  # Uses environment variables again
  - name: "sudosecure-backup-s3"
    region: "us-west-2"
    priority: 80
    access_key: ""
    secret_key: ""
```

This is the **most flexible** approach for complex multi-cloud setups.

## Setup Examples by Provider

### AWS S3

```bash
# 1. Get credentials from AWS IAM
# Go to: https://console.aws.amazon.com/iam/

# 2. Create IAM user with S3 permissions
# Policy: AmazonS3FullAccess (or more restrictive)

# 3. Generate access key and secret key

# 4. Use in config:
cat > config.s3.yaml << EOF
buckets:
  - name: "sudosecure-primary"
    region: "us-east-1"
    priority: 100
    access_key: "REPLACE_WITH_AWS_ACCESS_KEY"
    secret_key: "REPLACE_WITH_AWS_SECRET_ACCESS_KEY"
EOF
```

### Cloudflare R2

```bash
# 1. Log in to Cloudflare dashboard
# 2. Go to R2 > API Tokens
# 3. Create API Token with "S3 API" permissions
# 4. Copy Access Key ID and Secret Access Key

cat > config.s3.yaml << EOF
buckets:
  - name: "sudosecure-backup-r2"
    region: "auto"
    priority: 90
    endpoint: "https://abc123.r2.cloudflarestorage.com"
    access_key: "YOUR_R2_ACCESS_KEY"
    secret_key: "YOUR_R2_SECRET_KEY"
EOF

# Verify connection:
./server -config config.s3.yaml
# Should show: ✓ Bucket health check: OK
```

### MinIO (Self-Hosted)

```bash
# 1. Start MinIO server
docker run -d \
  -p 9000:9000 \
  -p 9001:9001 \
  -e MINIO_ROOT_USER="${MINIO_ROOT_USER:?Set MINIO_ROOT_USER first}" \
  -e MINIO_ROOT_PASSWORD="${MINIO_ROOT_PASSWORD:?Set MINIO_ROOT_PASSWORD first}" \
  minio/minio server /data --console-address ":9001"

# 2. Use in config
cat > config.s3.yaml << EOF
buckets:
  - name: "sudosecure-backup-minio"
    region: "us-east-1"
    priority: 80
    endpoint: "https://minio.example.com:9000"
    access_key: "REPLACE_WITH_MINIO_ACCESS_KEY"
    secret_key: "REPLACE_WITH_MINIO_SECRET_KEY"
EOF
```

### DigitalOcean Spaces

```bash
# 1. Create Spaces in DigitalOcean console
# 2. Generate API key with "Spaces" scope
# 3. Use in config

cat > config.s3.yaml << EOF
buckets:
  - name: "sudosecure-backup-do"
    region: "nyc3"
    priority: 80
    endpoint: "https://nyc3.digitaloceanspaces.com"
    access_key: "DO_SPACES_KEY"
    secret_key: "DO_SPACES_SECRET"
EOF
```

## Credential Rotation

### Updating Credentials

1. **Generate new credentials** in provider console (AWS IAM, Cloudflare, etc.)
2. **Update config file**:
   ```yaml
   buckets:
     - name: "sudosecure-primary"
       access_key: "NEW_ACCESS_KEY"
       secret_key: "NEW_SECRET_KEY"
   ```
3. **Reload server** (no downtime if using multiple buckets):
   ```bash
   ./server -config config.s3.yaml &  # New process
   # Kill old process after health check passes
   ```

### Decommissioning Old Credentials

1. **Revoke old credentials** in provider console
2. **Verify new credentials working** for at least 1 hour
3. **Keep backups** of decommissioned access keys (for audit)

## Troubleshooting Credentials

### "Access Denied" Errors

Check credential scope:
```bash
# Verify IAM policy includes S3 permissions
# AWS: https://console.aws.amazon.com/iam/
# R2: https://dash.cloudflare.com/
```

### "Bucket not found" After Credential Update

Possible causes:
- Credentials switched to different AWS account
- Wrong endpoint URL for S3-compatible service
- Bucket doesn't exist in target region

Debug:
```bash
# Verify bucket listing with AWS CLI
export AWS_ACCESS_KEY_ID="your-key"
export AWS_SECRET_ACCESS_KEY="your-secret"
aws s3 ls --endpoint-url https://your-endpoint
```

### Mixed Credentials Issues

If some buckets work and others don't:
1. Verify each bucket's `access_key` and `secret_key` (not empty)
2. Verify environment variables as fallback (if config empty)
3. Check bucket name and endpoint are correct
4. Verify IAM permissions for the account owning that bucket

## Security Best Practices

1. **Minimal Permissions** - Create IAM users/keys with only S3 access needed
2. **Rotation Schedule** - Rotate credentials quarterly (or monthly in high-security environments)
3. **Audit Logging** - Enable S3 access logging to track who accessed what
4. **Multiple Buckets** - Use different credentials for redundancy (if primary compromised, backup unaffected)
5. **Monitoring** - Set up alerts for credential usage anomalies
6. **Encryption** - Enable bucket-level encryption (server-side encryption at rest)
7. **Versioning** - Enable S3 versioning to protect against accidental deletion
8. **Lifecycle Policies** - Configure to delete old versions after N days

## FAQ

**Q: Can I use the same credentials for all buckets?**
A: Yes, leave all `access_key` and `secret_key` empty and use environment variables.

**Q: Can I use different credentials for each bucket?**
A: Yes, that's the main advantage of config file credentials.

**Q: What if I accidentally commit credentials to git?**
A: 
```bash
# Revoke immediately
# Regenerate new credentials
# Clean git history: git filter-branch (risky, see git docs)
# Or use: https://github.com/newren/git-filter-repo
```

**Q: Should I use AWS IAM roles instead?**
A: If running on EC2, yes! IAM roles are more secure. But SudoSecure still supports config file credentials for flexibility.

**Q: Can environment variables be more secure?**
A: Yes and no:
- ✅ Safer: Environment vars don't appear in git/logs
- ❌ Riskier: Visible in `env`, `ps`, process dumps
- **Recommendation**: Use config file with 600 permissions + environment encryption

**Q: How do I audit credential usage?**
A: Enable S3 access logging for each bucket, then query logs for suspicious activity.
