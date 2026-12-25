# S3 Storage with Automatic Disaster Recovery

The SudoSecure backend supports AWS S3 storage with built-in multi-bucket redundancy and automatic disaster recovery failover. This ensures your encrypted files are resilient to bucket failures, region outages, and other infrastructure problems.

## Architecture Overview

### Multi-Bucket Design

The system can manage multiple S3 buckets across different AWS regions:

- **Primary Bucket**: Highest priority bucket (usually in your main region)
- **Secondary Buckets**: Backup buckets in different regions for disaster recovery
- **Priority-based Selection**: Buckets are ranked by priority; reads use the highest priority available bucket

### Key Features

1. **Redundant Writes**: Every file is written to ALL configured buckets simultaneously
2. **Automatic Failover**: If the primary bucket is down, reads automatically fall back to secondary buckets
3. **Health Checks**: Background monitoring every 15 seconds detects unhealthy buckets
4. **Automatic Disaster Recovery Sync**: Every 10 minutes, the primary bucket is synced to all backups
5. **Zero API Changes**: All failover is transparent to the application; no special endpoints needed

## Configuration

### Basic Setup

Edit `config.yaml` (or `config.s3.example.yaml`):

```yaml
storage:
  type: "s3"
  max_file_size_mb: 50
  
  s3:
    enabled: true
  
  buckets:
    # Primary bucket (reads prefer this if healthy)
    - name: "company-files-us-east-1"
      region: "us-east-1"
      priority: 100
    
    # Secondary backup (used if primary fails)
    - name: "company-files-us-west-2"
      region: "us-west-2"
      priority: 90
    
    # Tertiary backup (additional redundancy)
    - name: "company-files-eu-west-1"
      region: "eu-west-1"
      priority: 80
```

### AWS Credentials

The application uses AWS SDK's default credential chain:

1. **Environment Variables** (recommended for Docker):
   ```bash
   export AWS_ACCESS_KEY_ID="REPLACE_WITH_AWS_ACCESS_KEY"
   export AWS_SECRET_ACCESS_KEY="REPLACE_WITH_AWS_SECRET_ACCESS_KEY"
   export AWS_REGION="us-east-1"
   ```

2. **AWS Credentials File** (~/.aws/credentials):
   ```
   [default]
   aws_access_key_id = REPLACE_WITH_AWS_ACCESS_KEY
   aws_secret_access_key = REPLACE_WITH_AWS_SECRET_ACCESS_KEY
   ```

3. **IAM Role** (recommended for EC2/ECS):
   - Create an IAM role with S3 permissions
   - Attach to your EC2 instance or ECS task

### S3 Bucket Permissions

Create an IAM policy for S3 access:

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
        "s3:HeadBucket",
        "s3:HeadObject"
      ],
      "Resource": [
        "arn:aws:s3:::company-files-us-east-1",
        "arn:aws:s3:::company-files-us-east-1/*",
        "arn:aws:s3:::company-files-us-west-2",
        "arn:aws:s3:::company-files-us-west-2/*",
        "arn:aws:s3:::company-files-eu-west-1",
        "arn:aws:s3:::company-files-eu-west-1/*"
      ]
    }
  ]
}
```

## How It Works

### File Upload Flow

1. Client uploads encrypted file to `/api/files/upload`
2. Backend receives file and metadata (including blockchain info)
3. File is written to **ALL** configured S3 buckets **concurrently**
4. If at least ONE bucket succeeds, upload is considered successful
5. If some buckets fail, errors are logged but upload doesn't fail
6. Client receives file ID and can proceed

```
Upload Request
    ↓
    ├─→ Write to Primary (us-east-1) → Success ✓
    ├─→ Write to Secondary (us-west-2) → Success ✓
    └─→ Write to Tertiary (eu-west-1) → Success ✓
    ↓
    Return file_id (all 3 backups have the file)
```

### File Download Flow

1. Client requests file via `/api/files/{file_id}/download`
2. System checks if primary bucket is healthy
3. If primary is healthy, read from primary
4. If primary is unhealthy or unavailable:
   - Automatically try secondary bucket
   - Then tertiary, etc.
5. Return file to client

```
Download Request
    ↓
    Try Primary (us-east-1)
    ├─ If accessible → Return file ✓
    ├─ If not accessible ↓
    Try Secondary (us-west-2)
    ├─ If accessible → Return file ✓
    ├─ If not accessible ↓
    Try Tertiary (eu-west-1)
    ├─ If accessible → Return file ✓
    └─ If not accessible → Return 404
