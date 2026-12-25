package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"sudosecure/backend/internal/audit"
	"sudosecure/backend/internal/db"
	"sudosecure/backend/internal/middleware"
	"sudosecure/backend/internal/storage"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type FileHandler struct {
	repo        *db.Repository
	storage     storage.StorageBackend
	auditLogger *audit.AuditLogger
}

func NewFileHandler(repo *db.Repository, storage storage.StorageBackend, auditLogger *audit.AuditLogger) *FileHandler {
	return &FileHandler{
		repo:        repo,
		storage:     storage,
		auditLogger: auditLogger,
	}
}

// ListFiles lists files accessible to the authenticated user
func (h *FileHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)

	items, err := h.repo.ListFilesForUser(username)
	if err != nil {
		http.Error(w, "Failed to list files", http.StatusInternalServerError)
		return
	}

	response := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		response = append(response, map[string]interface{}{
			"file_id":    item.FileID,
			"uploader":   item.Uploader,
			"filename":   item.Filename,
			"created_at": item.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"files": response,
	})
}

// Upload handles encrypted file upload
func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	ip := middleware.GetClientIP(r)

	// Parse multipart form
	if err := r.ParseMultipartForm(1024 * 1024 * 1024); err != nil {
		http.Error(w, "File too large (max 1GB)", http.StatusRequestEntityTooLarge)
		return
	}

	// Get encrypted file
	file, _, err := r.FormFile("encrypted_file")
	if err != nil {
		http.Error(w, "Missing encrypted_file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Get metadata
	metadataStr := r.FormValue("metadata")
	if metadataStr == "" {
		http.Error(w, "Missing metadata", http.StatusBadRequest)
		return
	}

	var metadata struct {
		Filename          string   `json:"filename"`
		Recipients        []string `json:"recipients"`
		Groups            []string `json:"groups"`
		HashAlgorithm     string   `json:"hash_algorithm"`
		PlaintextHash     string   `json:"plaintext_hash"`
		BlockchainNetwork string   `json:"blockchain_network"`
		BlockchainTxHash  string   `json:"blockchain_tx_hash"`
		AnchorHash        string   `json:"anchor_hash"`
		AnchorTimestamp   string   `json:"anchor_timestamp"`
	}

	if err := json.Unmarshal([]byte(metadataStr), &metadata); err != nil {
		http.Error(w, "Invalid metadata format", http.StatusBadRequest)
		return
	}

	// Expand group recipients to usernames
	var expandedRecipients []string
	expandedRecipients = append(expandedRecipients, metadata.Recipients...)

	if len(metadata.Groups) > 0 {
		groupMembers, err := h.repo.GetGroupMembersForNames(metadata.Groups)
		if err != nil {
			http.Error(w, "Failed to expand groups", http.StatusInternalServerError)
			return
		}
		expandedRecipients = append(expandedRecipients, groupMembers...)
	}

	// Deduplicate recipients
	recipientMap := make(map[string]bool)
	var uniqueRecipients []string
	for _, r := range expandedRecipients {
		if !recipientMap[r] {
			recipientMap[r] = true
			uniqueRecipients = append(uniqueRecipients, r)
		}
	}

	// Validate required fields
	if metadata.Filename == "" || len(uniqueRecipients) == 0 || metadata.HashAlgorithm == "" || metadata.PlaintextHash == "" || metadata.BlockchainNetwork == "" || metadata.BlockchainTxHash == "" || metadata.AnchorHash == "" || metadata.AnchorTimestamp == "" {
		http.Error(w, "Missing required metadata fields", http.StatusBadRequest)
		return
	}

	anchorTimestamp, err := time.Parse(time.RFC3339, metadata.AnchorTimestamp)
	if err != nil {
		http.Error(w, "Invalid anchor_timestamp", http.StatusBadRequest)
		return
	}

	// CRITICAL: Uploader must be in recipient list
	uploaderInRecipients := false
	for _, recipient := range uniqueRecipients {
		if recipient == username {
			uploaderInRecipients = true
			break
		}
	}
	if !uploaderInRecipients {
		http.Error(w, "Uploader must be in recipient list", http.StatusBadRequest)
		return
	}

	// Generate file ID
	fileID := uuid.New().String()

	// Store encrypted file (streaming)
	size, err := h.storage.SaveFile(fileID, file)
	if err != nil {
		http.Error(w, "Failed to store file", http.StatusInternalServerError)
		return
	}

	// Create file metadata record
	fileRecord := &db.File{
		FileID:            fileID,
		Uploader:          username,
		Filename:          metadata.Filename,
		CreatedAt:         time.Now(),
		Size:              size,
		PlaintextHash:     metadata.PlaintextHash,
		HashAlgorithm:     metadata.HashAlgorithm,
		BlockchainNetwork: metadata.BlockchainNetwork,
		BlockchainTxHash:  metadata.BlockchainTxHash,
		AnchorHash:        metadata.AnchorHash,
		AnchorTimestamp:   anchorTimestamp,
	}

	if err := h.repo.CreateFile(fileRecord); err != nil {
		h.storage.DeleteFile(fileID) // Clean up on error
		http.Error(w, "Failed to create file metadata", http.StatusInternalServerError)
		return
	}

	// Add recipients to ACL
	for _, recipient := range uniqueRecipients {
		if err := h.repo.AddFileRecipient(fileID, recipient); err != nil {
			http.Error(w, "Failed to add recipient", http.StatusInternalServerError)
			return
		}
	}

	// Log upload
	if err := h.auditLogger.LogUpload(fileID, username, ip); err != nil {
		// Log but don't fail the upload
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"file_id": fileID})
}

