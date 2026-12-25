package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"sudosecure/backend/internal/db"
)

type KeyHandler struct {
	repo *db.Repository
}

func NewKeyHandler(repo *db.Repository) *KeyHandler {
	return &KeyHandler{repo: repo}
}

// GetPublicKey retrieves a user's public key by username
func (h *KeyHandler) GetPublicKey(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	if username == "" {
		http.Error(w, "Missing username parameter", http.StatusBadRequest)
		return
	}

	pk, err := h.repo.GetPublicKey(username)
	if err != nil {
		http.Error(w, "Public key not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"username":    pk.Username,
		"public_key":  pk.PublicKey,
		"fingerprint": pk.Fingerprint,
	})
}

// BulkGetPublicKeys retrieves multiple public keys
func (h *KeyHandler) BulkGetPublicKeys(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Usernames []string `json:"usernames"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Usernames) == 0 {
		http.Error(w, "Usernames list is required", http.StatusBadRequest)
		return
	}

	keys, err := h.repo.GetPublicKeys(req.Usernames)
	if err != nil {
		http.Error(w, "Failed to fetch public keys", http.StatusInternalServerError)
		return
	}

	// Build response - include all requested usernames, but some may not have keys
	response := make([]map[string]string, 0)
	for _, key := range keys {
		response = append(response, map[string]string{
			"username":    key.Username,
			"public_key":  key.PublicKey,
			"fingerprint": key.Fingerprint,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"keys": response,
	})
}
