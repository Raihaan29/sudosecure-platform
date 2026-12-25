package handlers

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"sudosecure/backend/internal/auth"
	"sudosecure/backend/internal/db"
	"sudosecure/backend/internal/middleware"

	"github.com/google/uuid"
)

type AuthHandler struct {
	repo           *db.Repository
	debug          bool
	webauthnConfig *auth.WebAuthnConfig
}

func NewAuthHandler(repo *db.Repository, debug bool) *AuthHandler {
	return &AuthHandler{
		repo:  repo,
		debug: debug,
		webauthnConfig: &auth.WebAuthnConfig{
			RPID:   "localhost",
			RPName: "SudoSecure",
			Origin: "http://localhost:3000",
		},
	}
}

// getWebAuthnConfig returns config based on request origin
func (h *AuthHandler) getWebAuthnConfig(r *http.Request) *auth.WebAuthnConfig {
	// Detect origin from request
	origin := r.Header.Get("Origin")
	if origin == "" {
		// Fallback to Host header
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		origin = scheme + "://" + r.Host
	}

	// Derive RPID from origin (remove scheme and port)
	rpid := getHostFromOrigin(origin)

	return &auth.WebAuthnConfig{
		RPID:   rpid,
		RPName: "SudoSecure",
		Origin: origin,
	}
}