// Download retrieves encrypted file
func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	ip := middleware.GetClientIP(r)
	fileID := mux.Vars(r)["file_id"]

	if fileID == "" {
		http.Error(w, "Missing file_id", http.StatusBadRequest)
		return
	}

	// Check if file exists
	file, err := h.repo.GetFile(fileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Check access control - user must be in ACL
	canAccess, err := h.repo.CanAccessFile(fileID, username)
	if err != nil || !canAccess {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	// Get file from storage
	fileReader, err := h.storage.GetFile(fileID)
	if err != nil {
		http.Error(w, "File not found in storage", http.StatusNotFound)
		return
	}
	defer fileReader.Close()

	// Log download
	if err := h.auditLogger.LogDownload(fileID, username, ip); err != nil {
		// Log but don't fail the download
	}

	// Stream file to client
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+file.Filename+"\"")
	w.Header().Set("Content-Length", string(rune(file.Size)))

	io.Copy(w, fileReader)
}

// GetMetadata returns file metadata
func (h *FileHandler) GetMetadata(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	fileID := mux.Vars(r)["file_id"]

	if fileID == "" {
		http.Error(w, "Missing file_id", http.StatusBadRequest)
		return
	}

	// Get file metadata
	file, err := h.repo.GetFile(fileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Check access control
	canAccess, err := h.repo.CanAccessFile(fileID, username)
	if err != nil || !canAccess {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	// Get recipients
	recipients, err := h.repo.GetFileRecipients(fileID)
	if err != nil {
		http.Error(w, "Failed to fetch recipients", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"file_id":    file.FileID,
		"uploader":   file.Uploader,
		"filename":   file.Filename,
		"created_at": file.CreatedAt,
		"recipients": recipients,
		"blockchain": map[string]interface{}{
			"network":     file.BlockchainNetwork,
			"tx_hash":     file.BlockchainTxHash,
			"anchor_hash": file.AnchorHash,
			"timestamp":   file.AnchorTimestamp,
		},
	})
}

// Share adds a user to the ACL
func (h *FileHandler) Share(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	ip := middleware.GetClientIP(r)
	fileID := mux.Vars(r)["file_id"]

	if fileID == "" {
		http.Error(w, "Missing file_id", http.StatusBadRequest)
		return
	}

	var req struct {
		Username string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	// Get file - only uploader can share
	file, err := h.repo.GetFile(fileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	if file.Uploader != username {
		http.Error(w, "Only uploader can share files", http.StatusForbidden)
		return
	}

	// Verify recipient exists
	exists, err := h.repo.UserExists(req.Username)
	if err != nil || !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Add recipient to ACL
	if err := h.repo.AddFileRecipient(fileID, req.Username); err != nil {
		http.Error(w, "Failed to add recipient", http.StatusInternalServerError)
		return
	}

	// Log share event (who shared it, not who it was shared with)
	if err := h.auditLogger.LogShare(fileID, username, ip); err != nil {
		// Log but don't fail
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "User added to ACL"})
}

// Revoke removes a user from the ACL
func (h *FileHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	ip := middleware.GetClientIP(r)
	fileID := mux.Vars(r)["file_id"]

	if fileID == "" {
		http.Error(w, "Missing file_id", http.StatusBadRequest)
		return
	}

	var req struct {
		Username string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	// Get file - only uploader can revoke
	file, err := h.repo.GetFile(fileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	if file.Uploader != username {
		http.Error(w, "Only uploader can revoke access", http.StatusForbidden)
		return
	}

	// Remove recipient from ACL
	if err := h.repo.RemoveFileRecipient(fileID, req.Username); err != nil {
		http.Error(w, "Failed to remove recipient", http.StatusInternalServerError)
		return
	}

	// Log revoke event
	if err := h.auditLogger.LogRevoke(fileID, username, ip); err != nil {
		// Log but don't fail
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "User removed from ACL"})
}

// GetAudit returns audit logs for a file
func (h *FileHandler) GetAudit(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	fileID := mux.Vars(r)["file_id"]

	if fileID == "" {
		http.Error(w, "Missing file_id", http.StatusBadRequest)
		return
	}

	// Get file
	file, err := h.repo.GetFile(fileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Check access control - only uploader can view audit logs
	if file.Uploader != username {
		http.Error(w, "Only uploader can view audit logs", http.StatusForbidden)
		return
	}

	// Get audit logs
	logs, err := h.repo.GetAuditLogs(fileID)
	if err != nil {
		http.Error(w, "Failed to fetch audit logs", http.StatusInternalServerError)
		return
	}

	// Format response
	events := make([]map[string]interface{}, 0)
	for _, log := range logs {
		events = append(events, map[string]interface{}{
			"username":  log.Username,
			"action":    log.Action,
			"timestamp": log.Timestamp,
			"ip":        log.IP,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"events": events,
	})
}

// Delete removes a file and all associated data
func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	ip := middleware.GetClientIP(r)
	fileID := mux.Vars(r)["file_id"]

	if fileID == "" {
		http.Error(w, "Missing file_id", http.StatusBadRequest)
		return
	}

	// Get file metadata
	file, err := h.repo.GetFile(fileID)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Check access control - only uploader can delete
	if file.Uploader != username {
		http.Error(w, "Only uploader can delete files", http.StatusForbidden)
		return
	}

	// Log DELETE event before deleting from database
	if err := h.auditLogger.LogDelete(fileID, username, ip); err != nil {
		// Log but don't fail the delete
	}

	// Delete from storage
	if err := h.storage.DeleteFile(fileID); err != nil {
		log.Printf("Failed to delete stored file %q: %v", fileID, err)
	}

	// Delete from database (cascades to audit logs and file_recipients)
	if err := h.repo.DeleteFile(fileID); err != nil {
		http.Error(w, "Failed to delete file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
