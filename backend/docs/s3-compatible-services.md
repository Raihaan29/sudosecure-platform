# S3-Compatible Services Support

The SudoSecure backend now supports any S3-compatible storage service, not just AWS S3. This allows you to use services like Cloudflare R2, MinIO, DigitalOcean Spaces, Linode Object Storage, and others.

## Supported Services

### AWS S3
- **Native support** for all AWS S3 features
- Leave `endpoint` empty in config

### Cloudflare R2
- **S3-compatible** object storage
- Cheaper than AWS S3 (~$0.015/GB vs $0.023/GB)
- Same redundancy and disaster recovery features
- Can mix AWS S3 with Cloudflare R2 for hybrid setup

### MinIO
- **Self-hosted** S3-compatible server
- Open-source, zero vendor lock-in
- Deploy on any infrastructure (on-premises, VPS, Kubernetes)
- Full control over data location and compliance

### Other Compatible Services
- **DigitalOcean Spaces**
- **Linode Object Storage**
- **Oracle Cloud Object Storage**
- **IBM Cloud Object Storage**
- **Wasabi**
- **Backblaze B2**
- **Ceph** (if S3 gateway enabled)
- Any other S3-compatible service

## Configuration

### Basic Structure

Each bucket in your config has:

```yaml
buckets:
  - name: "bucket-name"          # S3 bucket name
    region: "us-east-1"          # AWS region (or dummy for S3-compatible)
    priority: 100                # Read priority (higher = preferred)
    endpoint: ""                 # Leave empty for AWS S3, set for S3-compatible
```

### Configuration Examples

#### AWS S3 Only (Standard)

```yaml
storage:
  type: "s3"
  s3:
    enabled: true
  buckets:
    - name: "my-bucket"
      region: "us-east-1"
      priority: 100
      # endpoint: ""  # Empty = AWS S3
```

#### Cloudflare R2 Only

```yaml
storage:
  type: "s3"
  s3:
    enabled: true
  buckets:
    - name: "my-bucket"
      region: "auto"  # Region doesn't matter for R2
      priority: 100
      endpoint: "https://abc123.r2.cloudflarestorage.com"
```

#### Mixed: AWS S3 Primary + Cloudflare R2 Backup

```yaml
storage:
  type: "s3"
  s3:
    enabled: true
  buckets:
    # Primary: AWS S3
    - name: "primary-us-east-1"
      region: "us-east-1"
      priority: 100
      # endpoint: ""
    
    # Backup: Cloudflare R2 (cheaper)
    - name: "backup-r2"
      region: "auto"
      priority: 90
      endpoint: "https://abc123.r2.cloudflarestorage.com"
```

#### Self-Hosted MinIO Backup

```yaml
storage:
  type: "s3"
  s3:
    enabled: true
  buckets:
    # Primary: AWS S3
    - name: "primary-us-east-1"
      region: "us-east-1"
      priority: 100
      # endpoint: ""
    
    # Backup: Self-hosted MinIO
    - name: "backup-minio"
      region: "us-east-1"  # Dummy region
      priority: 90
      endpoint: "https://minio.internal.company.com:9000"
```

## Setup Instructions by Service

### Cloudflare R2

1. **Create R2 bucket**:
   - Log into Cloudflare dashboard
   - Navigate to R2 → Create bucket
   - Name: `sudosecure-backup` (or similar)
   - Leave default settings

2. **Get bucket endpoint**:
   - In R2, click bucket name
   - Copy "S3 API" endpoint
   - Format: `https://[account-id].r2.cloudflarestorage.com`

3. **Create API token**:
   - R2 Settings → API Tokens
   - Create token with:
     - Permissions: `Object Read, Object Write, List Buckets`
     - Bucket: Select your bucket (or all)
   - Copy **Access Key ID** and **Secret Access Key**

4. **Set credentials**:
   ```bash
   export AWS_ACCESS_KEY_ID="your-r2-access-key"
   export AWS_SECRET_ACCESS_KEY="your-r2-secret-key"
   ```

5. **Add to config**:
   ```yaml
   - name: "backup-r2"
     region: "auto"
     priority: 90
     endpoint: "https://abc123.r2.cloudflarestorage.com"
   ```

### MinIO (Self-Hosted)

1. **Install MinIO**:
   ```bash
   # Docker (recommended)
   docker run -d \
     --name minio \
     -p 9000:9000 \
     -p 9001:9001 \
     -e MINIO_ROOT_USER="${MINIO_ROOT_USER:?Set MINIO_ROOT_USER first}" \
     -e MINIO_ROOT_PASSWORD="${MINIO_ROOT_PASSWORD:?Set MINIO_ROOT_PASSWORD first}" \
     minio/minio server /mnt/data --console-address ":9001"
   ```

2. **Create bucket**:
   - Access MinIO console at `http://localhost:9001`
   - Login with credentials above
   - Create bucket: `sudosecure-backup`