// getHostFromOrigin extracts hostname from origin URL
func getHostFromOrigin(origin string) string {
	// Remove scheme (http:// or https://)
	if len(origin) > 7 && origin[:7] == "http://" {
		origin = origin[7:]
	} else if len(origin) > 8 && origin[:8] == "https://" {
		origin = origin[8:]
	}

	// Remove port if present
	if idx := len(origin) - 1; idx >= 0 {
		for i := 0; i < len(origin); i++ {
			if origin[i] == ':' {
				return origin[:i]
			}
		}
	}

	return origin
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username  string `json:"username"`
		Email     string `json:"email"`
		Password  string `json:"password"`
		PublicKey string `json:"public_key"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if h.debug {
			log.Printf("DEBUG auth/login: invalid JSON: %v", err)
		}
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Username == "" || req.Email == "" || req.Password == "" || req.PublicKey == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Check if user already exists
	exists, err := h.repo.UserExists(req.Username)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if exists {
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Create user
	user := &db.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := h.repo.CreateUser(user); err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Store public key (extract fingerprint from public key - in real implementation, parse PGP key)
	// For now, we'll use a placeholder fingerprint
	publicKey := &db.PublicKey{
		Username:    req.Username,
		PublicKey:   req.PublicKey,
		Fingerprint: "fingerprint-placeholder", // Client should provide or we extract from PGP
	}

	if err := h.repo.StorePublicKey(publicKey); err != nil {
		http.Error(w, "Failed to store public key", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
}

// Login handles user authentication
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Username == "" || req.Password == "" {
		if h.debug {
			log.Printf("DEBUG auth/login: missing fields username=%v", req.Username != "")
		}
		http.Error(w, "Missing username or password", http.StatusBadRequest)
		return
	}

	// Get user
	user, err := h.repo.GetUser(req.Username)
	if err != nil {
		if h.debug {
			log.Printf("DEBUG auth/login: user not found username=%s err=%v", req.Username, err)
		}
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Verify password
	if !auth.VerifyPassword(req.Password, user.Password) {
		if h.debug {
			log.Printf("DEBUG auth/login: password mismatch username=%s", req.Username)
		}
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if auth.NeedsPasswordRehash(user.Password) {
		hashedPassword, err := auth.HashPassword(req.Password)
		if err != nil {
			http.Error(w, "Failed to update password hash", http.StatusInternalServerError)
			return
		}
		if err := h.repo.UpdateUserPassword(req.Username, hashedPassword); err != nil {
			if h.debug {
				log.Printf("DEBUG auth/login: failed to upgrade password hash username=%s err=%v", req.Username, err)
			}
			http.Error(w, "Failed to update password hash", http.StatusInternalServerError)
			return
		}
	}

	// Generate tokens
	accessToken, err := auth.GenerateToken(req.Username, user.IsRoot)
	if err != nil {
		if h.debug {
			log.Printf("DEBUG auth/login: access token generation failed username=%s err=%v", req.Username, err)
		}
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// For now, refresh token is same as access token
	// In production, you might generate a longer-lived refresh token
	refreshToken, err := auth.GenerateToken(req.Username, user.IsRoot)
	if err != nil {
		if h.debug {
			log.Printf("DEBUG auth/login: refresh token generation failed username=%s err=%v", req.Username, err)
		}
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

// PasskeysRegisterOptions initiates passkey registration
func (h *AuthHandler) PasskeysRegisterOptions(w http.ResponseWriter, r *http.Request) {
	cfg := h.getWebAuthnConfig(r)

	username := middleware.GetUsernameFromContext(r)
	if username == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user
	user, err := h.repo.GetUser(username)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Generate challenge
	challenge, err := auth.GenerateChallenge()
	if err != nil {
		http.Error(w, "Failed to generate challenge", http.StatusInternalServerError)
		return
	}

	// Generate session ID
	sessionID, err := auth.GenerateSessionID()
	if err != nil {
		http.Error(w, "Failed to generate session", http.StatusInternalServerError)
		return
	}

	// Use stable user ID (username bytes)
	userID := []byte(user.Username)

	// Store session data
	sessionData := &auth.SessionData{
		Challenge: challenge,
		Username:  username,
		UserID:    userID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(auth.SessionTTL),
		Origin:    cfg.Origin,
		RPID:      cfg.RPID,
		Type:      "register",
	}
	auth.StoreSession(sessionID, sessionData)

	if h.debug {
		log.Printf("DEBUG passkeys/register/options: session stored with session_id=%s", sessionID)
	}

	// Build registration options
	// Exclude existing credentials to prevent duplicates
	existingCreds, err := h.repo.GetWebAuthnCredentials(username)
	if err != nil {
		http.Error(w, "Failed to retrieve credentials", http.StatusInternalServerError)
		return
	}
	exclude := make([]auth.AllowedCredential, 0, len(existingCreds))
	for _, cred := range existingCreds {
		exclude = append(exclude, auth.AllowedCredential{
			Type:       "public-key",
			ID:         base64.RawURLEncoding.EncodeToString(cred.CredentialID),
			Transports: []string{"internal", "usb", "nfc", "ble"},
		})
	}

	options := auth.RegistrationOptions{
		Challenge: base64.RawURLEncoding.EncodeToString(challenge),
		RP: auth.RPEntity{
			ID:   cfg.RPID,
			Name: cfg.RPName,
		},
		User: auth.UserEntity{
			ID:          base64.RawURLEncoding.EncodeToString(userID),
			Name:        username,
			DisplayName: user.Email,
		},
		PubKeyCredParams: []auth.PublicKeyCredentialParameter{
			{Type: "public-key", Alg: -7},
			{Type: "public-key", Alg: -257},
		},
		Timeout:     60000,
		Attestation: "none",
		AuthenticatorSelection: &auth.AuthenticatorSelection{
			UserVerification: "preferred",
		},
		ExcludeCredentials: exclude,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"options":    options,
		"session_id": sessionID,
	})
}

// PasskeysRegisterVerify completes passkey registration
func (h *AuthHandler) PasskeysRegisterVerify(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	if username == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		SessionID           string                    `json:"session_id"`
		Credential          auth.RegistrationResponse `json:"credential"`
		AttestationResponse auth.RegistrationResponse `json:"attestation_response"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if h.debug {
			log.Printf("DEBUG passkeys/register/verify: failed to decode request: %v", err)
		}
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if h.debug {
		log.Printf("DEBUG passkeys/register/verify: decoded request session_id=%s, credential.ID=%s, attestation_response.ID=%s",
			req.SessionID, req.Credential.ID, req.AttestationResponse.ID)
	}

	// Use attestation_response if credential is not provided
	credential := req.Credential
	if credential.ID == "" {
		credential = req.AttestationResponse
	}

	if credential.ID == "" {
		http.Error(w, "Missing credential or attestation_response", http.StatusBadRequest)
		return
	}

	// Retrieve session data
	if h.debug {
		log.Printf("DEBUG passkeys/register/verify: session_id=%s", req.SessionID)
		log.Printf("DEBUG passkeys/register/verify: sessions in store: %v", auth.DebugSessionStore())
	}
	session, ok := auth.GetSession(req.SessionID)
	if !ok {
		if h.debug {
			log.Printf("DEBUG passkeys/register/verify: session not found for session_id=%s", req.SessionID)
		}
		http.Error(w, "Invalid or expired session", http.StatusBadRequest)
		return
	}

	// Verify session type and username matches
	if session.Type != "register" {
		http.Error(w, "Invalid session type", http.StatusBadRequest)
		return
	}
	if session.Username != username {
		http.Error(w, "Username mismatch", http.StatusForbidden)
		return
	}

	// Validate client data JSON with origin verification
	if err := auth.ValidateClientDataJSON(credential.Response.ClientDataJSON, session.Challenge, session.Origin, "webauthn.create"); err != nil {
		if h.debug {
			log.Printf("DEBUG passkeys/register/verify: client data validation failed: %v", err)
		}
		http.Error(w, "Invalid client data: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Decode credential ID (base64url without padding from browser)
	rawID := credential.RawID
	if rawID == "" {
		rawID = credential.ID
	}
	credentialID, err := auth.DecodeBase64URL(rawID)
	if err != nil {
		if h.debug {
			log.Printf("DEBUG passkeys/register/verify: failed to decode credential ID: %v", err)
		}
		http.Error(w, "Invalid credential ID", http.StatusBadRequest)
		return
	}

	// Decode attestation object (opaque blob)
	attestationObject, err := auth.DecodeBase64URL(credential.Response.AttestationObject)
	if err != nil {
		http.Error(w, "Invalid attestation object", http.StatusBadRequest)
		return
	}

	// Reject duplicate credential IDs
	if _, err := h.repo.GetWebAuthnCredentialByID(credentialID); err == nil {
		http.Error(w, "Credential already registered", http.StatusConflict)
		return
	} else if err.Error() != "credential not found" {
		http.Error(w, "Failed to check credential", http.StatusInternalServerError)
		return
	}

	// Store credential in database
	credentialID_ := uuid.New().String()
	transports := ""
	if len(credential.Transports) > 0 {
		transports = strings.Join(credential.Transports, ",")
	}

	webauthnCred := &db.WebAuthnCredential{
		ID:           credentialID_,
		Username:     username,
		CredentialID: credentialID,
		PublicKey:    attestationObject, // Store attestation object as opaque bytes
		Counter:      0,
		Transports:   transports,
	}

	if err := h.repo.CreateWebAuthnCredential(webauthnCred); err != nil {
		http.Error(w, "Failed to store credential", http.StatusInternalServerError)
		return
	}

	// Clean up session
	auth.DeleteSession(req.SessionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Passkey registered successfully",
	})
}

// PasskeysLoginOptions initiates passkey login
func (h *AuthHandler) PasskeysLoginOptions(w http.ResponseWriter, r *http.Request) {
	cfg := h.getWebAuthnConfig(r)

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

	// Verify user exists
	exists, err := h.repo.UserExists(req.Username)
	if err != nil || !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Get user's credentials
	credentials, err := h.repo.GetWebAuthnCredentials(req.Username)
	if err != nil {
		http.Error(w, "Failed to retrieve credentials", http.StatusInternalServerError)
		return
	}

	if len(credentials) == 0 {
		http.Error(w, "No passkeys registered for this user", http.StatusBadRequest)
		return
	}

	// Generate challenge
	challenge, err := auth.GenerateChallenge()
	if err != nil {
		http.Error(w, "Failed to generate challenge", http.StatusInternalServerError)
		return
	}

	// Generate session ID
	sessionID, err := auth.GenerateSessionID()
	if err != nil {
		http.Error(w, "Failed to generate session", http.StatusInternalServerError)
		return
	}

	// Store session data
	sessionData := &auth.SessionData{
		Challenge: challenge,
		Username:  req.Username,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(auth.SessionTTL),
		Origin:    cfg.Origin,
		RPID:      cfg.RPID,
		Type:      "login",
	}
	auth.StoreSession(sessionID, sessionData)

	// Build allowed credentials
	allowedCredentials := make([]auth.AllowedCredential, 0, len(credentials))
	for _, cred := range credentials {
		allowedCredentials = append(allowedCredentials, auth.AllowedCredential{
			Type:       "public-key",
			ID:         base64.RawURLEncoding.EncodeToString(cred.CredentialID),
			Transports: []string{"internal", "usb", "nfc", "ble"},
		})
	}

	// Build authentication options
	options := auth.AuthenticationOptions{
		Challenge:          base64.RawURLEncoding.EncodeToString(challenge),
		Timeout:            60000,
		RPID:               cfg.RPID,
		AllowedCredentials: allowedCredentials,
		UserVerification:   "preferred",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"options":    options,
		"session_id": sessionID,
	})
}

