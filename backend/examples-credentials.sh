#!/bin/bash
# S3 Credentials Configuration Examples
# This script shows how to configure SudoSecure with different credential approaches

set -e

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "SudoSecure S3 Credentials Configuration Examples"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Example 1: AWS credentials from environment variables
echo ""
echo "Example 1: AWS S3 with environment credentials"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
cat > /tmp/example1-config.yaml << 'EOF'
server:
  addr: ":8080"

database:
  dsn: ""

auth:
  jwt_secret: ""
  token_expiry_hours: 24

storage:
  type: "s3"
  max_file_size_mb: 50
  
  s3:
    enabled: true
  
  buckets:
    # Empty values use AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY.
    - name: "sudosecure-primary"
      region: "us-east-1"
      priority: 100
      # Leave endpoint empty for AWS S3
      access_key: ""
      secret_key: ""
EOF

echo "Created: /tmp/example1-config.yaml"
echo ""
echo "To use:"
echo "  chmod 600 /tmp/example1-config.yaml  # Protect credentials"
echo "  export AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY before starting"
echo "  ./server -config /tmp/example1-config.yaml"
echo ""

# Example 2: Environment variables
echo ""
echo "Example 2: AWS S3 with environment variables"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
cat > /tmp/example2-config.yaml << 'EOF'
storage:
  type: "s3"
  max_file_size_mb: 50
  
  s3:
    enabled: true
  
  buckets:
    # Empty credentials = use AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY env vars
    - name: "sudosecure-primary"
      region: "us-east-1"
      priority: 100
      access_key: ""
      secret_key: ""
EOF

echo "Created: /tmp/example2-config.yaml"
echo ""
echo "To use:"
echo "  export AWS_ACCESS_KEY_ID='REPLACE_WITH_AWS_ACCESS_KEY'"
echo "  export AWS_SECRET_ACCESS_KEY='REPLACE_WITH_AWS_SECRET_ACCESS_KEY'"
echo "  ./server -config /tmp/example2-config.yaml"
echo ""

# Example 3: Multi-bucket with different credentials
echo ""
echo "Example 3: Multi-bucket disaster recovery (different accounts)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
cat > /tmp/example3-config.yaml << 'EOF'
storage:
  type: "s3"
  max_file_size_mb: 50
  
  s3:
    enabled: true
  
  buckets:
    # Primary: AWS S3 Account #1
    - name: "sudosecure-primary"
      region: "us-east-1"
      priority: 100
      access_key: "REPLACE_WITH_ACCOUNT_1_ACCESS_KEY"
      secret_key: "REPLACE_WITH_ACCOUNT_1_SECRET_KEY"
    
    # Backup: AWS S3 Account #2
    - name: "sudosecure-backup-aws"
      region: "us-west-2"
      priority: 90
      access_key: "REPLACE_WITH_ACCOUNT_2_ACCESS_KEY"
      secret_key: "REPLACE_WITH_ACCOUNT_2_SECRET_KEY"
    
    # Backup: Cloudflare R2
    - name: "sudosecure-backup-r2"
      region: "auto"
      priority: 80
      endpoint: "https://abc123.r2.cloudflarestorage.com"
      access_key: "R2_ACCESS_KEY"
      secret_key: "R2_SECRET_KEY"
    
    # Backup: MinIO (self-hosted)
    - name: "sudosecure-backup-minio"
      region: "us-east-1"
      priority: 70
      endpoint: "https://minio.example.com:9000"
      access_key: "REPLACE_WITH_MINIO_ACCESS_KEY"
      secret_key: "REPLACE_WITH_MINIO_SECRET_KEY"
EOF

echo "Created: /tmp/example3-config.yaml"
echo ""
echo "To use:"
echo "  chmod 600 /tmp/example3-config.yaml  # Protect credentials!"
echo "  ./server -config /tmp/example3-config.yaml"
echo ""
echo "Benefits:"
echo "  ✓ Files written to ALL buckets (redundancy)"
echo "  ✓ Files read from highest-priority healthy bucket"
echo "  ✓ Automatic failover if primary bucket fails"
echo "  ✓ Different AWS accounts = improved security"
echo ""

# Example 4: Hybrid (env vars + config override)
echo ""
echo "Example 4: Hybrid (environment variables + config override)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
cat > /tmp/example4-config.yaml << 'EOF'
storage:
  type: "s3"
  max_file_size_mb: 50
  
  s3:
    enabled: true
  
  buckets:
    # Uses AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY env vars
    - name: "sudosecure-primary"
      region: "us-east-1"
      priority: 100
      access_key: ""
      secret_key: ""
    
    # Overrides env vars with config credentials (different account)
    - name: "sudosecure-backup-cloudflare"
      region: "auto"
      priority: 90
      endpoint: "https://abc123.r2.cloudflarestorage.com"
      access_key: "R2_SPECIFIC_KEY"
      secret_key: "R2_SPECIFIC_SECRET"
EOF

echo "Created: /tmp/example4-config.yaml"
echo ""
echo "To use:"
echo "  export AWS_ACCESS_KEY_ID='default-key'"
echo "  export AWS_SECRET_ACCESS_KEY='default-secret'"
echo "  chmod 600 /tmp/example4-config.yaml"
echo "  ./server -config /tmp/example4-config.yaml"
echo ""
echo "Behavior:"
echo "  - Primary bucket: Uses env var credentials"
echo "  - Cloudflare bucket: Uses config file credentials"
echo "  - Perfect for mixed environments"
echo ""

# Summary
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Credentials Precedence"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "1. Config file access_key / secret_key (if non-empty)"
echo "2. Environment variables AWS_ACCESS_KEY_ID / AWS_SECRET_ACCESS_KEY"
echo "3. Error if neither configured"
echo ""
echo "This allows:"
echo "  ✓ Default credentials via env vars"
echo "  ✓ Per-bucket overrides via config"
echo "  ✓ Backward compatibility"
echo "  ✓ Maximum flexibility"
echo ""

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Security Checklist"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "□ Restrict config file permissions to owner only:"
echo "    chmod 600 config.s3.yaml"
echo ""
echo "□ Don't commit config with real credentials to git:"
echo "    echo 'config.s3.yaml' >> .gitignore"
echo "    cp config.s3.yaml config.s3.example.yaml  # Example only"
echo ""
echo "□ Use minimal IAM permissions:"
echo "    Create IAM user with S3-only access"
echo "    Avoid using root credentials"
echo ""
echo "□ Rotate credentials quarterly:"
echo "    Create new access key"
echo "    Update config"
echo "    Verify new key works"
echo "    Revoke old key"
echo ""
echo "□ Monitor bucket access logs"
echo "    Enable S3 access logging"
echo "    Review logs regularly"
echo ""

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✅ All examples created successfully!"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
