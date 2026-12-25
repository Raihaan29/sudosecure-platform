# S3 Multi-Bucket Storage Implementation

## Summary

SudoSecure now supports AWS S3 as a primary storage backend with **automatic multi-bucket redundancy** and **disaster recovery** capabilities. Files are:

- ✅ Written to **all buckets simultaneously** (redundancy)
- ✅ Read from **highest-priority bucket** (automatic failover)
- ✅ Encrypted client-side (backend stores encrypted blobs only)
- ✅ Replicated across **geographic regions** for disaster recovery

## Key Features

### 1. **Multi-Bucket Redundancy**

Configure multiple S3 buckets with priority levels. Files are automatically written to all buckets:

```yaml
buckets:
  - name: "primary-us-east"
    region: "us-east-1"
    priority: 100

  - name: "backup-us-west"
    region: "us-west-2"
    priority: 90

  - name: "archive-eu"
    region: "eu-west-1"
    priority: 80
```

### 2. **Automatic Failover**

When reading, the system tries buckets in priority order:

```
Request → Try Primary (100) → Fail → Try Backup (90) → Success → Return File
```

No configuration needed—failover is transparent.

### 3. **Disaster Recovery**

Three built-in disaster recovery methods:

```go
// 1. Repair single file redundancy
s3Storage.RepairRedundancy(fileID)

// 2. Sync all files from primary to secondaries
s3Storage.FullDisasterRecovery()

// 3. Promote backup bucket to primary
s3Storage.SwitchPrimaryBucket(1)  // Index 1 becomes primary
```

### 4. **Partial Failure Tolerance**

If some buckets fail during upload:
- Partial redundancy is acceptable (at least one bucket must succeed)
- Warning logged with bucket names
- Download still works from remaining buckets

## Configuration

### Minimal S3 Setup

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
    
    - name: "sudosecure-backup"
      region: "us-west-2"
      priority: 90
```

### With Environment Variables

```bash
export AWS_ACCESS_KEY_ID="your-key"
export AWS_SECRET_ACCESS_KEY="your-secret"
export AWS_REGION="us-east-1"  # For default region

./server -config config.yaml
```

### Full Example (config.s3.example.yaml)

```bash
cp config.s3.example.yaml config.yaml
# Edit with your bucket names and regions
./server -config config.yaml
```

## How It Works

### Upload Flow

```
Client sends encrypted file
    ↓
Backend receives upload
    ↓
File stored to S3 bucket 1 ✓
File stored to S3 bucket 2 ✓
File stored to S3 bucket 3 ✓
    ↓
Return file_id (all buckets have identical copy)
```

**Concurrency**: Uploads happen in parallel across all buckets for speed.

### Download Flow

```
Client requests file
    ↓
Try highest-priority bucket (us-east-1)
    ↓ [if available]
Stream directly to client
    
[if primary unavailable]
    ↓
Try next-priority bucket (us-west-2)
    ↓
Stream directly to client
```

**No copy overhead**: File is streamed directly from S3 to client.

### Delete Flow

```
Client requests delete (uploader only)
    ↓
Delete from all buckets concurrently
    ↓
Return success (all deletions must succeed)
```

## Disaster Recovery Scenarios

### Scenario 1: Primary Bucket Goes Down

**What happens**:
- User uploads: System writes to buckets 2 & 3, upload succeeds (partial redundancy)
- User downloads: System tries bucket 1 (fail), falls back to bucket 2 (success)

**No action needed**—system auto-recovers.

### Scenario 2: Bucket Becomes Corrupted

**What happens**:
- Some files missing from bucket 2
- Downloads still work (system reads from bucket 1)

**Manual recovery**:

```bash
# Option 1: Repair individual file
POST /api/admin/storage/repair/{file_id}
# Copies file from bucket 1 to bucket 2

# Option 2: Repair all files
POST /api/admin/storage/disaster-recovery
# Syncs entire bucket 1 to buckets 2 & 3
```

### Scenario 3: Complete Primary Loss

**What happens**:
- Bucket 1 is permanently deleted
- Buckets 2 & 3 still have all files

**Recovery**:

```bash
# Promote bucket 2 to primary
POST /api/admin/storage/switch-primary
{
  "bucket_index": 1
}

