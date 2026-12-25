package config

import "testing"

func TestValidateRequires32ByteJWTSecret(t *testing.T) {
	cfg := &Config{
		Server:   ServerConfig{Addr: ":8080"},
		Database: DatabaseConfig{DSN: "user:placeholder@tcp(localhost:3306)/sudosecure"},
		Auth:     AuthConfig{JWTSecret: "short"},
		Storage: StorageConfig{
			Type:          "filesystem",
			Directory:     "./data/files",
			MaxFileSizeMB: 50,
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject JWT secrets shorter than 32 bytes")
	}

	cfg.Auth.JWTSecret = "12345678901234567890123456789012"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate rejected a 32-byte JWT secret: %v", err)
	}
}