3. **Set credentials**:
   ```bash
   export AWS_ACCESS_KEY_ID="${MINIO_ROOT_USER}"
   export AWS_SECRET_ACCESS_KEY="${MINIO_ROOT_PASSWORD}"
   ```

4. **Add to config**:
   ```yaml
   - name: "backup-minio"
     region: "us-east-1"  # Dummy
     priority: 90
     endpoint: "https://minio.internal.company.com:9000"
   ```

### DigitalOcean Spaces

1. **Create Space**:
   - DigitalOcean dashboard → Spaces
   - Create new Space
   - Name: `sudosecure-backup`

2. **Get endpoint**:
   - Format: `https://[space-name].[region].digitaloceanspaces.com`
   - Example: `https://sudosecure-backup.nyc3.digitaloceanspaces.com`

3. **Create API key**:
   - API → Tokens/Keys → Generate New Spaces Key
   - Copy key and secret

4. **Set credentials**:
   ```bash
   export AWS_ACCESS_KEY_ID="your-do-key"
   export AWS_SECRET_ACCESS_KEY="your-do-secret"
   ```

5. **Add to config**:
   ```yaml
   - name: "backup-do-spaces"
     region: "nyc3"
     priority: 90
     endpoint: "https://sudosecure-backup.nyc3.digitaloceanspaces.com"
   ```

### Linode Object Storage

1. **Create bucket**:
   - Linode dashboard → Object Storage
   - Create bucket
   - Name: `sudosecure-backup`
   - Cluster: Choose region

2. **Get endpoint**:
   - Format: `https://[bucket-name].[cluster].linobjets.com`
   - Example: `https://sudosecure-backup.us-east-1.linobjets.com`

3. **Create API key**:
   - API Tokens → Create new token
   - Scopes: Object Storage (Read/Write)

4. **Set credentials**:
   ```bash
   export AWS_ACCESS_KEY_ID="your-linode-key"
   export AWS_SECRET_ACCESS_KEY="your-linode-secret"
   ```

5. **Add to config**:
   ```yaml
   - name: "backup-linode"
     region: "us-east-1"
     priority: 90
     endpoint: "https://sudosecure-backup.us-east-1.linobjets.com"
   ```

## Cost Comparison

| Service | Price/GB | Notes |
|---------|----------|-------|
| AWS S3 Standard | $0.023 | Well-known, pay-per-request option |
| Cloudflare R2 | $0.015 | No egress fees (savings for downloads) |
| Linode Object Storage | $0.005-0.020 | Cost varies by region |
| DigitalOcean Spaces | $5/month | 250GB included, then $0.02/GB |
| MinIO (self-hosted) | Variable | Server cost + infrastructure |

**Example**: With 500 GB stored:
- AWS S3: $11.50/month
- Cloudflare R2: $7.50/month (**35% cheaper**)
- DigitalOcean Spaces: $5.00/month (first 250GB included)

## Hybrid Disaster Recovery Setup

Mix AWS S3 with S3-compatible for optimal cost and resilience:

```yaml
buckets:
  # Primary: AWS S3 (US region)
  - name: "primary-us"
    region: "us-east-1"
    priority: 100
    # endpoint: ""

  # Backup 1: Cloudflare R2 (global CDN)
  - name: "backup-r2"
    region: "auto"
    priority: 90
    endpoint: "https://abc123.r2.cloudflarestorage.com"

  # Backup 2: Self-hosted MinIO (on-premises compliance)
  - name: "backup-minio"
    region: "us-east-1"
    priority: 80
    endpoint: "https://minio.internal.company.com:9000"
```

**Benefits**:
- Primary: Full AWS S3 features (consistency, performance)
- Backup 1: Cost-effective global redundancy (Cloudflare R2)
- Backup 2: Compliance & data residency (on-premises MinIO)

## Automatic Failover Across Providers

The system automatically handles failures transparently:

```
Scenario: AWS S3 region outage
  10:00 - AWS us-east-1 experiences outage
  10:15 - Health checks mark AWS bucket unhealthy (3 consecutive failures)
  10:15 - ALL new uploads write to R2 + MinIO only
  10:15 - ALL downloads automatically read from R2 or MinIO
  10:30 - AWS S3 comes back online
  10:45 - Health checks mark AWS bucket as healthy again
  10:50 - Disaster recovery sync syncs lost data to AWS
  11:00 - All operations resume using AWS as primary
```

**Result**: Users experience zero downtime during AWS outage

## Performance Considerations

### Bandwidth

**Concurrent writes to multiple providers**:
- Upload speed = speed of slowest bucket
- Example: R2 at 50 MB/s + MinIO at 20 MB/s = 20 MB/s overall
- But data is safe across both!

**Reads**:
- Same speed as single bucket (reads from one bucket only)
- Automatic failover if primary unavailable (~1-2 sec delay)

### Latency by Region

Cloudflare R2:
- Global CDN: Same latency from most regions
- No region selection needed

