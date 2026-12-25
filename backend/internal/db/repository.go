package db

import (
	"database/sql"
	"errors"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// User represents a user in the system
type User struct {
	Username  string
	Email     string
	Password  string
	IsRoot    bool
	CreatedAt time.Time
}

// WebAuthnCredential represents a passkey/WebAuthn credential
type WebAuthnCredential struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	CredentialID []byte    `json:"credential_id"`
	PublicKey    []byte    `json:"public_key"`
	Counter      uint32    `json:"counter"`
	Transports   string    `json:"transports"`
	CreatedAt    time.Time `json:"created_at"`
}

// PublicKey represents a user's public key
type PublicKey struct {
	Username    string
	PublicKey   string
	Fingerprint string
	CreatedAt   time.Time
}

// File represents file metadata
type File struct {
	FileID            string
	Uploader          string
	Filename          string
	CreatedAt         time.Time
	Size              int64
	PlaintextHash     string
	HashAlgorithm     string
	BlockchainNetwork string
	BlockchainTxHash  string
	AnchorHash        string
	AnchorTimestamp   time.Time
}

// FileListItem represents minimal file metadata for list endpoints
type FileListItem struct {
	FileID    string
	Uploader  string
	Filename  string
	CreatedAt time.Time
}

// FileRecipient represents ACL entry
type FileRecipient struct {
	FileID    string
	Username  string
	CreatedAt time.Time
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID        int64
	FileID    string
	Username  string
	Action    string // UPLOAD, DOWNLOAD, SHARE, REVOKE, DELETE
	Timestamp time.Time
	IP        string
}

// Group represents a user group
type Group struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// GroupMember represents a group membership
type GroupMember struct {
	GroupID   string
	Username  string
	CreatedAt time.Time
}

// User operations
func (r *Repository) CreateUser(user *User) error {
	query := "INSERT INTO users (username, email, password, is_root, created_at) VALUES (?, ?, ?, ?, ?)"
	_, err := r.db.Exec(query, user.Username, user.Email, user.Password, user.IsRoot, time.Now())
	return err
}

func (r *Repository) UpdateUserPassword(username, password string) error {
	_, err := r.db.Exec("UPDATE users SET password = ? WHERE username = ?", password, username)
	return err
}

func (r *Repository) GetUser(username string) (*User, error) {
	query := "SELECT username, email, password, is_root, created_at FROM users WHERE username = ?"
	user := &User{}
	err := r.db.QueryRow(query, username).Scan(&user.Username, &user.Email, &user.Password, &user.IsRoot, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}
	return user, err
}