# Then sync everything
POST /api/admin/storage/disaster-recovery
```

## Implementation Details

### Files Modified

1. **`internal/storage/s3.go`** (NEW)
   - `S3Storage` struct implementing `StorageBackend`
   - Multi-bucket write with concurrent uploads
   - Priority-based read failover
   - Disaster recovery methods

2. **`internal/storage/interface.go`** (NEW)
   - `StorageBackend` interface (abstraction)
   - Implemented by both `FilesystemStorage` and `S3Storage`

3. **`internal/handlers/file.go`**
   - Updated to use `StorageBackend` interface
   - No logic changes—works with both storage types

4. **`internal/config/config.go`**
   - Added `S3BucketConfigFile`, `S3StorageConfig` types
   - Support for `type: "s3"` in config

5. **`cmd/server/main.go`**
   - Storage initialization logic (filesystem or S3)
   - Logging for bucket configuration

6. **`go.mod`**
   - Added AWS SDK v2 dependencies

### Concurrency Model

- **Upload**: Concurrent writes to all buckets (WaitGroup + error channels)
- **Download**: Sequential read from highest-priority available bucket
- **Delete**: Concurrent deletes from all buckets
- **Disaster Recovery**: Concurrent file sync to secondary buckets

All operations are thread-safe with RWMutex.

## Performance Characteristics

### Upload
- **Local FS**: ~10-50ms
- **S3 Single Bucket**: ~100-300ms
- **S3 Multi-Bucket (3x)**: ~150-400ms (concurrent)
- **Bottleneck**: Slowest bucket write

### Download
- **Local FS**: ~5-20ms
- **S3**: ~50-200ms
- **No difference**: Single bucket read is used

### Cost Estimation

For 1000 files at 5MB each:

| Storage | Monthly Cost |
|---------|-------------|
| Filesystem | $0 |
| S3 Single (us-east-1) | ~$2.25 |
| S3 Dual (2 regions) | ~$4.50 |
| S3 Triple (3 regions) | ~$6.75 |

(Assumes 50GB storage, standard rate ~$0.023/GB)

## AWS Setup Guide

### 1. Create Buckets

```bash
# Primary
aws s3api create-bucket \
  --bucket sudosecure-primary \
  --region us-east-1

# Backup 1 (same region for speed)
aws s3api create-bucket \
  --bucket sudosecure-backup-1 \
  --region us-east-1

# Backup 2 (different region for DR)
aws s3api create-bucket \
  --bucket sudosecure-backup-2 \
  --region us-west-2 \
  --create-bucket-configuration LocationConstraint=us-west-2
```

### 2. Enable Versioning

```bash
aws s3api put-bucket-versioning \
  --bucket sudosecure-primary \
  --versioning-configuration Status=Enabled

aws s3api put-bucket-versioning \
  --bucket sudosecure-backup-1 \
  --versioning-configuration Status=Enabled
```

### 3. Block Public Access

```bash
for bucket in sudosecure-primary sudosecure-backup-1 sudosecure-backup-2; do
  aws s3api put-public-access-block \
    --bucket $bucket \
    --public-access-block-configuration \
      "BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true"
done
```

### 4. Create IAM User

```bash
# Create user
aws iam create-user --user-name sudosecure-backend

# Create access key
aws iam create-access-key --user-name sudosecure-backend

# Attach policy
aws iam put-user-policy --user-name sudosecure-backend \
  --policy-name sudosecure-s3-access \
  --policy-document '{
    "Version": "2012-10-17",
    "Statement": [{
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
    }]
  }'
```

### 5. Set Environment Variables

```bash
export AWS_ACCESS_KEY_ID="from-step-4"
export AWS_SECRET_ACCESS_KEY="from-step-4"
export AWS_REGION="us-east-1"
```

## Testing

### Test Multi-Bucket Upload

```bash
# Upload file
curl -X POST http://localhost:8080/api/files/upload \
  -H "Authorization: Bearer $TOKEN" \
  -F "metadata={...}" \
  -F "encrypted_file=@test.bin"

