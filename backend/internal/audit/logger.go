package audit

import (
	"time"

	"sudosecure/backend/internal/db"
)

type AuditLogger struct {
	repo *db.Repository
}

func NewAuditLogger(repo *db.Repository) *AuditLogger {
	return &AuditLogger{repo: repo}
}

// LogUpload logs a file upload event
func (al *AuditLogger) LogUpload(fileID, username, ip string) error {
	event := &db.AuditLog{
		FileID:    fileID,
		Username:  username,
		Action:    "UPLOAD",
		Timestamp: time.Now(),
		IP:        ip,
	}
	return al.repo.LogAuditEvent(event)
}

// LogDownload logs a file download event
func (al *AuditLogger) LogDownload(fileID, username, ip string) error {
	event := &db.AuditLog{
		FileID:    fileID,
		Username:  username,
		Action:    "DOWNLOAD",
		Timestamp: time.Now(),
		IP:        ip,
	}
	return al.repo.LogAuditEvent(event)
}

// LogShare logs a file share event
func (al *AuditLogger) LogShare(fileID, username, ip string) error {
	event := &db.AuditLog{
		FileID:    fileID,
		Username:  username,
		Action:    "SHARE",
		Timestamp: time.Now(),
		IP:        ip,
	}
	return al.repo.LogAuditEvent(event)
}

// LogRevoke logs a file revoke event
func (al *AuditLogger) LogRevoke(fileID, username, ip string) error {
	event := &db.AuditLog{
		FileID:    fileID,
		Username:  username,
		Action:    "REVOKE",
		Timestamp: time.Now(),
		IP:        ip,
	}
	return al.repo.LogAuditEvent(event)
}

// LogDelete logs a file deletion event
func (al *AuditLogger) LogDelete(fileID, username, ip string) error {
	event := &db.AuditLog{
		FileID:    fileID,
		Username:  username,
		Action:    "DELETE",
		Timestamp: time.Now(),
		IP:        ip,
	}
	return al.repo.LogAuditEvent(event)
}
