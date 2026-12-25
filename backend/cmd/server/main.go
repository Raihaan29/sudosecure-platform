package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"sudosecure/backend/internal/audit"
	"sudosecure/backend/internal/auth"
	"sudosecure/backend/internal/config"
	"sudosecure/backend/internal/db"
	"sudosecure/backend/internal/handlers"
	"sudosecure/backend/internal/middleware"
	"sudosecure/backend/internal/storage"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

func main() {
	// Parse command-line flags
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	if err := auth.ConfigureJWTSecret(cfg.Auth.JWTSecret); err != nil {
		log.Fatalf("Invalid JWT secret: %v", err)
	}

	log.Printf("✓ Configuration loaded from %s", *configPath)

	// Database connection
	dsn := ensureParseTime(cfg.Database.DSN)
	database, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Configure connection pool
	database.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	database.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	database.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second)

	if err := database.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("✓ Connected to database")

	// Ensure migrations are applied
	if err := ensureMigrations(database); err != nil {
		log.Fatalf("Failed to apply migrations: %v", err)
	}

	// Storage setup
	var fileStore storage.StorageBackend

	if cfg.Storage.Type == "s3" {
		// Initialize S3 storage
		log.Println("✓ Initializing S3 storage with multiple buckets...")

		// Convert config buckets to S3BucketConfig
		var s3Buckets []storage.S3BucketConfig
		for _, b := range cfg.Storage.Buckets {
			s3Buckets = append(s3Buckets, storage.S3BucketConfig{
				Name:      b.Name,
				Region:    b.Region,
				Priority:  b.Priority,
				Endpoint:  b.Endpoint,
				AccessKey: b.AccessKey,
				SecretKey: b.SecretKey,
			})
		}

		s3Store, err := storage.NewS3Storage(s3Buckets, cfg.Storage.GetMaxFileSize())
		if err != nil {
			log.Fatalf("Failed to initialize S3 storage: %v", err)
		}
		fileStore = s3Store

		log.Printf("✓ S3 storage initialized with %d bucket(s)", len(s3Buckets))
		for i, b := range s3Buckets {
			endpoint := b.Endpoint
			if endpoint == "" {
				endpoint = "AWS S3 (" + b.Region + ")"
			}
			log.Printf("  [%d] %s (endpoint: %s, priority: %d)", i+1, b.Name, endpoint, b.Priority)
		}
	} else {
		// Filesystem storage
		if err := os.MkdirAll(cfg.Storage.Directory, os.FileMode(cfg.Storage.DirPermissions)); err != nil {
			log.Fatalf("Failed to create storage directory: %v", err)
		}

		log.Printf("✓ Using filesystem storage directory: %s", cfg.Storage.Directory)
		fileStore = storage.NewFilesystemStorage(cfg.Storage.Directory)
	}

	// Initialize services
	dbRepo := db.NewRepository(database)
	auditLogger := audit.NewAuditLogger(dbRepo)

	// Initialize handlers with dependencies
	authHandler := handlers.NewAuthHandler(dbRepo, cfg.Audit.LogLevel == "DEBUG")
	userHandler := handlers.NewUserHandler(dbRepo)
	keyHandler := handlers.NewKeyHandler(dbRepo)
	fileHandler := handlers.NewFileHandler(dbRepo, fileStore, auditLogger)
	rootHandler := handlers.NewRootHandler(dbRepo)

	// Setup router
	router := mux.NewRouter()

	// Auth endpoints (no JWT required)
	router.Use(middleware.RequestLogger(cfg.Audit.LogLevel == "DEBUG"))
	router.HandleFunc("/api/auth/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/api/auth/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/api/auth/passkeys/login/options", authHandler.PasskeysLoginOptions).Methods("POST")
	router.HandleFunc("/api/auth/passkeys/login/verify", authHandler.PasskeysLoginVerify).Methods("POST")

	// Protected endpoints
	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(middleware.JWTAuthMiddleware(dbRepo))

	// Auth endpoints (protected)
	protected.HandleFunc("/auth/me", authHandler.AuthMe).Methods("GET")
	protected.HandleFunc("/auth/passkeys/register/options", authHandler.PasskeysRegisterOptions).Methods("POST")
	protected.HandleFunc("/auth/passkeys/register/verify", authHandler.PasskeysRegisterVerify).Methods("POST")

	// User endpoints
	protected.HandleFunc("/users", userHandler.ListUsers).Methods("GET")

	// Key endpoints
	protected.HandleFunc("/keys/{username}", keyHandler.GetPublicKey).Methods("GET")
	protected.HandleFunc("/keys/bulk", keyHandler.BulkGetPublicKeys).Methods("POST")

	// File endpoints
	protected.HandleFunc("/files", fileHandler.ListFiles).Methods("GET")
	protected.HandleFunc("/files/upload", fileHandler.Upload).Methods("POST")
	protected.HandleFunc("/files/{file_id}/download", fileHandler.Download).Methods("GET")
	protected.HandleFunc("/files/{file_id}/metadata", fileHandler.GetMetadata).Methods("GET")
	protected.HandleFunc("/files/{file_id}/delete", fileHandler.Delete).Methods("DELETE")
	protected.HandleFunc("/files/{file_id}/share", fileHandler.Share).Methods("POST")
	protected.HandleFunc("/files/{file_id}/revoke", fileHandler.Revoke).Methods("POST")
	protected.HandleFunc("/files/{file_id}/audit", fileHandler.GetAudit).Methods("GET")

	// Group endpoints (per OpenAPI spec)
	protected.HandleFunc("/groups", rootHandler.ListGroups).Methods("GET")
	protected.HandleFunc("/groups", rootHandler.CreateGroup).Methods("POST")
	protected.HandleFunc("/groups/{group_name}", rootHandler.DeleteGroup).Methods("DELETE")
	protected.HandleFunc("/groups/{group_name}/members", rootHandler.GetGroupMembers).Methods("GET")
	protected.HandleFunc("/groups/{group_name}/members", rootHandler.AddGroupMember).Methods("POST")
	protected.HandleFunc("/groups/{group_name}/members/{username}", rootHandler.RemoveGroupMember).Methods("DELETE")

	// Root endpoints
	protected.HandleFunc("/root/files", rootHandler.ListFiles).Methods("GET")
	protected.HandleFunc("/root/files/{file_id}/audit", rootHandler.GetAudit).Methods("GET")

	// Server configuration
	server := &http.Server{
		Addr:         cfg.Server.Addr,
		Handler:      router,
		ReadTimeout:  cfg.Server.GetReadTimeout(),
		WriteTimeout: cfg.Server.GetWriteTimeout(),
		IdleTimeout:  cfg.Server.GetIdleTimeout(),
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("Server listening on %s", cfg.Server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}

func ensureMigrations(dbConn *sql.DB) error {
	requiredTables := []string{
		"users",
		"webauthn_credentials",
		"public_keys",
		"files",
		"file_recipients",
		"audit_logs",
	}

	missing, err := missingTables(dbConn, requiredTables)
	if err != nil {
		return err
	}
	if len(missing) == 0 {
		log.Println("✓ Migrations already applied")
		return nil
	}

	log.Printf("Applying migrations (missing tables: %v)", missing)

	migrationPath := filepath.Join("migrations", "001_init_schema.sql")
	content, err := os.ReadFile(migrationPath)
	if err != nil {
		return err
	}

	statements := splitSQLStatements(string(content))
	for _, stmt := range statements {
		if _, err := dbConn.Exec(stmt); err != nil {
			return err
		}
	}

	log.Println("✓ Migrations applied")
	return nil
}

func missingTables(dbConn *sql.DB, tables []string) ([]string, error) {
	missing := []string{}
	for _, table := range tables {
		var count int
		err := dbConn.QueryRow(
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?",
			table,
		).Scan(&count)
		if err != nil {
			return nil, err
		}
		if count == 0 {
			missing = append(missing, table)
		}
	}
	return missing, nil
}

func splitSQLStatements(sqlText string) []string {
	statements := []string{}
	current := ""
	for _, r := range sqlText {
		if r == ';' {
			trimmed := strings.TrimSpace(current)
			if trimmed != "" {
				statements = append(statements, trimmed)
			}
			current = ""
			continue
		}
		current += string(r)
	}
	trimmed := strings.TrimSpace(current)
	if trimmed != "" {
		statements = append(statements, trimmed)
	}
	return statements
}

func ensureParseTime(dsn string) string {
	if strings.Contains(dsn, "parseTime=") {
		return dsn
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&parseTime=true"
	}
	return dsn + "?parseTime=true"
}
