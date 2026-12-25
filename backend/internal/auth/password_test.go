package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestPasswordHashUsesBcryptAndUpgradesLegacyHash(t *testing.T) {
	password := "correct horse battery staple"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}
	if !strings.HasPrefix(hash, "$2") {
		t.Fatalf("HashPassword returned a non-bcrypt hash: %q", hash)
	}
	if !VerifyPassword(password, hash) {
		t.Fatal("VerifyPassword rejected the correct password")
	}
	if VerifyPassword("incorrect password", hash) {
		t.Fatal("VerifyPassword accepted an incorrect password")
	}
	if NeedsPasswordRehash(hash) {
		t.Fatal("NeedsPasswordRehash returned true for a current bcrypt hash")
	}

	legacyDigest := sha256.Sum256([]byte(password))
	legacyHash := hex.EncodeToString(legacyDigest[:])
	if !VerifyPassword(password, legacyHash) {
		t.Fatal("VerifyPassword rejected a legacy SHA-256 password hash")
	}
	if !NeedsPasswordRehash(legacyHash) {
		t.Fatal("NeedsPasswordRehash returned false for a legacy hash")
	}
}

func TestPasswordHashSupportsLongPasswords(t *testing.T) {
	password := strings.Repeat("x", 73)
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned an error for a long password: %v", err)
	}
	if !VerifyPassword(password, hash) {
		t.Fatal("VerifyPassword rejected a long password")
	}
	if VerifyPassword(password+"y", hash) {
		t.Fatal("VerifyPassword accepted a different long password")
	}
}
