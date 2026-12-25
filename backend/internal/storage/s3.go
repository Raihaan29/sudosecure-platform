package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3BucketConfig represents a single S3 bucket configuration
type S3BucketConfig struct {
	Name     string // Bucket name
	Region   string // AWS region (for AWS S3) or service name (for S3-compatible)
	Priority int    // Priority for reads (higher = preferred). For writes, all buckets are written to.
	Endpoint string // Custom S3-compatible endpoint (e.g., https://r2.cloudflarestorage.com for Cloudflare R2)
	// Leave empty for AWS S3
	AccessKey string // AWS/S3-compatible access key (optional: uses AWS_ACCESS_KEY_ID env var if not set)
	SecretKey string // AWS/S3-compatible secret key (optional: uses AWS_SECRET_ACCESS_KEY env var if not set)
}

// BucketHealth represents the health status of a bucket
type BucketHealth struct {
	Name              string
	Region            string
	Priority          int
	Healthy           bool
	LastHealthCheck   time.Time
	LastFailure       error
	ConsecutiveErrors int
}

// S3Storage implements redundant storage across multiple S3 buckets
// with automatic failover and disaster recovery
type S3Storage struct {
	clients        []*s3.Client
	buckets        []S3BucketConfig
	bucketHealth   []BucketHealth
	uploader       *manager.Uploader
	downloader     *manager.Downloader
	maxSize        int64
	mu             sync.RWMutex
	healthCheckTTL time.Duration
	maxErrorBefore int // Max consecutive errors before marking bucket unhealthy
	syncTicker     *time.Ticker
	done           chan struct{}
}

// NewS3Storage creates a new S3 storage with multiple buckets for redundancy
// Automatically handles failover and disaster recovery
func NewS3Storage(bucketConfigs []S3BucketConfig, maxSize int64) (*S3Storage, error) {
	if len(bucketConfigs) == 0 {
		return nil, fmt.Errorf("at least one S3 bucket configuration is required")
	}

	// Sort by priority (descending)
	sortByPriority(bucketConfigs)

	s3Store := &S3Storage{
		clients:        make([]*s3.Client, 0, len(bucketConfigs)),
		buckets:        bucketConfigs,
		bucketHealth:   make([]BucketHealth, len(bucketConfigs)),
		maxSize:        maxSize,
		healthCheckTTL: 30 * time.Second,
		maxErrorBefore: 3,
		syncTicker:     time.NewTicker(5 * time.Minute),
		done:           make(chan struct{}),
	}

	// Initialize S3 clients for each bucket
	for i, bucketCfg := range bucketConfigs {
		// Load AWS config
		configOpts := []func(*config.LoadOptions) error{
			config.WithRegion(bucketCfg.Region),
		}

		// If credentials are provided in config, use them instead of env vars
		if bucketCfg.AccessKey != "" && bucketCfg.SecretKey != "" {
			configOpts = append(configOpts, config.WithCredentialsProvider(
				aws.NewCredentialsCache(
					NewStaticCredentialsProvider(bucketCfg.AccessKey, bucketCfg.SecretKey),
				),
			))
		}

		cfg, err := config.LoadDefaultConfig(context.Background(), configOpts...)
		if err != nil {
			return nil, fmt.Errorf("failed to load AWS config for bucket %s: %w", bucketCfg.Name, err)
		}

		var client *s3.Client

		// Support S3-compatible services (Cloudflare R2, MinIO, etc.)
		if bucketCfg.Endpoint != "" {
			// Custom endpoint for S3-compatible service
			client = s3.NewFromConfig(cfg, func(o *s3.Options) {
				o.BaseEndpoint = aws.String(bucketCfg.Endpoint)
				o.UsePathStyle = true // Required for S3-compatible services
			})
			authMethod := "env vars"
			if bucketCfg.AccessKey != "" {
				authMethod = "config file"
			}
			fmt.Printf("[S3Storage] Using S3-compatible endpoint for bucket %s: %s (auth: %s)\n", bucketCfg.Name, bucketCfg.Endpoint, authMethod)
		} else {
			// Standard AWS S3
			client = s3.NewFromConfig(cfg)
			authMethod := "env vars"
			if bucketCfg.AccessKey != "" {
				authMethod = "config file"
			}
			fmt.Printf("[S3Storage] Using AWS S3 for bucket %s (region: %s, auth: %s)\n", bucketCfg.Name, bucketCfg.Region, authMethod)
		}

		s3Store.clients = append(s3Store.clients, client)

		// Test bucket connectivity
		_, err = client.HeadBucket(context.Background(), &s3.HeadBucketInput{
			Bucket: aws.String(bucketCfg.Name),
		})

		s3Store.bucketHealth[i] = BucketHealth{
			Name:            bucketCfg.Name,
			Region:          bucketCfg.Region,
			Priority:        bucketCfg.Priority,
			Healthy:         err == nil,
			LastHealthCheck: time.Now(),
			LastFailure:     err,
		}

		if err != nil {
			// Don't fail if bucket is not accessible - we'll retry later
			fmt.Printf("Warning: S3 bucket %s not accessible on startup: %v\n", bucketCfg.Name, err)
		}
	}

	// Start background health check and disaster recovery sync
	go s3Store.backgroundHealthCheck()
	go s3Store.backgroundDisasterRecovery()

	return s3Store, nil
}

