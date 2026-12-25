# S3 Credentials Configuration - Quick Start

## Single S3 Bucket (with config credentials)

```yaml
storage:
  type: "s3"
  max_file_size_mb: 50
  s3:
    enabled: true
  buckets:
    - name: "my-bucket"
      region: "us-east-1"
      priority: 100
      access_key: "REPLACE_WITH_AWS_ACCESS_KEY"
      secret_key: "REPLACE_WITH_AWS_SECRET_ACCESS_KEY"
```

## Multiple Buckets (different accounts)

```yaml
storage:
  type: "s3"
  max_file_size_mb: 50
  s3:
    enabled: true
  buckets:
    # AWS S3 account #1
    - name: "primary-aws"
      region: "us-east-1"
      priority: 100
      access_key: "REPLACE_WITH_ACCOUNT_1_ACCESS_KEY"
      secret_key: "REPLACE_WITH_ACCOUNT_1_SECRET_KEY"
    
    # AWS S3 account #2
    - name: "backup-aws"
      region: "us-west-2"
      priority: 90
      access_key: "REPLACE_WITH_ACCOUNT_2_ACCESS_KEY"
      secret_key: "REPLACE_WITH_ACCOUNT_2_SECRET_KEY"
    
    # Cloudflare R2
    - name: "backup-r2"
      region: "auto"
      priority: 80
      endpoint: "https://abc123.r2.cloudflarestorage.com"
      access_key: "R2_KEY"
      secret_key: "R2_SECRET"
```

## Environment Variables (Simple)

```bash
export AWS_ACCESS_KEY_ID="REPLACE_WITH_AWS_ACCESS_KEY"
export AWS_SECRET_ACCESS_KEY="REPLACE_WITH_AWS_SECRET_ACCESS_KEY"
```

```yaml
storage:
  type: "s3"
  buckets:
    - name: "my-bucket"
      region: "us-east-1"
      priority: 100
      access_key: ""    # Empty = use env var
      secret_key: ""    # Empty = use env var
```

## Hybrid (Env + Config Override)

```bash
export AWS_ACCESS_KEY_ID="default-key"
export AWS_SECRET_ACCESS_KEY="default-secret"
```

```yaml
buckets:
  # Uses AWS_ACCESS_KEY_ID / AWS_SECRET_ACCESS_KEY
  - name: "primary"
    region: "us-east-1"
    priority: 100
    access_key: ""
    secret_key: ""
  
  # Overrides with config credentials
  - name: "r2-backup"
    region: "auto"
    priority: 90
    endpoint: "https://abc123.r2.cloudflarestorage.com"
    access_key: "R2_KEY"       # ← Overrides env var
    secret_key: "R2_SECRET"    # ← Overrides env var
```

## Precedence Rules

1. Config file `access_key` / `secret_key` (if non-empty)
2. Environment variables `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY`
3. Error if neither configured

## Security Checklist

```bash
# 1. Restrict config file permissions
chmod 600 config.s3.yaml

# 2. Don't commit to git
echo "config.s3.yaml" >> .gitignore

# 3. Use minimal IAM permissions
# Create IAM user with S3-only access

# 4. Rotate credentials quarterly
# 1. Create new access key in AWS
# 2. Update config
# 3. Delete old access key
# 4. Restart server

# 5. Monitor access logs
# Enable S3 access logging for each bucket
```

## Troubleshooting

**"Access Denied" on bucket read/write:**
- Verify `access_key` and `secret_key` are correct
- Check IAM permissions include S3 actions
- Verify bucket exists and region matches

**"Credentials not found":**
- If using config: Verify `access_key` and `secret_key` are not empty
- If using env: Verify `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` are set
- Check `echo $AWS_ACCESS_KEY_ID` to debug

**"Mixed credentials (one bucket works, another doesn't)":**
- Verify each bucket has non-empty `access_key` / `secret_key` in config
- OR all buckets empty to use env vars
- Don't mix empty and non-empty within same bucket config

## Links

- [Full S3 credentials guide](s3-credentials.md) - Detailed guide
- [S3-compatible services](s3-compatible-services.md) - Setup instructions for R2, MinIO, etc.
- [config.s3.example.yaml](../config.s3.example.yaml) - Full example config