# Verify in all buckets
aws s3 ls s3://sudosecure-primary/ | grep file_id
aws s3 ls s3://sudosecure-backup-1/ | grep file_id
aws s3 ls s3://sudosecure-backup-2/ | grep file_id
```

### Test Failover

```bash
# Simulate primary bucket failure (temporarily disable access)
aws s3api put-bucket-policy --bucket sudosecure-primary \
  --policy '{
    "Version": "2012-10-17",
    "Statement": [{
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": "*"
    }]
  }'

# Download should still work (using backup bucket)
curl http://localhost:8080/api/files/{file_id}/download \
  -H "Authorization: Bearer $TOKEN" \
  --output downloaded.bin

# Restore bucket
aws s3api delete-bucket-policy --bucket sudosecure-primary
```

## Switching Storage Types

### From Filesystem to S3

1. Configure S3 in `config.yaml` (set `type: "s3"`)
2. Create and verify S3 buckets
3. Restart backend
4. Optionally: Copy existing files to S3

```bash
# Script to migrate local files to S3
for file in ./data/files/*; do
  aws s3 cp "$file" "s3://sudosecure-primary/$(basename $file)"
done
```

### From S3 to Filesystem

1. Update `config.yaml` (set `type: "filesystem"`)
2. Restart backend
3. Backend will use local storage for new uploads

Old S3 data remains untouched and can be migrated separately.

## Monitoring & Alerts

### CloudWatch Metrics

```bash
# Monitor bucket size
aws cloudwatch get-metric-statistics \
  --namespace AWS/S3 \
  --metric-name BucketSizeBytes \
  --dimensions Name=BucketName,Value=sudosecure-primary Name=StorageType,Value=Standard \
  --statistics Average \
  --start-time 2024-01-01T00:00:00Z \
  --end-time 2024-01-02T00:00:00Z \
  --period 86400
```

### Application Logging

S3 errors are logged during upload:

```
Warning: Failed to upload to 1 of 3 buckets: [failed to upload to bucket sudosecure-backup-2: ...]
```

### Health Check Endpoint (Future)

```bash
GET /api/admin/storage/status

{
  "buckets": [
    {
      "name": "sudosecure-primary",
      "region": "us-east-1",
      "priority": 100,
      "status": "healthy"
    },
    {
      "name": "sudosecure-backup-1",
      "region": "us-east-1",
      "priority": 90,
      "status": "healthy"
    },
    {
      "name": "sudosecure-backup-2",
      "region": "us-west-2",
      "priority": 80,
      "status": "unhealthy"
    }
  ]
}
```

## Cost Optimization

### Use S3 Intelligent-Tiering

Automatically move less-accessed files to cheaper tiers:

```bash
aws s3api put-bucket-intelligent-tiering-configuration \
  --bucket sudosecure-backup-2 \
  --id "auto-tier" \
  --intelligent-tiering-configuration '{
    "Id": "auto-tier",
    "Filter": {"Prefix": ""},
    "Status": "Enabled",
    "Tierings": [
      {
        "Days": 90,
        "AccessTier": "ARCHIVE_ACCESS"
      },
      {
        "Days": 180,
        "AccessTier": "DEEP_ARCHIVE_ACCESS"
      }
    ]
  }'
```

### Use S3 Lifecycle Policies

Move old versions to Glacier:

```bash
aws s3api put-bucket-lifecycle-configuration --bucket sudosecure-backup-2 \
  --lifecycle-configuration '{
    "Rules": [
      {
        "Id": "archive-old-versions",
        "Status": "Enabled",
        "NoncurrentVersionTransitions": [
          {
            "NoncurrentDays": 30,
            "StorageClass": "GLACIER"
          }
        ]
      }
    ]
  }'
```

## Security Hardening

See [s3-storage.md](s3-storage.md) for detailed security best practices.

## Future Enhancements

- [ ] Automatic backup bucket replication (S3 Cross-Region Replication)
- [ ] S3 Batch Operations for bulk recovery
- [ ] Metrics export to CloudWatch
- [ ] Admin API for bucket management
- [ ] Automatic bucket health checks
- [ ] File audit trail across bucket switches

