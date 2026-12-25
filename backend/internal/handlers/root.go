package handlers

import (
	"encoding/json"
	"net/http"

	"sudosecure/backend/internal/db"
	"sudosecure/backend/internal/middleware"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// RootHandler handles root-only operations
type RootHandler struct {
	repo *db.Repository
}

// NewRootHandler creates a new root handler
func NewRootHandler(repo *db.Repository) *RootHandler {
	return &RootHandler{
		repo: repo,
	}
}

// ListFiles lists all files (root only)
func (h *RootHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	files, err := h.repo.ListAllFiles()
	if err != nil {
		http.Error(w, "Failed to list files", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"files": files,
	})
}

// GetAudit returns all audit logs (root only)
func (h *RootHandler) GetAudit(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	logs, err := h.repo.GetAllAuditLogs()
	if err != nil {
		http.Error(w, "Failed to retrieve audit logs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"audit_logs": logs,
	})
}

// CreateGroup creates a new group (root only)
func (h *RootHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Group name is required", http.StatusBadRequest)
		return
	}

	// Check if group already exists
	_, err := h.repo.GetGroup(req.Name)
	if err == nil {
		// Group exists
		http.Error(w, "Group already exists", http.StatusConflict)
		return
	}

	group := &db.Group{
		ID:   uuid.New().String(),
		Name: req.Name,
	}

	if err := h.repo.CreateGroup(group); err != nil {
		http.Error(w, "Failed to create group", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"group": group,
	})
}

// ListGroups lists all groups (root only)
func (h *RootHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	groups, err := h.repo.ListGroups()
	if err != nil {
		http.Error(w, "Failed to list groups", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"groups": groups,
	})
}

// DeleteGroup deletes a group (root only)
func (h *RootHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	groupName := mux.Vars(r)["group_name"]
	if groupName == "" {
		http.Error(w, "Group name is required", http.StatusBadRequest)
		return
	}

	// Verify group exists
	group, err := h.repo.GetGroup(groupName)
	if err != nil {
		http.Error(w, "Group not found", http.StatusNotFound)
		return
	}

	if err := h.repo.DeleteGroup(group.ID); err != nil {
		http.Error(w, "Failed to delete group", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// AddGroupMember adds a user to a group (root only)
func (h *RootHandler) AddGroupMember(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	groupName := mux.Vars(r)["group_name"]
	if groupName == "" {
		http.Error(w, "Group name is required", http.StatusBadRequest)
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

	// Verify group exists
	group, err := h.repo.GetGroup(groupName)
	if err != nil {
		http.Error(w, "Group not found", http.StatusNotFound)
		return
	}

	// Verify user exists
	exists, err := h.repo.UserExists(req.Username)
	if err != nil || !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if err := h.repo.AddGroupMember(group.ID, req.Username); err != nil {
		http.Error(w, "Failed to add group member", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User added to group successfully",
	})
}

// RemoveGroupMember removes a user from a group (root only)
func (h *RootHandler) RemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	groupName := vars["group_name"]
	username := vars["username"]

	if groupName == "" || username == "" {
		http.Error(w, "Group name and username are required", http.StatusBadRequest)
		return
	}

	// Verify group exists
	group, err := h.repo.GetGroup(groupName)
	if err != nil {
		http.Error(w, "Group not found", http.StatusNotFound)
		return
	}

	if err := h.repo.RemoveGroupMember(group.ID, username); err != nil {
		http.Error(w, "Failed to remove group member", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetGroupMembers retrieves all members of a group (root only)
func (h *RootHandler) GetGroupMembers(w http.ResponseWriter, r *http.Request) {
	if !middleware.GetIsRootFromContext(r) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	groupName := mux.Vars(r)["group_name"]
	if groupName == "" {
		http.Error(w, "Group name is required", http.StatusBadRequest)
		return
	}

	// Verify group exists
	group, err := h.repo.GetGroup(groupName)
	if err != nil {
		http.Error(w, "Group not found", http.StatusNotFound)
		return
	}

	members, err := h.repo.GetGroupMembers(group.ID)
	if err != nil {
		http.Error(w, "Failed to retrieve group members", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"members": members,
	})
}
