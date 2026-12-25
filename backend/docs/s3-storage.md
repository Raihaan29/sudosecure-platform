# S3 Storage with Multi-Bucket Redundancy & Disaster Recovery

SudoSecure now supports AWS S3 storage with automatic redundancy across multiple buckets and disaster recovery capabilities.

## Overview

- **Multi-Bucket Redundancy**: Files are automatically replicated to all configured S3 buckets
- **Priority-Based Read**: Reads prefer the highest-priority bucket
- **Disaster Recovery**: Automatic failover and recovery mechanisms
- **Zero-Knowledge**: Files remain encrypted; S3 is storage-only (no encryption/decryption on backend)

## Setup

### 1. Create AWS S3 Buckets

```bash
# Create primary bucket
aws s3api create-bucket \
  --bucket sudosecure-primary \
  --region us-east-1

# Create backup buckets in different regions
aws s3api create-bucket \
  --bucket sudosecure-backup-us-west \
  --region us-west-2 \
  --create-bucket-configuration LocationConstraint=us-west-2

aws s3api create-bucket \
  --bucket sudosecure-backup-eu \
  --region eu-west-1 \
  --create-bucket-configuration LocationConstraint=eu-west-1
```

### 2. Configure AWS Credentials

Set environment variables (recommended for production):

```bash
export AWS_ACCESS_KEY_ID="REPLACE_WITH_AWS_ACCESS_KEY"
export AWS_SECRET_ACCESS_KEY="REPLACE_WITH_AWS_SECRET_ACCESS_KEY"
```

Or configure via `~/.aws/credentials`:

```ini
[default]
aws_access_key_id = REPLACE_WITH_AWS_ACCESS_KEY
aws_secret_access_key = REPLACE_WITH_AWS_SECRET_ACCESS_KEY
```

### 3. Configure SudoSecure

Copy the S3 example config and customize:

```bash
cp config.s3.example.yaml config.yaml
```

Edit `config.yaml`:

```yaml
storage:
  type: "s3"  # Enable S3 mode
  max_file_size_mb: 50
  
  s3:
    enabled: true
  
  buckets:
    - name: "sudosecure-primary"
      region: "us-east-1"
      priority: 100      # Highest priority - preferred for reads
    
    - name: "sudosecure-backup-us-west"
      region: "us-west-2"
      priority: 90       # Second choice
    
    - name: "sudosecure-backup-eu"
      region: "eu-west-1"
      priority: 80       # Third choice (disaster recovery)
```

### 4. Start the Backend

```bash
./server -config config.yaml
```

You should see:

```
✓ Configuration loaded from config.yaml
✓ Connected to database
✓ S3 storage initialized with 3 bucket(s)
  [1] sudosecure-primary (region: us-east-1, priority: 100)
  [2] sudosecure-backup-us-west (region: us-west-2, priority: 90)
  [3] sudosecure-backup-eu (region: eu-west-1, priority: 80)
```

## How It Works

### File Upload (Write Path)

1. Client uploads encrypted file
2. Backend writes to **all configured buckets** simultaneously
3. If any bucket fails, warning is logged (partial redundancy is acceptable)
4. File is stored with same encrypted content in all buckets

```
Upload Request
    ↓
┌─ Bucket 1 (Primary)
├─ Bucket 2 (Backup 1)
└─ Bucket 3 (Backup 2)
    ↓
All buckets contain identical encrypted file
```

### File Download (Read Path)

1. Backend attempts to read from **highest-priority bucket** first
2. If unavailable, automatically falls back to next-priority bucket
3. File is streamed to client

```
Download Request
    ↓
Try Bucket 1 (Priority 100)
    ↓ (if fails)
Try Bucket 2 (Priority 90)
    ↓ (if fails)
Try Bucket 3 (Priority 80)
    ↓
Return file to client
```

### File Deletion (Delete Path)

Deleted from all buckets simultaneously

## Disaster Recovery

### Scenario 1: Primary Bucket Unavailable

**Automatic**: The system automatically reads from the next-priority bucket.

No action needed—clients can continue to download files.

### Scenario 2: Restore Single File

If a file is missing from a bucket, restore it from primary:

```go
// API endpoint to repair redundancy for a single file
POST /api/admin/files/{file_id}/repair

// This will:
// 1. Read file from primary bucket
// 2. Write to all secondary buckets
```

(Note: Implement this endpoint if needed for manual recovery)

### Scenario 3: Full Disaster Recovery

If the primary bucket is permanently lost, promote a backup bucket:

```go
// In code or via admin API
s3Store.SwitchPrimaryBucket(1)  // Use bucket index 1 as primary

// Then sync all files to restored primary:
s3Store.FullDisasterRecovery()  // Syncs all files to secondary buckets
```

## Configuration Examples

### High-Availability Setup (3 Regions)

