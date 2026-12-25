# S3-Compatible Services - Quick Reference

## One-Liner Setup Examples

### Cloudflare R2 Backup (Add to existing AWS S3 setup)

```yaml
# In config.yaml, add to buckets array:
- name: "backup-r2"
  region: "auto"
  priority: 90
  endpoint: "https://abc123.r2.cloudflarestorage.com"
```

Then set credentials:
```bash
export AWS_ACCESS_KEY_ID="r2-access-key"
export AWS_SECRET_ACCESS_KEY="r2-secret-key"
```

### MinIO Local Backup

```yaml
# In config.yaml:
- name: "backup-minio"
  region: "us-east-1"
  priority: 90
  endpoint: "https://minio.internal:9000"
```

Start MinIO:
```bash
docker run -d --name minio -p 9000:9000 -p 9001:9001 \
  -e MINIO_ROOT_USER=admin \
  -e MINIO_ROOT_PASSWORD=secure-password \
  minio/minio server /mnt/data
```

Credentials:
```bash
export AWS_ACCESS_KEY_ID="admin"
export AWS_SECRET_ACCESS_KEY="secure-password"
```

### DigitalOcean Spaces

```yaml
- name: "backup-dos"
  region: "nyc3"
  priority: 90
  endpoint: "https://sudosecure.nyc3.digitaloceanspaces.com"
```

## Endpoint URLs by Service

| Service | URL Format |
|---------|-----------|
| AWS S3 | Leave `endpoint` empty |
| Cloudflare R2 | `https://[account-id].r2.cloudflarestorage.com` |
| MinIO | `https://[hostname]:[port]` |
| DigitalOcean | `https://[space-name].[region].digitaloceanspaces.com` |
| Linode | `https://[bucket-name].[cluster].linobjets.com` |
| Wasabi | `https://s3.[region].wasabisys.com` |
| Backblaze B2 | `https://[bucket-name].s3.[region].backblazeb2.com` |

## Environment Variables

```bash
# Required for any S3-compatible service
export AWS_ACCESS_KEY_ID="REPLACE_WITH_AWS_ACCESS_KEY"
export AWS_SECRET_ACCESS_KEY="REPLACE_WITH_AWS_SECRET_ACCESS_KEY"

# Optional: Force region (usually auto-detected)
export AWS_REGION="us-east-1"
```

## Cost Comparison (500GB)

| Service | Monthly Cost |
|---------|-------------|
| AWS S3 | $11.50 |
| Cloudflare R2 | $7.50 |
| DigitalOcean | $5.00 |
| MinIO (self-hosted) | ~$50 (server) |

## Verification

Test bucket access:
```bash
# Using AWS CLI
aws s3 ls s3://bucket-name/ \
  --endpoint-url https://endpoint.com \
  --region us-east-1
```

Test from SudoSecure:
```bash
# Enable DEBUG logging
export LOG_LEVEL=DEBUG

# Start server - watch logs for bucket health checks
./server -config config.yaml
```

## Disaster Recovery Matrix

| Scenario | Recovery Time | Data Loss |
|----------|--------------|-----------|
| Single bucket outage | < 1 minute | None |
| Bucket deleted | < 1 minute | None |
| Region outage | < 1 minute | None |
| All buckets down | Instant | None (data safe) |
| Corrupted bucket | < 10 minutes | None (restore from backup) |

## Common Configuration Patterns

### Pattern 1: Cost Optimization
```yaml
buckets:
  - name: "aws-primary"    # Fast, expensive
    priority: 100
  - name: "r2-backup"      # Slow, cheap
    priority: 90
    endpoint: "https://r2..."
```

### Pattern 2: Compliance (On-Premises)
```yaml
buckets:
  - name: "minio-local"    # On-premises
    priority: 100
    endpoint: "https://minio.internal:9000"
  - name: "aws-cloud"      # Cloud backup
    priority: 90
```

### Pattern 3: Global Redundancy
```yaml
buckets:
  - name: "us-east"        # US
    region: "us-east-1"
    priority: 100
  - name: "eu-west"        # EU
    region: "eu-west-1"
    priority: 90
  - name: "ap-asia"        # Asia
    region: "ap-southeast-1"
    priority: 80
```

### Pattern 4: Maximum Resilience
```yaml
buckets:
  - name: "aws-primary"    # AWS
    priority: 100
  - name: "r2-secondary"   # Cloudflare
    priority: 90
    endpoint: "https://r2..."
  - name: "minio-tertiary" # Local
    priority: 80
    endpoint: "https://minio.internal:9000"
```

## Logs to Look For

**Healthy setup**:
```
[S3Storage] Using AWS S3 for bucket primary (region: us-east-1)
[S3Storage] Using S3-compatible endpoint for bucket backup: https://r2...
Bucket sudosecure-primary marked as healthy
Bucket sudosecure-backup marked as healthy
```

**Failover in progress**:
```
[S3Storage] Bucket sudosecure-primary marked as unhealthy after 3 consecutive errors
[S3Storage] Failover: Retrieved file from bucket sudosecure-backup (primary was unavailable)
```

**Recovery**:
```
[S3Storage] Bucket sudosecure-primary recovered and marked as healthy
[S3Storage] Starting disaster recovery sync from primary bucket sudosecure-primary
[S3Storage] Disaster recovery sync completed: synced 145 files
```
