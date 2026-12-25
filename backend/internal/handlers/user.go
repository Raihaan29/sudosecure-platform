package handlers

import (
	"encoding/json"
	"net/http"

	"sudosecure/backend/internal/db"
)

type UserHandler struct {
	repo *db.Repository
}

func NewUserHandler(repo *db.Repository) *UserHandler {
	return &UserHandler{repo: repo}
}

// ListUsers returns list of users for sharing (without public keys)
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.ListUsers()
	if err != nil {
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"users": users,
	})
}