AWS S3:
- Low latency in selected region
- Higher latency from other regions

MinIO:
- As fast as your network infrastructure
- Could be faster if on-premises

## Security & Compliance

### S3 Encryption

Each service supports encryption:

**Cloudflare R2**:
- Uses KMS by default (encrypted at rest)
- Encryption in transit (HTTPS)

**MinIO**:
- No encryption by default (configure if needed)
- Supports KMS and encryption plugins

**AWS S3**:
- Default: Server-side encryption with S3-managed keys
- Optional: KMS, client-side encryption

### Access Control

Credentials are read from environment variables (secure):

```bash
export AWS_ACCESS_KEY_ID="..."        # Never in config file!
export AWS_SECRET_ACCESS_KEY="..."    # Never in code!
```

### Data Residency

MinIO allows you to:
- Store data on-premises
- Ensure compliance with data residency laws
- Maintain 100% data sovereignty

```yaml
- name: "onprem-minio"
  endpoint: "https://internal-minio.company.com:9000"
  priority: 100  # Use as primary for compliance
```

## Troubleshooting

### Bucket Not Accessible

**Problem**: S3-compatible bucket shows as unhealthy

**Check list**:
1. Endpoint URL is correct
2. Credentials are valid
3. Bucket exists
4. Network connectivity to endpoint
5. Firewall allows access
6. TLS certificate is valid (for HTTPS endpoints)

**Test connectivity**:
```bash
# Using AWS CLI
aws s3 ls s3://bucket-name/ \
  --endpoint-url https://endpoint.com \
  --region us-east-1
```

### Wrong Endpoint URL

**MinIO example**:
- ✅ Correct: `https://minio.example.com:9000`
- ❌ Wrong: `https://minio.example.com:9001` (console port)
- ❌ Wrong: `https://minio.example.com` (missing port)

**R2 example**:
- ✅ Correct: `https://abc123.r2.cloudflarestorage.com`
- ❌ Wrong: `https://bucket-name.r2.cloudflarestorage.com`
- ❌ Wrong: `https://r2.cloudflarestorage.com`

### Credentials Not Working

**Verify credentials**:
```bash
# Export credentials and test with AWS CLI
export AWS_ACCESS_KEY_ID="your-key"
export AWS_SECRET_ACCESS_KEY="your-secret"

aws s3 ls s3://bucket-name/ \
  --endpoint-url https://endpoint.com \
  --region us-east-1
```

**Make sure**:
- Credentials haven't rotated/expired
- No typos in key/secret
- Permissions allow S3 operations (GetObject, PutObject, etc.)

## Examples

### Example 1: AWS + R2 Hybrid (Cost-Optimized)

```yaml
storage:
  type: "s3"
  buckets:
    - name: "data-us"
      region: "us-east-1"
      priority: 100
      # endpoint: ""
    
    - name: "data-r2"
      region: "auto"
      priority: 90
      endpoint: "https://abc123.r2.cloudflarestorage.com"
```

**Cost**: AWS + R2 cheaper than AWS alone
**Reliability**: 2x redundancy across providers
**Performance**: AWS performance + R2 as backup

### Example 2: On-Premises + Cloud (Compliance)

```yaml
storage:
  type: "s3"
  buckets:
    - name: "data-minio"
      region: "us-east-1"
      priority: 100
      endpoint: "https://minio.internal:9000"
    
    - name: "data-aws"
      region: "us-east-1"
      priority: 90
      # endpoint: ""
    
    - name: "data-r2"
      region: "auto"
      priority: 80
      endpoint: "https://abc123.r2.cloudflarestorage.com"
```

**Setup**: Data on-premises + 2x cloud backup
**Compliance**: Data stays on-premises by default
**Disaster Recovery**: Cloud backups available if needed

### Example 3: Global Redundancy (Multi-Region)

```yaml
storage:
  type: "s3"
  buckets:
    - name: "data-us"
      region: "us-east-1"
      priority: 100
      # endpoint: ""
    
    - name: "data-eu"
      region: "eu-west-1"
      priority: 90
      # endpoint: ""
    
    - name: "data-asia"
      region: "ap-southeast-1"
      priority: 80
      # endpoint: ""
```

**Setup**: AWS S3 across 3 regions
**Latency**: Fast access from any region
**Resilience**: Survives 2 region outages

## Best Practices

1. **Use priority correctly**: Higher = preferred for reads
2. **Monitor health**: Enable DEBUG logging to see health checks
3. **Test failover**: Verify automatic failover works
4. **Document endpoints**: Keep track of which endpoint is which
5. **Rotate credentials regularly**: Change access keys annually
6. **Use HTTPS**: Always use HTTPS endpoints (never HTTP)
7. **Limit bucket access**: Create separate API keys per service
8. **Monitor costs**: Track usage per bucket to catch issues
9. **Enable versioning**: For extra protection against accidents
10. **Test disaster recovery**: Manually verify recovery procedures