```yaml
buckets:
  - name: "sudosecure-primary-us-east"
    region: "us-east-1"
    priority: 100
  
  - name: "sudosecure-backup-us-west"
    region: "us-west-2"
    priority: 90
  
  - name: "sudosecure-backup-eu"
    region: "eu-west-1"
    priority: 80
```

**Use case**: Global redundancy, automatic failover across regions

### Backup-Only Setup (Local + Backup)

```yaml
buckets:
  - name: "sudosecure-production"
    region: "us-east-1"
    priority: 100
  
  - name: "sudosecure-backup"
    region: "us-east-1"  # Same region
    priority: 50
```

**Use case**: Local redundancy within same region (protects against bucket deletion)

### Geo-Redundant Setup (Near + Far)

```yaml
buckets:
  - name: "sudosecure-primary"
    region: "us-east-1"
    priority: 100
  
  - name: "sudosecure-geo-backup"
    region: "ap-southeast-1"  # Far region
    priority: 90
```

**Use case**: Protect against regional outages

## Storage Class Optimization

For cost-effective disaster recovery, use different S3 storage classes:

```bash
# Primary bucket: Standard (frequent access)
aws s3api put-bucket-lifecycle-configuration \
  --bucket sudosecure-primary \
  --lifecycle-configuration Rules=[]

# Backup buckets: Intelligent-Tiering (auto cost optimization)
aws s3api put-bucket-intelligent-tiering-configuration \
  --bucket sudosecure-backup-us-west \
  --id "auto-tier" \
  --intelligent-tiering-configuration ...

# Archive bucket: Glacier (long-term retention)
# (Set up lifecycle policies to move old objects to Glacier)
```

## Monitoring & Maintenance

### Check Bucket Health

```bash
# List all buckets and their regions
aws s3api list-buckets --query 'Buckets[].Name'

# Check bucket accessibility
aws s3 ls s3://sudosecure-primary

# Monitor bucket size
aws s3 ls s3://sudosecure-primary --summarize --recursive
```

### Verify Redundancy

```bash
# Check file exists in all buckets
aws s3api head-object --bucket sudosecure-primary --key {file_id}
aws s3api head-object --bucket sudosecure-backup-us-west --key {file_id}
aws s3api head-object --bucket sudosecure-backup-eu --key {file_id}
```

## Performance Considerations

- **Upload latency**: Writing to multiple buckets adds latency (~50-200ms more)
  - Use concurrent writes (system does this automatically)
  - Multi-region writes may add 100-300ms depending on geography

- **Download speed**: Always reads from one bucket (no latency impact)

- **Cost**: You pay for storage in all buckets
  - Estimate: 3x storage cost for 3 buckets
  - Consider S3 Intelligent-Tiering to reduce backup bucket costs

## Switching Back to Filesystem

If you need to revert to local filesystem storage:

```yaml
storage:
  type: "filesystem"
  directory: "./data/files"
  max_file_size_mb: 50
```

Restart the backend—no data migration needed (both systems can coexist).

## Security Best Practices

1. **Use IAM Policies**: Restrict S3 access to your SudoSecure backend only

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "s3:GetObject",
        "s3:PutObject",
        "s3:DeleteObject",
        "s3:ListBucket",
        "s3:HeadObject"
      ],
      "Resource": [
        "arn:aws:s3:::sudosecure-*",
        "arn:aws:s3:::sudosecure-*/*"
      ]
    }
  ]
}
```

2. **Enable Bucket Versioning**: Protect against accidental deletion

```bash
aws s3api put-bucket-versioning \
  --bucket sudosecure-primary \
  --versioning-configuration Status=Enabled
```

3. **Enable MFA Delete**: Require MFA for deletion (optional but recommended)

4. **Server-Side Encryption**: Enable default encryption (files are already client-encrypted)

```bash
aws s3api put-bucket-encryption \
  --bucket sudosecure-primary \
  --server-side-encryption-configuration '{...}'
```

5. **Block Public Access**: Ensure buckets are private

```bash
aws s3api put-public-access-block \
  --bucket sudosecure-primary \
  --public-access-block-configuration \
    "BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true"
```

## Troubleshooting

### "Failed to access S3 bucket"

- Check AWS credentials are set correctly
- Verify bucket exists and region is correct
- Check IAM permissions

### "Failed to upload to bucket X"

- Partial failure is logged as warning (other buckets may succeed)
- Check CloudWatch logs for bucket-specific errors
- Verify bucket is not full

### "File not found in any bucket"

- File may not have been uploaded successfully
- Check audit logs for UPLOAD events
- Verify all buckets are accessible

## API Endpoints (Admin)

Future enhancement endpoints for S3 management:

```
GET  /api/admin/storage/status          # Check bucket health
POST /api/admin/storage/repair/{file_id} # Repair single file redundancy
POST /api/admin/storage/disaster-recovery # Full sync from primary
POST /api/admin/storage/switch-primary   # Switch primary bucket
```

(Implement these if needed for production monitoring)