func (r *Repository) UserExists(username string) (bool, error) {
	query := "SELECT 1 FROM users WHERE username = ?"
	var exists int
	err := r.db.QueryRow(query, username).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListUsers() ([]map[string]string, error) {
	query := "SELECT u.username, COALESCE(pk.fingerprint, '') as fingerprint FROM users u LEFT JOIN public_keys pk ON u.username = pk.username"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []map[string]string
	for rows.Next() {
		var username, fingerprint string
		if err := rows.Scan(&username, &fingerprint); err != nil {
			return nil, err
		}
		users = append(users, map[string]string{
			"username":               username,
			"public_key_fingerprint": fingerprint,
		})
	}
	return users, rows.Err()
}

// WebAuthn Credential operations
func (r *Repository) CreateWebAuthnCredential(cred *WebAuthnCredential) error {
	query := "INSERT INTO webauthn_credentials (id, username, credential_id, public_key, counter, transports, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)"
	_, err := r.db.Exec(query, cred.ID, cred.Username, cred.CredentialID, cred.PublicKey, cred.Counter, cred.Transports, time.Now())
	return err
}

func (r *Repository) GetWebAuthnCredentials(username string) ([]*WebAuthnCredential, error) {
	query := "SELECT id, username, credential_id, public_key, counter, transports, created_at FROM webauthn_credentials WHERE username = ?"
	rows, err := r.db.Query(query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creds []*WebAuthnCredential
	for rows.Next() {
		cred := &WebAuthnCredential{}
		if err := rows.Scan(&cred.ID, &cred.Username, &cred.CredentialID, &cred.PublicKey, &cred.Counter, &cred.Transports, &cred.CreatedAt); err != nil {
			return nil, err
		}
		creds = append(creds, cred)
	}
	return creds, rows.Err()
}

func (r *Repository) GetWebAuthnCredentialByID(credentialID []byte) (*WebAuthnCredential, error) {
	query := "SELECT id, username, credential_id, public_key, counter, transports, created_at FROM webauthn_credentials WHERE credential_id = ?"
	cred := &WebAuthnCredential{}
	err := r.db.QueryRow(query, credentialID).Scan(&cred.ID, &cred.Username, &cred.CredentialID, &cred.PublicKey, &cred.Counter, &cred.Transports, &cred.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("credential not found")
	}
	return cred, err
}

func (r *Repository) UpdateWebAuthnCredentialCounter(credentialID []byte, counter uint32) error {
	query := "UPDATE webauthn_credentials SET counter = ? WHERE credential_id = ?"
	_, err := r.db.Exec(query, counter, credentialID)
	return err
}

// PublicKey operations
func (r *Repository) StorePublicKey(pk *PublicKey) error {
	// Try to update first, if no rows affected, insert
	query := "INSERT INTO public_keys (username, public_key, fingerprint, created_at) VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE public_key = ?, fingerprint = ?"
	_, err := r.db.Exec(query, pk.Username, pk.PublicKey, pk.Fingerprint, time.Now(), pk.PublicKey, pk.Fingerprint)
	return err
}

func (r *Repository) GetPublicKey(username string) (*PublicKey, error) {
	query := "SELECT username, public_key, fingerprint, created_at FROM public_keys WHERE username = ?"
	pk := &PublicKey{}
	err := r.db.QueryRow(query, username).Scan(&pk.Username, &pk.PublicKey, &pk.Fingerprint, &pk.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("public key not found")
	}
	return pk, err
}

func (r *Repository) GetPublicKeys(usernames []string) ([]*PublicKey, error) {
	if len(usernames) == 0 {
		return nil, nil
	}

	// Build query with placeholders
	query := "SELECT username, public_key, fingerprint, created_at FROM public_keys WHERE username IN ("
	args := make([]interface{}, len(usernames))
	for i, u := range usernames {
		if i > 0 {
			query += ","
		}
		query += "?"
		args[i] = u
	}
	query += ")"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*PublicKey
	for rows.Next() {
		pk := &PublicKey{}
		if err := rows.Scan(&pk.Username, &pk.PublicKey, &pk.Fingerprint, &pk.CreatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, pk)
	}
	return keys, rows.Err()
}

// File operations
func (r *Repository) CreateFile(file *File) error {
	query := "INSERT INTO files (file_id, uploader, filename, created_at, size, plaintext_hash, hash_algorithm, blockchain_network, blockchain_tx_hash, anchor_hash, anchor_timestamp) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
	_, err := r.db.Exec(
		query,
		file.FileID,
		file.Uploader,
		file.Filename,
		time.Now(),
		file.Size,
		file.PlaintextHash,
		file.HashAlgorithm,
		file.BlockchainNetwork,
		file.BlockchainTxHash,
		file.AnchorHash,
		file.AnchorTimestamp,
	)
	return err
}

func (r *Repository) GetFile(fileID string) (*File, error) {
	query := "SELECT file_id, uploader, filename, created_at, size, plaintext_hash, hash_algorithm, blockchain_network, blockchain_tx_hash, anchor_hash, anchor_timestamp FROM files WHERE file_id = ?"
	file := &File{}
	err := r.db.QueryRow(query, fileID).Scan(
		&file.FileID,
		&file.Uploader,
		&file.Filename,
		&file.CreatedAt,
		&file.Size,
		&file.PlaintextHash,
		&file.HashAlgorithm,
		&file.BlockchainNetwork,
		&file.BlockchainTxHash,
		&file.AnchorHash,
		&file.AnchorTimestamp,
	)
	if err == sql.ErrNoRows {
		return nil, errors.New("file not found")
	}
	return file, err
}

func (r *Repository) ListFilesForUser(username string) ([]*FileListItem, error) {
	query := `
		SELECT f.file_id, f.uploader, f.filename, f.created_at
		FROM files f
		JOIN file_recipients fr ON fr.file_id = f.file_id
		WHERE fr.username = ?
		ORDER BY f.created_at DESC
	`
	rows, err := r.db.Query(query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*FileListItem
	for rows.Next() {
		item := &FileListItem{}
		if err := rows.Scan(&item.FileID, &item.Uploader, &item.Filename, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Delete file and all related data
func (r *Repository) DeleteFile(fileID string) error {
	// Delete audit logs
	query := "DELETE FROM audit_logs WHERE file_id = ?"
	if _, err := r.db.Exec(query, fileID); err != nil {
		return err
	}

	// Delete file recipients (ACL)
	query = "DELETE FROM file_recipients WHERE file_id = ?"
	if _, err := r.db.Exec(query, fileID); err != nil {
		return err
	}

	// Delete file record
	query = "DELETE FROM files WHERE file_id = ?"
	_, err := r.db.Exec(query, fileID)
	return err
}

// ACL operations
func (r *Repository) AddFileRecipient(fileID, username string) error {
	query := "INSERT INTO file_recipients (file_id, username, created_at) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE created_at = created_at"
	_, err := r.db.Exec(query, fileID, username, time.Now())
	return err
}

func (r *Repository) RemoveFileRecipient(fileID, username string) error {
	query := "DELETE FROM file_recipients WHERE file_id = ? AND username = ?"
	_, err := r.db.Exec(query, fileID, username)
	return err
}

func (r *Repository) GetFileRecipients(fileID string) ([]string, error) {
	query := "SELECT username FROM file_recipients WHERE file_id = ?"
	rows, err := r.db.Query(query, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipients []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return nil, err
		}
		recipients = append(recipients, username)
	}
	return recipients, rows.Err()
}

func (r *Repository) CanAccessFile(fileID, username string) (bool, error) {
	query := "SELECT 1 FROM file_recipients WHERE file_id = ? AND username = ?"
	var exists int
	err := r.db.QueryRow(query, fileID, username).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// Audit log operations
func (r *Repository) LogAuditEvent(event *AuditLog) error {
	query := "INSERT INTO audit_logs (file_id, username, action, timestamp, ip) VALUES (?, ?, ?, ?, ?)"
	_, err := r.db.Exec(query, event.FileID, event.Username, event.Action, event.Timestamp, event.IP)
	return err
}

func (r *Repository) GetAuditLogs(fileID string) ([]*AuditLog, error) {
	query := "SELECT id, file_id, username, action, timestamp, ip FROM audit_logs WHERE file_id = ? ORDER BY timestamp ASC"
	rows, err := r.db.Query(query, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log := &AuditLog{}
		if err := rows.Scan(&log.ID, &log.FileID, &log.Username, &log.Action, &log.Timestamp, &log.IP); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

// Group operations

// CreateGroup creates a new group
func (r *Repository) CreateGroup(group *Group) error {
	query := "INSERT INTO `groups` (id, name, created_at) VALUES (?, ?, ?)"
	_, err := r.db.Exec(query, group.ID, group.Name, time.Now())
	return err
}

// GetGroup retrieves a group by name
func (r *Repository) GetGroup(name string) (*Group, error) {
	query := "SELECT id, name, created_at FROM `groups` WHERE name = ?"
	group := &Group{}
	err := r.db.QueryRow(query, name).Scan(&group.ID, &group.Name, &group.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("group not found")
	}
	return group, err
}

// GetGroupByID retrieves a group by ID
func (r *Repository) GetGroupByID(id string) (*Group, error) {
	query := "SELECT id, name, created_at FROM `groups` WHERE id = ?"
	group := &Group{}
	err := r.db.QueryRow(query, id).Scan(&group.ID, &group.Name, &group.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("group not found")
	}
	return group, err
}

// ListGroups lists all groups
func (r *Repository) ListGroups() ([]*Group, error) {
	query := "SELECT id, name, created_at FROM `groups` ORDER BY name"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []*Group
	for rows.Next() {
		group := &Group{}
		if err := rows.Scan(&group.ID, &group.Name, &group.CreatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

// DeleteGroup deletes a group
func (r *Repository) DeleteGroup(id string) error {
	query := "DELETE FROM `groups` WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

// AddGroupMember adds a user to a group
func (r *Repository) AddGroupMember(groupID, username string) error {
	query := "INSERT INTO group_members (group_id, username, created_at) VALUES (?, ?, ?)"
	_, err := r.db.Exec(query, groupID, username, time.Now())
	return err
}

// RemoveGroupMember removes a user from a group
func (r *Repository) RemoveGroupMember(groupID, username string) error {
	query := "DELETE FROM group_members WHERE group_id = ? AND username = ?"
	_, err := r.db.Exec(query, groupID, username)
	return err
}

// GetGroupMembers retrieves all members of a group
func (r *Repository) GetGroupMembers(groupID string) ([]string, error) {
	query := "SELECT username FROM group_members WHERE group_id = ? ORDER BY username"
	rows, err := r.db.Query(query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return nil, err
		}
		members = append(members, username)
	}
	return members, rows.Err()
}

// GetGroupMembersForNames retrieves members for multiple groups
func (r *Repository) GetGroupMembersForNames(groupNames []string) ([]string, error) {
	if len(groupNames) == 0 {
		return []string{}, nil
	}

	query := "SELECT DISTINCT gm.username FROM group_members gm JOIN `groups` g ON gm.group_id = g.id WHERE g.name IN ("
	var args []interface{}
	for i, name := range groupNames {
		if i > 0 {
			query += ", "
		}
		query += "?"
		args = append(args, name)
	}
	query += ") ORDER BY gm.username"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return nil, err
		}
		members = append(members, username)
	}
	return members, rows.Err()
}

// ListAllFiles lists all files (for root user)
func (r *Repository) ListAllFiles() ([]*FileListItem, error) {
	query := "SELECT file_id, uploader, filename, created_at FROM files ORDER BY created_at DESC"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*FileListItem
	for rows.Next() {
		file := &FileListItem{}
		if err := rows.Scan(&file.FileID, &file.Uploader, &file.Filename, &file.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

// GetAllAuditLogs retrieves all audit logs (for root user)
func (r *Repository) GetAllAuditLogs() ([]*AuditLog, error) {
	query := "SELECT id, file_id, username, action, timestamp, ip FROM audit_logs ORDER BY timestamp DESC"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log := &AuditLog{}
		if err := rows.Scan(&log.ID, &log.FileID, &log.Username, &log.Action, &log.Timestamp, &log.IP); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

// StoreSessionData stores WebAuthn session data temporarily
func (r *Repository) StoreSessionData(sessionID string, data interface{}) error {
	// In production, use Redis or similar
	// For now, we'll use a simple in-memory store managed by the handler
	// This is a placeholder for proper session management
	return nil
}

// GetSessionData retrieves WebAuthn session data
func (r *Repository) GetSessionData(sessionID string) (interface{}, error) {
	// In production, use Redis or similar
	return nil, errors.New("session not found")
}
