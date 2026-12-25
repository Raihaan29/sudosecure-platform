package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// WebAuthnConfig holds WebAuthn configuration
type WebAuthnConfig struct {
	RPID   string // Relying Party ID (domain)
	RPName string // Relying Party Name
	Origin string // Origin URL
}

// SessionStore temporarily stores WebAuthn challenge data
// In production, use Redis or similar persistent store
var sessionStore = struct {
	sync.RWMutex
	data map[string]*SessionData
}{
	data: make(map[string]*SessionData),
}

// SessionTTL defines how long a WebAuthn session is valid
const SessionTTL = 5 * time.Minute

// StoreSession saves session data for a challenge
func StoreSession(sessionID string, data *SessionData) {
	sessionStore.Lock()
	defer sessionStore.Unlock()
	sessionStore.data[sessionID] = data
}

// GetSession retrieves session data
func GetSession(sessionID string) (*SessionData, bool) {
	sessionStore.RLock()
	data, ok := sessionStore.data[sessionID]
	sessionStore.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(data.ExpiresAt) {
		DeleteSession(sessionID)
		return nil, false
	}
	return data, true
}

// DeleteSession removes session data
func DeleteSession(sessionID string) {
	sessionStore.Lock()
	defer sessionStore.Unlock()
	delete(sessionStore.data, sessionID)
}

// DebugSessionStore returns all session IDs currently in store (for debugging only)
func DebugSessionStore() []string {
	sessionStore.RLock()
	defer sessionStore.RUnlock()
	ids := make([]string, 0, len(sessionStore.data))
	for id := range sessionStore.data {
		ids = append(ids, id)
	}
	return ids
}

// GenerateChallenge creates a random challenge for WebAuthn
func GenerateChallenge() ([]byte, error) {
	challenge := make([]byte, 32)
	_, err := rand.Read(challenge)
	return challenge, err
}

// GenerateSessionID creates a random session ID
func GenerateSessionID() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// RegistrationOptions holds options for credential registration
type RegistrationOptions struct {
	Challenge              string                         `json:"challenge"`
	RP                     RPEntity                       `json:"rp"`
	User                   UserEntity                     `json:"user"`
	PubKeyCredParams       []PublicKeyCredentialParameter `json:"pubKeyCredParams"`
	Timeout                int                            `json:"timeout"`
	Attestation            string                         `json:"attestation"`
	AuthenticatorSelection *AuthenticatorSelection        `json:"authenticatorSelection,omitempty"`
	ExcludeCredentials     []AllowedCredential            `json:"excludeCredentials,omitempty"`
}

// AuthenticationOptions holds options for credential authentication
type AuthenticationOptions struct {
	Challenge          string              `json:"challenge"`
	Timeout            int                 `json:"timeout"`
	RPID               string              `json:"rpId"`
	AllowedCredentials []AllowedCredential `json:"allowCredentials,omitempty"`
	UserVerification   string              `json:"userVerification"`
}

// AllowedCredential represents a credential for authentication
type AllowedCredential struct {
	Type       string   `json:"type"`
	ID         string   `json:"id"`
	Transports []string `json:"transports"`
}

type PublicKeyCredentialParameter struct {
	Type string `json:"type"`
	Alg  int    `json:"alg"`
}

type RPEntity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type UserEntity struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
}

type AuthenticatorSelection struct {
	UserVerification string `json:"userVerification,omitempty"`
}

// RegistrationResponse holds client-provided registration response
type RegistrationResponse struct {
	ID         string   `json:"id"`
	RawID      string   `json:"rawId"`
	Transports []string `json:"transports,omitempty"`
	Response   struct {
		ClientDataJSON    string `json:"clientDataJSON"`
		AttestationObject string `json:"attestationObject"`
	} `json:"response"`
	Type string `json:"type"`
}

// AuthenticationResponse holds client-provided authentication response
type AuthenticationResponse struct {
	ID       string `json:"id"`
	RawID    string `json:"rawId"`
	Response struct {
		ClientDataJSON    string `json:"clientDataJSON"`
		AuthenticatorData string `json:"authenticatorData"`
		Signature         string `json:"signature"`
		UserHandle        string `json:"userHandle"`
	} `json:"response"`
	Type string `json:"type"`
}