```

### Health Checking

Every 15 seconds, background process checks all buckets:

```
Health Check Loop (15-second interval)
    ↓
    Check Primary bucket health (HeadBucket)
    Check Secondary bucket health (HeadBucket)
    Check Tertiary bucket health (HeadBucket)
    ↓
    Track consecutive errors per bucket
    ↓
    If 3+ consecutive failures → Mark as unhealthy
    If succeeds after failures → Mark as recovered
```

### Disaster Recovery Sync

Every 10 minutes, if the primary bucket is healthy:

1. List all files in primary bucket
2. For each file, sync to all secondary buckets
3. This ensures backups stay up-to-date

```
Disaster Recovery Sync (10-minute interval)
    ↓
    Primary bucket healthy? → Yes, proceed
    ↓
    List all files in primary
    ├─ File A → Sync to backup2, backup3
    ├─ File B → Sync to backup2, backup3
    ├─ File C → Sync to backup2, backup3
    ...
    ↓
    Done (backups are now in sync)
```

## Monitoring

### Checking Bucket Status

The system automatically logs bucket status. Enable debug logging:

```yaml
audit:
  log_level: "DEBUG"
```

This will log:
- Bucket health checks
- Failover events
- Disaster recovery progress

### Log Examples

```
[S3Storage] Bucket sudosecure-backup-us-west-2 marked as unhealthy after 3 consecutive errors
[S3Storage] Bucket sudosecure-backup-us-west-2 recovered and marked as healthy
[S3Storage] Warning: Failed to upload to 1 of 3 buckets during save: [failed to upload to bucket sudosecure-backup-eu-west-1: AccessDenied]
[S3Storage] Failover: Retrieved file from bucket sudosecure-backup-us-west-2 (primary sudosecure-primary-us-east-1 was unavailable)
[S3Storage] Starting disaster recovery sync from primary bucket sudosecure-primary-us-east-1
[S3Storage] Disaster recovery sync completed: synced 145 files
```

## Disaster Recovery Scenarios

### Scenario 1: Primary Bucket Temporary Outage

```
Timeline:
  10:00 - Primary bucket experiences network issues
  10:15 - Health check marks primary as unhealthy (3 failed checks)
  10:15 - All new uploads write to secondary/tertiary only
  10:15 - All downloads automatically use secondary bucket
  10:30 - Primary bucket comes back online
  10:45 - Health check marks primary as healthy
  10:45 - Disaster recovery sync syncs lost writes from primary recovery
  11:00 - All operations resume using primary bucket
```

**Impact**: Zero data loss, zero downtime for users

### Scenario 2: Primary Bucket Permanent Loss

```
Timeline:
  Day 1 - Primary bucket is permanently deleted (e.g., malicious action)
  Immediately - Health check marks primary as unhealthy
  Immediately - All operations fail over to secondary bucket
  Day 1 - Team creates new primary bucket in new region
  Day 1 - Update config with new bucket and restart server
  Day 1 - Disaster recovery sync runs and populates new primary
  Day 1 - All operations use new primary bucket
```

**Impact**: Brief (< 1 minute) failover period, then full recovery

### Scenario 3: Write Failure to Single Backup

```
Timeline:
  10:00 - User uploads file
  10:00 - Write succeeds to primary and secondary
  10:00 - Write fails to tertiary (e.g., quota exceeded)
  10:00 - Upload returns success (primary+secondary succeeded)
  10:10 - Disaster recovery sync syncs file to tertiary
  10:10 - All 3 backups have the file
```

**Impact**: Temporary loss of one redundant copy, automatically recovered

### Scenario 4: Network Partition (Some Buckets Unreachable)

```
Timeline:
  10:00 - Network partition: primary is reachable, secondary/tertiary unreachable
  10:00 - User uploads file (succeeds on primary only)
  10:15 - Health check marks secondary/tertiary as unhealthy
  10:30 - Network partition heals
  10:45 - Health check marks secondary/tertiary as recovered
  10:50 - Disaster recovery sync syncs the uploaded file to secondary/tertiary
```

**Impact**: Temporary reduced redundancy during partition, fully recovered after

## Priority Values Explained

Priority determines the preference order for reads:

- **100+**: Primary buckets (prefer these for reads)
- **50-99**: Secondary backups (use if primary unavailable)
- **1-49**: Tertiary backups (use as last resort)

Example configuration:

```yaml
buckets:
  - name: "primary-us-east-1"      # Priority 100 = Try this first
    priority: 100
  
  - name: "secondary-us-west-2"    # Priority 90 = Try this second
    priority: 90
  
  - name: "tertiary-eu-west-1"     # Priority 80 = Try this third
    priority: 80
  
  - name: "archive-ap-south-1"     # Priority 10 = Last resort
    priority: 10
