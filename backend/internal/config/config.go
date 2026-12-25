package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the entire application configuration
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Auth     AuthConfig     `yaml:"auth"`
	Storage  StorageConfig  `yaml:"storage"`
	Audit    AuditConfig    `yaml:"audit"`
	CORS     CORSConfig     `yaml:"cors"`
}

// ServerConfig represents HTTP server configuration
type ServerConfig struct {
	Addr         string `yaml:"addr"`
	ReadTimeout  int    `yaml:"read_timeout"`
	WriteTimeout int    `yaml:"write_timeout"`
	IdleTimeout  int    `yaml:"idle_timeout"`
}

// DatabaseConfig represents MySQL configuration
type DatabaseConfig struct {
	DSN             string `yaml:"dsn"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	JWTSecret        string `yaml:"jwt_secret"`
	TokenExpiryHours int    `yaml:"token_expiry_hours"`
}

// S3BucketConfigFile represents S3 bucket configuration in YAML
type S3BucketConfigFile struct {
	Name      string `yaml:"name"`
	Region    string `yaml:"region"`
	Priority  int    `yaml:"priority"`
	Endpoint  string `yaml:"endpoint"`   // Optional: custom S3-compatible endpoint (e.g., Cloudflare R2)
	AccessKey string `yaml:"access_key"` // Optional: AWS/S3-compatible access key (can be in config or env var)
	SecretKey string `yaml:"secret_key"` // Optional: AWS/S3-compatible secret key (can be in config or env var)
}

// StorageConfig represents file storage configuration
type StorageConfig struct {
	// Filesystem storage
	Directory       string `yaml:"directory"`
	MaxFileSizeMB   int    `yaml:"max_file_size_mb"`
	FilePermissions int    `yaml:"file_permissions"`
	DirPermissions  int    `yaml:"dir_permissions"`

	// S3 storage
	Type    string               `yaml:"type"` // "filesystem" or "s3"
	S3      *S3StorageConfig     `yaml:"s3"`
	Buckets []S3BucketConfigFile `yaml:"buckets"`
}

// S3StorageConfig represents S3-specific configuration
type S3StorageConfig struct {
	Enabled bool `yaml:"enabled"`
}

// AuditConfig represents audit logging configuration
type AuditConfig struct {
	Enabled  bool   `yaml:"enabled"`
	LogLevel string `yaml:"log_level"`
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	AllowedOrigins   []string `yaml:"allowed_origins"`
	AllowedMethods   []string `yaml:"allowed_methods"`
	AllowedHeaders   []string `yaml:"allowed_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
}

// Load loads configuration from YAML file, with environment variable overrides
func Load(configPath string) (*Config, error) {
	// Set defaults
	cfg := &Config{
		Server: ServerConfig{
			Addr:         ":8080",
			ReadTimeout:  30,
			WriteTimeout: 30,
			IdleTimeout:  120,
		},
		Database: DatabaseConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    5,
			ConnMaxLifetime: 300,
		},
		Auth: AuthConfig{
			TokenExpiryHours: 24,
		},
		Storage: StorageConfig{
			Type:            "filesystem",
			Directory:       "./data/files",
			MaxFileSizeMB:   50,
			FilePermissions: 0o600,
			DirPermissions:  0o700,
			S3: &S3StorageConfig{
				Enabled: false,
			},
			Buckets: []S3BucketConfigFile{},
		},
		Audit: AuditConfig{
			Enabled:  true,
			LogLevel: "INFO",
		},
		CORS: CORSConfig{
			AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:5173"},
			AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
			AllowedHeaders:   []string{"Content-Type", "Authorization"},
			AllowCredentials: true,
		},
	}

	// Load from file if it exists
	if configPath != "" {
		data, err := os.ReadFile(configPath)
		if err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("failed to parse config: %w", err)
			}
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// If file doesn't exist, continue with defaults + env overrides
	}

	// Override with environment variables
	cfg.applyEnvOverrides()

	return cfg, nil
}

// applyEnvOverrides applies environment variable overrides
func (c *Config) applyEnvOverrides() {
	// Server
	if addr := os.Getenv("SERVER_ADDR"); addr != "" {
		c.Server.Addr = addr
	}

	// Database
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		c.Database.DSN = dsn
	}

	// Auth
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		c.Auth.JWTSecret = secret
	}

	// Storage
	if dir := os.Getenv("STORAGE_DIR"); dir != "" {
		c.Storage.Directory = dir
	}

	// Audit
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		c.Audit.LogLevel = level
	}
}

// GetReadTimeout returns read timeout as time.Duration
func (s ServerConfig) GetReadTimeout() time.Duration {
	return time.Duration(s.ReadTimeout) * time.Second
}

// GetWriteTimeout returns write timeout as time.Duration
func (s ServerConfig) GetWriteTimeout() time.Duration {
	return time.Duration(s.WriteTimeout) * time.Second
}

// GetIdleTimeout returns idle timeout as time.Duration
func (s ServerConfig) GetIdleTimeout() time.Duration {
	return time.Duration(s.IdleTimeout) * time.Second
}

// GetTokenExpiry returns token expiry as time.Duration
func (a AuthConfig) GetTokenExpiry() time.Duration {
	return time.Duration(a.TokenExpiryHours) * time.Hour
}

// GetMaxFileSize returns max file size in bytes
func (s StorageConfig) GetMaxFileSize() int64 {
	return int64(s.MaxFileSizeMB) * 1024 * 1024
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.Addr == "" {
		return fmt.Errorf("server.addr is required")
	}

	if c.Database.DSN == "" {
		return fmt.Errorf("database.dsn is required")
	}

	if len(c.Auth.JWTSecret) < 32 {
		return fmt.Errorf("auth.jwt_secret must contain at least 32 bytes")
	}

	// Validate storage configuration
	if c.Storage.Type == "s3" {
		if len(c.Storage.Buckets) == 0 {
			return fmt.Errorf("s3 storage requires at least one bucket configuration")
		}
		for i, bucket := range c.Storage.Buckets {
			if bucket.Name == "" {
				return fmt.Errorf("s3 bucket[%d]: name is required", i)
			}
			if bucket.Region == "" {
				return fmt.Errorf("s3 bucket[%d]: region is required", i)
			}
		}
	} else {
		// Filesystem storage
		if c.Storage.Directory == "" {
			return fmt.Errorf("storage.directory is required for filesystem storage")
		}
	}

	if c.Storage.MaxFileSizeMB <= 0 {
		return fmt.Errorf("storage.max_file_size_mb must be greater than 0")
	}

	return nil
}