// PasskeysLoginVerify completes passkey login
func (h *AuthHandler) PasskeysLoginVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID         string                      `json:"session_id"`
		Credential        auth.AuthenticationResponse `json:"credential"`
		AssertionResponse auth.AuthenticationResponse `json:"assertion_response"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Use assertion_response if credential is not provided
	credential := req.Credential
	if credential.ID == "" {
		credential = req.AssertionResponse
	}

	if credential.ID == "" {
		http.Error(w, "Missing credential or assertion_response", http.StatusBadRequest)
		return
	}

	// Retrieve session data
	session, ok := auth.GetSession(req.SessionID)
	if !ok {
		http.Error(w, "Invalid or expired session", http.StatusBadRequest)
		return
	}

	if session.Type != "login" {
		http.Error(w, "Invalid session type", http.StatusBadRequest)
		return
	}

	// Decode credential ID (base64url without padding from browser)
	rawID := credential.RawID
	if rawID == "" {
		rawID = credential.ID
	}
	credentialID, err := auth.DecodeBase64URL(rawID)
	if err != nil {
		if h.debug {
			log.Printf("DEBUG passkeys/authenticate/verify: failed to decode credential ID: %v", err)
		}
		http.Error(w, "Invalid credential ID", http.StatusBadRequest)
		return
	}

	// Get credential from database
	storedCred, err := h.repo.GetWebAuthnCredentialByID(credentialID)
	if err != nil {
		http.Error(w, "Credential not found", http.StatusUnauthorized)
		return
	}

	// Verify username matches session
	if storedCred.Username != session.Username {
		http.Error(w, "Username mismatch", http.StatusUnauthorized)
		return
	}

	// Validate client data JSON with origin verification
	if err := auth.ValidateClientDataJSON(credential.Response.ClientDataJSON, session.Challenge, session.Origin, "webauthn.get"); err != nil {
		if h.debug {
			log.Printf("DEBUG passkeys/login/verify: client data validation failed: %v", err)
		}
		http.Error(w, "Invalid client data: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Best-effort counter extraction (no signature verification)
	if credential.Response.AuthenticatorData != "" {
		if counter, err := auth.ExtractAuthenticatorCounter(credential.Response.AuthenticatorData); err == nil {
			if counter > storedCred.Counter {
				if err := h.repo.UpdateWebAuthnCredentialCounter(credentialID, counter); err != nil {
					http.Error(w, "Failed to update credential counter", http.StatusInternalServerError)
					return
				}
			}
		}
	}

	// Clean up session
	auth.DeleteSession(req.SessionID)

	// Generate JWT token
	storedUser, err := h.repo.GetUser(storedCred.Username)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	accessToken, err := auth.GenerateToken(storedCred.Username, storedUser.IsRoot)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"access_token": accessToken,
	})
}

// AuthMe returns the authenticated user info
func (h *AuthHandler) AuthMe(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsernameFromContext(r)
	if username == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.repo.GetUser(username)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"username": user.Username,
		"email":    user.Email})
}