// backgroundHealthCheck periodically checks bucket health
func (s3s *S3Storage) backgroundHealthCheck() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s3s.checkAllBucketsHealth()
		case <-s3s.done:
			return
		}
	}
}

// checkAllBucketsHealth checks health of all buckets
func (s3s *S3Storage) checkAllBucketsHealth() {
	s3s.mu.Lock()
	defer s3s.mu.Unlock()

	for i, client := range s3s.clients {
		_, err := client.HeadBucket(context.Background(), &s3.HeadBucketInput{
			Bucket: aws.String(s3s.buckets[i].Name),
		})

		if err != nil {
			s3s.bucketHealth[i].ConsecutiveErrors++
			s3s.bucketHealth[i].LastFailure = err
			if s3s.bucketHealth[i].ConsecutiveErrors >= s3s.maxErrorBefore {
				s3s.bucketHealth[i].Healthy = false
				fmt.Printf("[S3Storage] Bucket %s marked as unhealthy after %d consecutive errors\n",
					s3s.buckets[i].Name, s3s.bucketHealth[i].ConsecutiveErrors)
			}
		} else {
			if !s3s.bucketHealth[i].Healthy {
				fmt.Printf("[S3Storage] Bucket %s recovered and marked as healthy\n", s3s.buckets[i].Name)
			}
			s3s.bucketHealth[i].ConsecutiveErrors = 0
			s3s.bucketHealth[i].Healthy = true
			s3s.bucketHealth[i].LastFailure = nil
		}
		s3s.bucketHealth[i].LastHealthCheck = time.Now()
	}
}

// backgroundDisasterRecovery periodically syncs files from healthy primary to backups
func (s3s *S3Storage) backgroundDisasterRecovery() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Only sync if we have a healthy primary bucket
			s3s.mu.RLock()
			if len(s3s.clients) > 1 && s3s.bucketHealth[0].Healthy {
				s3s.mu.RUnlock()
				// Run disaster recovery in background
				go s3s.syncPrimaryToBackups()
			} else {
				s3s.mu.RUnlock()
			}
		case <-s3s.done:
			return
		}
	}
}

// getHealthyBucketForRead returns the first healthy bucket or falls back to any available bucket
func (s3s *S3Storage) getHealthyBucketForRead() (int, error) {
	s3s.mu.RLock()
	defer s3s.mu.RUnlock()

	// First try healthy buckets in priority order
	for i, health := range s3s.bucketHealth {
		if health.Healthy {
			return i, nil
		}
	}

	// If no healthy bucket, try any bucket (fallback)
	for i := range s3s.clients {
		return i, nil
	}

	return -1, fmt.Errorf("no buckets available")
}

// SaveFile uploads a file to all configured S3 buckets (redundancy)
// Returns the file size if successful. Tries all healthy buckets, falls back to any if needed
func (s3s *S3Storage) SaveFile(fileID string, data io.Reader) (int64, error) {
	s3s.mu.Lock()
	defer s3s.mu.Unlock()

	// Read data into memory (limited to maxSize to prevent OOM)
	limitedReader := io.LimitReader(data, s3s.maxSize)
	fileData, err := io.ReadAll(limitedReader)
	if err != nil {
		return 0, fmt.Errorf("failed to read file data: %w", err)
	}

	size := int64(len(fileData))

	// Upload to all buckets concurrently for redundancy
	errChan := make(chan error, len(s3s.clients))
	var wg sync.WaitGroup
	successCount := 0
	var successMu sync.Mutex

	for i, client := range s3s.clients {
		wg.Add(1)
		go func(idx int, cl *s3.Client) {
			defer wg.Done()

			reader := bytes.NewReader(fileData)
			_, err := cl.PutObject(context.Background(), &s3.PutObjectInput{
				Bucket: aws.String(s3s.buckets[idx].Name),
				Key:    aws.String(fileID),
				Body:   reader,
			})
			if err != nil {
				errChan <- fmt.Errorf("failed to upload to bucket %s: %w", s3s.buckets[idx].Name, err)
			} else {
				successMu.Lock()
				successCount++
				successMu.Unlock()
			}
		}(i, client)
	}

	wg.Wait()
	close(errChan)

	// Collect errors from all uploads
	var uploadErrors []error
	for err := range errChan {
		uploadErrors = append(uploadErrors, err)
	}

	// If all buckets failed, return error
	if successCount == 0 {
		return 0, fmt.Errorf("failed to upload to all buckets: %v", uploadErrors)
	}

	// If some buckets failed, log but continue (partial redundancy is acceptable)
	if len(uploadErrors) > 0 {
		fmt.Printf("[S3Storage] Warning: Failed to upload to %d of %d buckets during save: %v\n",
			len(uploadErrors), len(s3s.clients), uploadErrors)
	}

	return size, nil
}

