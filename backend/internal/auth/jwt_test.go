package auth

import (
	"strings"
	"testing"
)

func TestJWTSecretMustBeConfigured(t *testing.T) {
	previousSecret := jwtSecret
	jwtSecret = nil
	t.Cleanup(func() {
		jwtSecret = previousSecret
	})

	if _, err := GenerateToken("alice", false); err == nil {
		t.Fatal("GenerateToken should fail without a configured secret")
	}
	if _, err := VerifyToken("invalid"); err == nil {
		t.Fatal("VerifyToken should fail without a configured secret")
	}
	if err := ConfigureJWTSecret("too-short"); err == nil {
		t.Fatal("ConfigureJWTSecret should reject secrets shorter than 32 bytes")
	}

	if err := ConfigureJWTSecret(strings.Repeat("s", 32)); err != nil {
		t.Fatalf("ConfigureJWTSecret returned an error for a valid-length secret: %v", err)
	}

	token, err := GenerateToken("alice", true)
	if err != nil {
		t.Fatalf("GenerateToken returned an error: %v", err)
	}
	claims, err := VerifyToken(token)
	if err != nil {
		t.Fatalf("VerifyToken returned an error: %v", err)
	}
	if claims.Username != "alice" || !claims.IsRoot {
		t.Fatalf("unexpected claims: username=%q is_root=%t", claims.Username, claims.IsRoot)
	}
}
