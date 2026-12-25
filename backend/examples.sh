#!/bin/bash
# SudoSecure Backend - API Testing Script
# Usage: ./examples.sh

API="http://localhost:8080"

echo "=== SudoSecure Backend Testing ==="
echo ""

# Test 1: Register users
echo "1. Registering users..."
curl -X POST "$API/api/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "email": "alice@example.com",
    "password": "alice-secret",
    "public_key": "-----BEGIN PGP PUBLIC KEY BLOCK-----\nVersion: OpenPGP.js v4.0.0\n...\n-----END PGP PUBLIC KEY BLOCK-----"
  }' 2>/dev/null | jq .

sleep 1

curl -X POST "$API/api/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "bob",
    "email": "bob@example.com",
    "password": "bob-secret",
    "public_key": "-----BEGIN PGP PUBLIC KEY BLOCK-----\nVersion: OpenPGP.js v4.0.0\n...\n-----END PGP PUBLIC KEY BLOCK-----"
  }' 2>/dev/null | jq .

sleep 1

# Test 2: Login
echo ""
echo "2. Alice logging in..."
ALICE_TOKEN=$(curl -s -X POST "$API/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "alice", "password": "alice-secret"}' | jq -r '.access_token')

echo "Alice token: ${ALICE_TOKEN:0:20}..."

# Test 3: List users
echo ""
echo "3. Listing users..."
curl -s -X GET "$API/api/users" \
  -H "Authorization: Bearer $ALICE_TOKEN" | jq .

# Test 4: Get public key
echo ""
echo "4. Getting Bob's public key..."
curl -s -X GET "$API/api/keys/bob" \
  -H "Authorization: Bearer $ALICE_TOKEN" | jq .

# Test 5: Bulk get public keys
echo ""
echo "5. Bulk fetching public keys..."
curl -s -X POST "$API/api/keys/bulk" \
  -H "Authorization: Bearer $ALICE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"usernames": ["alice", "bob"]}' | jq .

# Test 6: Upload file
echo ""
echo "6. Uploading encrypted file..."

# Create test encrypted file
TEST_FILE="test-encrypted.bin"
echo "This is encrypted content" > $TEST_FILE

# Create metadata JSON
METADATA=$(cat <<EOF
{
  "filename": "secret.txt.pgp",
  "recipients": ["alice", "bob"],
  "hash_algorithm": "SHA256",
  "plaintext_hash": "abc123def456..."
}
EOF
)

# Upload with multipart
UPLOAD_RESPONSE=$(curl -s -X POST "$API/api/files/upload" \
  -H "Authorization: Bearer $ALICE_TOKEN" \
  -F "encrypted_file=@$TEST_FILE" \
  -F "metadata=$METADATA")

echo "$UPLOAD_RESPONSE" | jq .

FILE_ID=$(echo "$UPLOAD_RESPONSE" | jq -r '.file_id')
echo "File ID: $FILE_ID"

# Test 7: Get file metadata
echo ""
echo "7. Getting file metadata..."
curl -s -X GET "$API/api/files/$FILE_ID/metadata" \
  -H "Authorization: Bearer $ALICE_TOKEN" | jq .

# Test 8: Download file
echo ""
echo "8. Downloading file..."
curl -s -X GET "$API/api/files/$FILE_ID/download" \
  -H "Authorization: Bearer $ALICE_TOKEN" \
  --output downloaded.bin
echo "Downloaded $(wc -c < downloaded.bin) bytes"

# Test 9: Share file with another user
echo ""
echo "9. Sharing file (granting new recipient access)..."
curl -s -X POST "$API/api/files/$FILE_ID/share" \
  -H "Authorization: Bearer $ALICE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"username": "bob"}' | jq .

# Test 10: View audit log
echo ""
echo "10. Viewing audit log (uploader only)..."
curl -s -X GET "$API/api/files/$FILE_ID/audit" \
  -H "Authorization: Bearer $ALICE_TOKEN" | jq .

# Test 11: Bob downloads file
echo ""
echo "11. Bob downloading file (after being added to ACL)..."
BOB_TOKEN=$(curl -s -X POST "$API/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "bob", "password": "bob-secret"}' | jq -r '.access_token')

curl -s -X GET "$API/api/files/$FILE_ID/download" \
  -H "Authorization: Bearer $BOB_TOKEN" \
  --output bob-downloaded.bin
echo "Bob downloaded $(wc -c < bob-downloaded.bin) bytes"

# Test 12: Revoke access
echo ""
echo "12. Revoking Bob's access..."
curl -s -X POST "$API/api/files/$FILE_ID/revoke" \
  -H "Authorization: Bearer $ALICE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"username": "bob"}' | jq .

# Test 13: Bob tries to download after revocation (should fail)
echo ""
echo "13. Bob trying to download after revocation (should fail)..."
curl -s -X GET "$API/api/files/$FILE_ID/download" \
  -H "Authorization: Bearer $BOB_TOKEN" \
  -w "\nHTTP Status: %{http_code}\n"

# Cleanup
rm -f $TEST_FILE downloaded.bin bob-downloaded.bin

echo ""
echo "=== Testing Complete ==="