// GetFile retrieves a file from the highest priority available bucket
// Automatically falls back to other buckets if the primary is unavailable
func (s3s *S3Storage) GetFile(fileID string) (io.ReadCloser, error) {
	idx, err := s3s.getHealthyBucketForRead()
	if err != nil {
		return nil, err
	}

	s3s.mu.RLock()
	client := s3s.clients[idx]
	bucketName := s3s.buckets[idx].Name
	s3s.mu.RUnlock()

	result, err := client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(fileID),
	})

	if err != nil {
		// Try other buckets as fallback
		s3s.mu.RLock()
		defer s3s.mu.RUnlock()

		var lastErr error
		for i, c := range s3s.clients {
			if i == idx {
				continue // Already tried this one
			}
			result, err := c.GetObject(context.Background(), &s3.GetObjectInput{
				Bucket: aws.String(s3s.buckets[i].Name),
				Key:    aws.String(fileID),
			})
			if err == nil {
				fmt.Printf("[S3Storage] Failover: Retrieved file from bucket %s (primary %s was unavailable)\n",
					s3s.buckets[i].Name, bucketName)
				return result.Body, nil
			}
			lastErr = err
		}

		return nil, fmt.Errorf("file not found in any bucket: %w", lastErr)
	}

	return result.Body, nil
}

// DeleteFile removes a file from all configured buckets
func (s3s *S3Storage) DeleteFile(fileID string) error {
	s3s.mu.Lock()
	defer s3s.mu.Unlock()

	var wg sync.WaitGroup
	errChan := make(chan error, len(s3s.clients))
	successCount := 0
	var successMu sync.Mutex

	// Delete from all buckets concurrently
	for i, client := range s3s.clients {
		wg.Add(1)
		go func(idx int, cl *s3.Client) {
			defer wg.Done()

			_, err := cl.DeleteObject(context.Background(), &s3.DeleteObjectInput{
				Bucket: aws.String(s3s.buckets[idx].Name),
				Key:    aws.String(fileID),
			})
			if err != nil {
				errChan <- fmt.Errorf("failed to delete from bucket %s: %w", s3s.buckets[idx].Name, err)
			} else {
				successMu.Lock()
				successCount++
				successMu.Unlock()
			}
		}(i, client)
	}

	wg.Wait()
	close(errChan)

	// Collect errors
	var deleteErrors []error
	for err := range errChan {
		deleteErrors = append(deleteErrors, err)
	}

	// If at least one bucket succeeded, consider it success
	if successCount > 0 {
		if len(deleteErrors) > 0 {
			fmt.Printf("[S3Storage] Warning: Failed to delete from %d of %d buckets: %v\n",
				len(deleteErrors), len(s3s.clients), deleteErrors)
		}
		return nil
	}

	return fmt.Errorf("failed to delete from all buckets: %v", deleteErrors)
}

// FileExists checks if a file exists in any bucket (returns true if exists in at least one)
func (s3s *S3Storage) FileExists(fileID string) (bool, error) {
	s3s.mu.RLock()
	defer s3s.mu.RUnlock()

	for i, client := range s3s.clients {
		_, err := client.HeadObject(context.Background(), &s3.HeadObjectInput{
			Bucket: aws.String(s3s.buckets[i].Name),
			Key:    aws.String(fileID),
		})

		if err == nil {
			return true, nil
		}
	}

	return false, nil
}

// GetFileSize retrieves file size from the highest priority available bucket
func (s3s *S3Storage) GetFileSize(fileID string) (int64, error) {
	idx, err := s3s.getHealthyBucketForRead()
	if err != nil {
		return 0, err
	}

	s3s.mu.RLock()
	client := s3s.clients[idx]
	bucketName := s3s.buckets[idx].Name
	s3s.mu.RUnlock()

	result, err := client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(fileID),
	})

	if err == nil && result.ContentLength != nil {
		return *result.ContentLength, nil
	}

	// Fallback to other buckets
	s3s.mu.RLock()
	defer s3s.mu.RUnlock()

	for i, c := range s3s.clients {
		if i == idx {
			continue
		}
		result, err := c.HeadObject(context.Background(), &s3.HeadObjectInput{
			Bucket: aws.String(s3s.buckets[i].Name),
			Key:    aws.String(fileID),
		})
		if err == nil && result.ContentLength != nil {
			return *result.ContentLength, nil
		}
	}

	return 0, fmt.Errorf("file not found in any bucket")
}

