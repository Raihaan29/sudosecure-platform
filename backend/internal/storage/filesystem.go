package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// FilesystemStorage stores encrypted files on the filesystem
type FilesystemStorage struct {
	basePath string
}

// NewFilesystemStorage creates a new filesystem storage
func NewFilesystemStorage(basePath string) *FilesystemStorage {
	return &FilesystemStorage{basePath: basePath}
}

// SaveFile stores an encrypted file and returns its storage path
func (fs *FilesystemStorage) SaveFile(fileID string, data io.Reader) (int64, error) {
	filePath := filepath.Join(fs.basePath, fileID)

	// Create parent directory if needed
	if err := os.MkdirAll(filepath.Dir(filePath), 0700); err != nil {
		return 0, fmt.Errorf("failed to create directory: %w", err)
	}

	// Create file with restricted permissions
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return 0, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy data, limited to 50MB
	const maxSize = 50 * 1024 * 1024
	limitedReader := io.LimitReader(data, maxSize)
	written, err := io.Copy(file, limitedReader)
	if err != nil {
		os.Remove(filePath) // Clean up on error
		return 0, fmt.Errorf("failed to write file: %w", err)
	}

	return written, nil
}

// GetFile retrieves an encrypted file for download
func (fs *FilesystemStorage) GetFile(fileID string) (io.ReadCloser, error) {
	filePath := filepath.Join(fs.basePath, fileID)
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}
	return file, nil
}

// DeleteFile removes a stored file
func (fs *FilesystemStorage) DeleteFile(fileID string) error {
	filePath := filepath.Join(fs.basePath, fileID)
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// FileExists checks if a file exists
func (fs *FilesystemStorage) FileExists(fileID string) (bool, error) {
	filePath := filepath.Join(fs.basePath, fileID)
	_, err := os.Stat(filePath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// GetFileSize returns the size of a stored file
func (fs *FilesystemStorage) GetFileSize(fileID string) (int64, error) {
	filePath := filepath.Join(fs.basePath, fileID)
	info, err := os.Stat(filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to get file info: %w", err)
	}
	return info.Size(), nil
}