```

**For reads**: Buckets are tried in priority order (100 → 90 → 80 → 10)

**For writes**: All buckets are written to regardless of priority

## Best Practices

1. **Geographic Distribution**: Place buckets in different AWS regions for regional failure resilience
2. **At Least 2 Buckets**: Use minimum 2 buckets (primary + 1 backup) for protection against bucket loss
3. **3+ Buckets for Mission-Critical**: For critical systems, use 3+ buckets for multi-region redundancy
4. **Monitor Health Checks**: Regularly review logs for health check failures
5. **Bucket Versioning**: Enable S3 bucket versioning for additional protection against accidental overwrites
6. **Encryption**: Use S3-side encryption (SSE-S3 or SSE-KMS) in addition to client-side encryption
7. **Logging**: Enable S3 access logging to audit all file operations
8. **Lifecycle Policies**: Set up lifecycle policies to archive or delete old files automatically

## Performance Considerations

### Upload Performance

- **Sequential**: Writes to buckets happen **concurrently** (in parallel)
- **Network**: Upload speed is limited by the slowest available bucket
- **Cost**: Each file is written to ALL buckets (increases storage costs proportionally)

### Download Performance

- **Speed**: Same as single bucket (reads from one bucket)
- **Latency**: May vary based on bucket region and network conditions
- **Failover**: Automatic, transparent failover adds ~1 second if bucket is truly unavailable

### Storage Costs

With 3 buckets:
- **Cost Multiplier**: 3x (file stored in 3 places)
- **Estimate**: 100 GB stored = 300 GB of S3 costs
- **Worth it**: For critical data, redundancy cost is worth the disaster recovery protection

## Troubleshooting

### All Buckets Unhealthy

**Symptoms**: Uploads fail, downloads fail with "no buckets available"

**Causes**:
- AWS credentials invalid
- Network connectivity issue
- All bucket policies changed/removed
- AWS service outage

**Solutions**:
1. Check AWS credentials are correct
2. Verify network connectivity to AWS
3. Check S3 bucket permissions
4. Verify buckets exist and are accessible
5. Check AWS service status

### Some Buckets Show as Unhealthy in Logs

**Symptoms**: Logs show "marked as unhealthy" for a bucket

**Causes**:
- Temporary network blip
- Bucket quota exceeded
- IAM permissions issue
- Bucket deleted
- Bucket in wrong region

**Solutions**:
1. Check S3 bucket exists
2. Verify IAM permissions
3. Check bucket quota/limits
4. Wait 15 seconds for health check to retry
5. If persistent, update config and remove unhealthy bucket

### Disaster Recovery Sync Not Running

**Symptoms**: Files uploaded to secondary bucket appear in primary only after manual intervention

**Causes**:
- Primary bucket is unhealthy (sync only runs if primary is healthy)
- Server restarted during sync window

**Solutions**:
1. Ensure primary bucket is healthy
2. Wait for next 10-minute sync window
3. Or manually restart server to trigger sync

## Configuration Examples

### High Availability (Same Region, Different AZs)

```yaml
buckets:
  - name: "primary-us-east-1a"
    region: "us-east-1"
    priority: 100
  
  - name: "backup-us-east-1b"
    region: "us-east-1"
    priority: 90
```

### Regional Disaster Recovery

```yaml
buckets:
  - name: "primary-us-east-1"
    region: "us-east-1"
    priority: 100
  
  - name: "backup-us-west-2"
    region: "us-west-2"
    priority: 90
```

### Global Redundancy

```yaml
buckets:
  - name: "primary-us-east-1"
    region: "us-east-1"
    priority: 100
  
  - name: "backup-eu-west-1"
    region: "eu-west-1"
    priority: 90
  
  - name: "backup-ap-southeast-1"
    region: "ap-southeast-1"
    priority: 80
```

## Migration from Filesystem to S3

1. Keep filesystem storage active while setting up S3
2. Stop the server
3. Copy files from filesystem to primary S3 bucket:
   ```bash
   aws s3 cp ./data/files/ s3://company-files-us-east-1/ --recursive
   ```
4. Update `config.yaml` to use S3
5. Start the server (disaster recovery sync will copy files to backup buckets)
6. After confirming S3 is working, delete local files

## Testing Disaster Recovery

### Test 1: Verify Failover

1. Upload a file (write succeeds to all buckets)
2. Delete the file from primary bucket manually
3. Download the file (should succeed from backup)

### Test 2: Verify Health Checks

1. Make primary bucket inaccessible (change policy to deny)
2. Wait 45 seconds (3 health checks × 15 seconds)
3. Verify logs show "marked as unhealthy"
4. Restore primary bucket access
5. Verify logs show "recovered and marked as healthy"

### Test 3: Verify Disaster Recovery Sync

1. Upload files to primary bucket
2. Delete them from backup buckets
3. Wait for next 10-minute sync window
4. Verify files appear in backup buckets