// GetBucketStatus returns status info for all buckets (for monitoring/debugging)
func (s3s *S3Storage) GetBucketStatus() []BucketHealth {
	s3s.mu.RLock()
	defer s3s.mu.RUnlock()

	status := make([]BucketHealth, len(s3s.bucketHealth))
	copy(status, s3s.bucketHealth)
	return status
}

// syncPrimaryToBackups syncs all files from primary bucket to secondary buckets
// This is called automatically on a schedule as part of disaster recovery
func (s3s *S3Storage) syncPrimaryToBackups() error {
	s3s.mu.Lock()
	if len(s3s.clients) < 2 {
		s3s.mu.Unlock()
		return fmt.Errorf("at least 2 buckets required for disaster recovery sync")
	}

	primaryClient := s3s.clients[0]
	primaryBucket := s3s.buckets[0].Name
	s3s.mu.Unlock()

	fmt.Printf("[S3Storage] Starting disaster recovery sync from primary bucket %s\n", primaryBucket)

	// List all objects in primary bucket
	paginator := s3.NewListObjectsV2Paginator(primaryClient, &s3.ListObjectsV2Input{
		Bucket: aws.String(primaryBucket),
	})

	var syncErrors []error
	fileCount := 0
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.Background())
		if err != nil {
			return fmt.Errorf("failed to list objects: %w", err)
		}

		for _, obj := range page.Contents {
			if obj.Key == nil {
				continue
			}
			fileCount++

			// Sync this object to all secondary buckets
			if err := s3s.syncFileToSecondaryBuckets(primaryClient, primaryBucket, *obj.Key); err != nil {
				syncErrors = append(syncErrors, err)
			}
		}
	}

	fmt.Printf("[S3Storage] Disaster recovery sync completed: synced %d files\n", fileCount)

	if len(syncErrors) > 0 {
		return fmt.Errorf("disaster recovery completed with %d errors: %v", len(syncErrors), syncErrors)
	}

	return nil
}

// syncFileToSecondaryBuckets syncs a single file to all secondary buckets
func (s3s *S3Storage) syncFileToSecondaryBuckets(primaryClient *s3.Client, primaryBucket, fileID string) error {
	// Get from primary
	result, err := primaryClient.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(primaryBucket),
		Key:    aws.String(fileID),
	})
	if err != nil {
		return fmt.Errorf("failed to get file %s: %w", fileID, err)
	}
	defer result.Body.Close()

	fileData, err := io.ReadAll(result.Body)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", fileID, err)
	}

	// Write to secondary buckets
	s3s.mu.RLock()
	secondaryClients := s3s.clients[1:]
	secondaryBuckets := s3s.buckets[1:]
	s3s.mu.RUnlock()

	var wg sync.WaitGroup
	for i, client := range secondaryClients {
		wg.Add(1)
		go func(idx int, cl *s3.Client) {
			defer wg.Done()
			reader := bytes.NewReader(fileData)
			_, _ = cl.PutObject(context.Background(), &s3.PutObjectInput{
				Bucket: aws.String(secondaryBuckets[idx].Name),
				Key:    aws.String(fileID),
				Body:   reader,
			})
		}(i, client)
	}

	wg.Wait()
	return nil
}

// Close gracefully shuts down background goroutines
func (s3s *S3Storage) Close() error {
	close(s3s.done)
	s3s.syncTicker.Stop()
	return nil
}

// StaticCredentialsProvider provides static AWS credentials
type StaticCredentialsProvider struct {
	AccessKeyID     string
	SecretAccessKey string
}

// Retrieve returns the credentials
func (p *StaticCredentialsProvider) Retrieve(ctx context.Context) (aws.Credentials, error) {
	return aws.Credentials{
		AccessKeyID:     p.AccessKeyID,
		SecretAccessKey: p.SecretAccessKey,
	}, nil
}

// NewStaticCredentialsProvider creates a new static credentials provider
func NewStaticCredentialsProvider(accessKey, secretKey string) *StaticCredentialsProvider {
	return &StaticCredentialsProvider{
		AccessKeyID:     accessKey,
		SecretAccessKey: secretKey,
	}
}

// Helper function to sort buckets by priority (higher priority first)
func sortByPriority(buckets []S3BucketConfig) {
	for i := 0; i < len(buckets); i++ {
		maxIdx := i
		for j := i + 1; j < len(buckets); j++ {
			if buckets[j].Priority > buckets[maxIdx].Priority {
				maxIdx = j
			}
		}
		buckets[i], buckets[maxIdx] = buckets[maxIdx], buckets[i]
	}
}