// SessionData holds temporary session information during WebAuthn flow
type SessionData struct {
	Challenge             []byte
	Username              string
	UserID                []byte
	CreatedAt             time.Time
	ExpiresAt             time.Time
	Origin                string
	RPID                  string
	Type                  string
	RegistrationOptions   *RegistrationOptions
	AuthenticationOptions *AuthenticationOptions
}

// MarshalSessionData converts SessionData to JSON
func MarshalSessionData(data *SessionData) ([]byte, error) {
	return json.Marshal(data)
}

// UnmarshalSessionData converts JSON to SessionData
func UnmarshalSessionData(data []byte) (*SessionData, error) {
	var session SessionData
	err := json.Unmarshal(data, &session)
	return &session, err
}

// ValidateClientDataJSON verifies the client data JSON structure and challenge
func ValidateClientDataJSON(clientDataJSON string, expectedChallenge []byte, expectedOrigin string, expectedType string) error {
	// Decode base64url-encoded client data with padding handling
	clientDataBytes, err := DecodeBase64URL(clientDataJSON)
	if err != nil {
		return fmt.Errorf("invalid client data JSON encoding: %w", err)
	}

	// Parse client data
	var clientData struct {
		Type        string `json:"type"`
		Challenge   string `json:"challenge"`
		Origin      string `json:"origin"`
		CrossOrigin bool   `json:"crossOrigin"`
	}

	if err := json.Unmarshal(clientDataBytes, &clientData); err != nil {
		return fmt.Errorf("invalid client data JSON: %w", err)
	}

	// Validate type
	if expectedType != "" {
		if clientData.Type != expectedType {
			return errors.New("invalid client data type")
		}
	} else if clientData.Type != "webauthn.create" && clientData.Type != "webauthn.get" {
		return errors.New("invalid client data type")
	}

	// Decode and validate challenge with padding handling
	decodedChallenge, err := DecodeBase64URL(clientData.Challenge)
	if err != nil {
		return fmt.Errorf("invalid challenge encoding: %w", err)
	}

	// Verify challenge matches (compare byte slices directly)
	if !bytesEqual(decodedChallenge, expectedChallenge) {
		return fmt.Errorf("challenge mismatch: expected %s, got %s",
			base64.URLEncoding.EncodeToString(expectedChallenge),
			base64.URLEncoding.EncodeToString(decodedChallenge))
	}

	// Validate origin (skip if expectedOrigin is empty)
	if expectedOrigin != "" && clientData.Origin != expectedOrigin {
		return fmt.Errorf("origin mismatch: expected %s, got %s", expectedOrigin, clientData.Origin)
	}

	return nil
}

// bytesEqual compares two byte slices for equality
func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// DecodeBase64URL decodes base64url-encoded data, handling missing padding
func DecodeBase64URL(s string) ([]byte, error) {
	// Add padding if needed
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}

	// Try URL encoding first
	data, err := base64.URLEncoding.DecodeString(s)
	if err == nil {
		return data, nil
	}

	// Try standard base64 encoding
	return base64.StdEncoding.DecodeString(s)
}

// ExtractAuthenticatorCounter returns the sign counter if present
func ExtractAuthenticatorCounter(authenticatorDataB64 string) (uint32, error) {
	// Decode authenticator data with padding handling
	authenticatorData, err := DecodeBase64URL(authenticatorDataB64)
	if err != nil {
		return 0, fmt.Errorf("invalid authenticator data encoding: %w", err)
	}

	// Minimum length check (rpIdHash 32 + flags 1 + counter 4 = 37 bytes minimum)
	if len(authenticatorData) < 37 {
		return 0, errors.New("authenticator data too short")
	}

	// Extract counter (bytes 33-37, big-endian)
	counter := uint32(authenticatorData[33])<<24 | uint32(authenticatorData[34])<<16 |
		uint32(authenticatorData[35])<<8 | uint32(authenticatorData[36])

	return counter, nil
}

// ComputeClientDataHash computes SHA256 hash of client data
func ComputeClientDataHash(clientDataJSON string) ([]byte, error) {
	// Decode client data with padding handling
	clientDataBytes, err := DecodeBase64URL(clientDataJSON)
	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256(clientDataBytes)
	return hash[:], nil
}
