package storage

import "io"

// StorageBackend defines the interface for file storage (filesystem or S3)
type StorageBackend interface {
	// SaveFile stores a file and returns its size
	SaveFile(fileID string, data io.Reader) (int64, error)

	// GetFile retrieves a file
	GetFile(fileID string) (io.ReadCloser, error)

	// DeleteFile removes a file
	DeleteFile(fileID string) error

	// FileExists checks if a file exists
	FileExists(fileID string) (bool, error)

	// GetFileSize returns the file size
	GetFileSize(fileID string) (int64, error)
}
