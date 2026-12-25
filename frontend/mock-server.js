import express from 'express';
import cors from 'cors';
import multer from 'multer';
import { randomUUID } from 'crypto';

const app = express();
const upload = multer({ storage: multer.memoryStorage() });

app.use(cors());
app.use(express.json());

app.get('/health', (_req, res) => {
    res.sendStatus(200);
});

// In-memory storage
const users = new Map();
const files = new Map();
const auditLogs = new Map();
const passkeySessions = new Map();
const userPasskeys = new Map();

// Helper to generate JWT (mock)
const generateToken = (username) => {
    return Buffer.from(JSON.stringify({ username, exp: Date.now() + 86400000 })).toString('base64');
};

// Auth middleware
const authenticate = (req, res, next) => {
    const auth = req.headers.authorization;
    if (!auth || !auth.startsWith('Bearer ')) {
        return res.status(401).json({ error: 'Unauthorized' });
    }
    try {
        const token = auth.substring(7);
        const decoded = JSON.parse(Buffer.from(token, 'base64').toString());
        req.user = decoded.username;
        next();
    } catch {
        res.status(401).json({ error: 'Invalid token' });
    }
};

// Register
app.post('/api/auth/register', (req, res) => {
    const { username, email, password, public_key } = req.body;

    if (users.has(username)) {
        return res.status(400).json({ error: 'Username already exists' });
    }

    users.set(username, {
        username,
        email,
        password, // In production, hash this!
        public_key,
        public_key_fingerprint: public_key.substring(0, 40)
    });

    res.status(201).json({ message: 'User registered successfully' });
});

// Login
app.post('/api/auth/login', (req, res) => {
    const { username, password } = req.body;

    const user = users.get(username);
    if (!user || user.password !== password) {
        return res.status(401).json({ error: 'Invalid credentials' });
    }

    const access_token = generateToken(username);
    const refresh_token = generateToken(username);

    res.json({ access_token, refresh_token });
});

// Passkey Registration Options
app.post('/api/auth/passkeys/register/options', authenticate, (req, res) => {
    const username = req.user;
    const user = users.get(username);

    if (!user) {
        return res.status(404).json({ error: 'User not found' });
    }

    // Generate session
    const sessionId = randomUUID();
    const challenge = Buffer.from(randomUUID()).toString('base64')
        .replace(/\+/g, '-')
        .replace(/\//g, '_')
        .replace(/=+$/, '');

    const userId = Buffer.from(username).toString('base64')
        .replace(/\+/g, '-')
        .replace(/\//g, '_')
        .replace(/=+$/, '');

    passkeySessions.set(sessionId, {
        username,
        challenge,
        timestamp: Date.now()
    });

    res.json({
        session_id: sessionId,
        options: {
            challenge,
            userID: userId,
            username: user.username,
            displayName: user.username,
            rpName: 'SudoSecure',
            rp: 'localhost',
            timeout: 60000,
            attestationType: 'none',
            pubKeyCredParams: [
                { type: 'public-key', alg: -7 },  // ES256
                { type: 'public-key', alg: -257 }  // RS256
            ],
            authenticatorSelection: {
                userVerification: 'preferred',
                residentKey: 'required'
            }
        }
    });
});

// Passkey Registration Verify
app.post('/api/auth/passkeys/register/verify', authenticate, (req, res) => {
    const { session_id, attestation_response } = req.body;
    const username = req.user;

    const session = passkeySessions.get(session_id);
    if (!session || session.username !== username) {
        return res.status(400).json({ error: 'Invalid session' });
    }

    // Clean up old sessions (older than 5 minutes)
    const fiveMinutesAgo = Date.now() - 5 * 60 * 1000;
    for (const [sid, sess] of passkeySessions.entries()) {
        if (sess.timestamp < fiveMinutesAgo) {
            passkeySessions.delete(sid);
        }
    }

    // Mock verification - in production, verify the attestation properly
    if (!attestation_response || !attestation_response.response || !attestation_response.response.attestationObject) {
        return res.status(400).json({ error: 'Invalid attestation object' });
    }

    // Store passkey credential
    if (!userPasskeys.has(username)) {
        userPasskeys.set(username, []);
    }

    userPasskeys.get(username).push({
        credentialId: attestation_response.id,
        publicKey: attestation_response.response.attestationObject,
        createdAt: new Date().toISOString()
    });

    // Clean up session
    passkeySessions.delete(session_id);

    res.json({ message: 'Passkey registered successfully' });
});

// Passkey Login Options
app.post('/api/auth/passkeys/login/options', (req, res) => {
    const { username } = req.body;

    if (!users.has(username)) {
        return res.status(404).json({ error: 'User not found' });
    }

    const sessionId = randomUUID();
    const challenge = Buffer.from(randomUUID()).toString('base64')
        .replace(/\+/g, '-')
        .replace(/\//g, '_')
        .replace(/=+$/, '');

    passkeySessions.set(sessionId, {
        username,
        challenge,
        timestamp: Date.now()
    });

    const allowCredentials = (userPasskeys.get(username) || []).map(pk => ({
        type: 'public-key',
        id: pk.credentialId,
        transports: ['internal', 'hybrid']
    }));

    res.json({
        session_id: sessionId,
        challenge,
        timeout: 60000,
        userVerification: 'preferred',
        allowCredentials
    });
});

// Passkey Login Verify
app.post('/api/auth/passkeys/login/verify', (req, res) => {
    const { session_id, assertion_response } = req.body;

    const session = passkeySessions.get(session_id);
    if (!session) {
        return res.status(400).json({ error: 'Invalid session' });
    }

    const username = session.username;

    // Mock verification - in production, verify the assertion properly
    if (!assertion_response || !assertion_response.response) {
        return res.status(400).json({ error: 'Invalid assertion' });
    }

    // Clean up session
    passkeySessions.delete(session_id);

    const access_token = generateToken(username);
    const refresh_token = generateToken(username);

    res.json({
        access_token,
        refresh_token,
        username
    });
});

// List users
app.get('/api/users', authenticate, (req, res) => {
    const userList = Array.from(users.values()).map(u => ({
        username: u.username,
        public_key_fingerprint: u.public_key_fingerprint
    }));

    res.json({ users: userList });
});

// Get public key
app.get('/api/keys/:username', authenticate, (req, res) => {
    const user = users.get(req.params.username);
    if (!user) {
        return res.status(404).json({ error: 'User not found' });
    }

    res.json({
        username: user.username,
        public_key: user.public_key,
        fingerprint: user.public_key_fingerprint
    });
});

// Bulk get public keys
app.post('/api/keys/bulk', authenticate, (req, res) => {
    const { usernames } = req.body;

    const keys = usernames.map(username => {
        const user = users.get(username);
        return user ? {
            username: user.username,
            public_key: user.public_key,
            fingerprint: user.public_key_fingerprint
        } : null;
    }).filter(Boolean);

    res.json({ keys });
});

// Upload file
app.post('/api/files/upload', authenticate, upload.single('encrypted_file'), (req, res) => {
    const file_id = randomUUID();
    const metadata = JSON.parse(req.body.metadata);

    files.set(file_id, {
        file_id,
        uploader: req.user,
        filename: metadata.filename,
        recipients: metadata.recipients,
        hash_algorithm: metadata.hash_algorithm,
        plaintext_hash: metadata.plaintext_hash,
        encrypted_data: req.file.buffer,
        created_at: new Date().toISOString()
    });

    // Add audit log
    if (!auditLogs.has(file_id)) {
        auditLogs.set(file_id, []);
    }
    auditLogs.get(file_id).push({
        username: req.user,
        action: 'UPLOAD',
        timestamp: new Date().toISOString(),
        ip: req.ip
    });

    res.json({ file_id });
});

// Download file
app.get('/api/files/:file_id/download', authenticate, (req, res) => {
    const file = files.get(req.params.file_id);
    if (!file) {
        return res.status(404).json({ error: 'File not found' });
    }

    if (!file.recipients.includes(req.user)) {
        return res.status(403).json({ error: 'Access denied' });
    }

    // Add audit log
    auditLogs.get(req.params.file_id).push({
        username: req.user,
        action: 'DOWNLOAD',
        timestamp: new Date().toISOString(),
        ip: req.ip
    });

    res.set('Content-Type', 'application/octet-stream');
    res.send(file.encrypted_data);
});

// Get file metadata
app.get('/api/files/:file_id/metadata', authenticate, (req, res) => {
    const file = files.get(req.params.file_id);
    if (!file) {
        return res.status(404).json({ error: 'File not found' });
    }

    if (!file.recipients.includes(req.user)) {
        return res.status(403).json({ error: 'Access denied' });
    }

    res.json({
        file_id: file.file_id,
        uploader: file.uploader,
        filename: file.filename,
        created_at: file.created_at,
        recipients: file.recipients
    });
});

// List user's files
app.get('/api/files', authenticate, (req, res) => {
    const userFiles = Array.from(files.values())
        .filter(f => f.recipients.includes(req.user))
        .map(f => ({
            file_id: f.file_id,
            uploader: f.uploader,
            filename: f.filename,
            created_at: f.created_at,
            recipients: f.recipients
        }));

    res.json({ files: userFiles });
});

// Share file
app.post('/api/files/:file_id/share', authenticate, (req, res) => {
    const file = files.get(req.params.file_id);
    if (!file) {
        return res.status(404).json({ error: 'File not found' });
    }

    if (file.uploader !== req.user) {
        return res.status(403).json({ error: 'Only uploader can share' });
    }

    const { username } = req.body;
    if (!file.recipients.includes(username)) {
        file.recipients.push(username);
    }

    // Add audit log
    auditLogs.get(req.params.file_id).push({
        username: req.user,
        action: 'SHARE',
        timestamp: new Date().toISOString(),
        ip: req.ip
    });

    res.json({ message: 'User added to ACL' });
});

// Revoke access
app.post('/api/files/:file_id/revoke', authenticate, (req, res) => {
    const file = files.get(req.params.file_id);
    if (!file) {
        return res.status(404).json({ error: 'File not found' });
    }

    if (file.uploader !== req.user) {
        return res.status(403).json({ error: 'Only uploader can revoke' });
    }

    const { username } = req.body;
    file.recipients = file.recipients.filter(u => u !== username);

    // Add audit log
    auditLogs.get(req.params.file_id).push({
        username: req.user,
        action: 'REVOKE',
        timestamp: new Date().toISOString(),
        ip: req.ip
    });

    res.json({ message: 'Access revoked' });
});

// Get audit log
app.get('/api/files/:file_id/audit', authenticate, (req, res) => {
    const file = files.get(req.params.file_id);
    if (!file) {
        return res.status(404).json({ error: 'File not found' });
    }

    if (file.uploader !== req.user) {
        return res.status(403).json({ error: 'Only uploader can view audit log' });
    }

    const events = auditLogs.get(req.params.file_id) || [];
    res.json({ events });
});

// Delete file
app.delete('/api/files/:file_id/delete', authenticate, (req, res) => {
    const file = files.get(req.params.file_id);
    if (!file) {
        return res.status(404).json({ error: 'File not found' });
    }

    if (file.uploader !== req.user) {
        return res.status(403).json({ error: 'Only uploader can delete' });
    }

    files.delete(req.params.file_id);
    auditLogs.delete(req.params.file_id);

    res.status(204).send();
});

// Groups storage
const groups = new Map();

// List groups
app.get('/api/groups', authenticate, (req, res) => {
    const groupList = Array.from(groups.values()).map(g => ({
        name: g.name
    }));
    res.json({ groups: groupList });
});

// Create group
app.post('/api/groups', authenticate, (req, res) => {
    const { name, description } = req.body;

    if (groups.has(name)) {
        return res.status(400).json({ error: 'Group already exists' });
    }

    groups.set(name, {
        name,
        description: description || '',
        members: []
    });

    res.json({ message: 'Group created' });
});

// Delete group
app.delete('/api/groups/:group_name', authenticate, (req, res) => {
    if (!groups.has(req.params.group_name)) {
        return res.status(404).json({ error: 'Group not found' });
    }

    groups.delete(req.params.group_name);
    res.json({ message: 'Group deleted' });
});

// Get group members
app.get('/api/groups/:group_name/members', authenticate, (req, res) => {
    const group = groups.get(req.params.group_name);
    if (!group) {
        return res.status(404).json({ error: 'Group not found' });
    }

    res.json({ members: group.members });
});

// Add member to group
app.post('/api/groups/:group_name/members', authenticate, (req, res) => {
    const group = groups.get(req.params.group_name);
    if (!group) {
        return res.status(404).json({ error: 'Group not found' });
    }

    const { username } = req.body;
    if (!users.has(username)) {
        return res.status(404).json({ error: 'User not found' });
    }

    if (!group.members.includes(username)) {
        group.members.push(username);
    }

    res.json({ message: 'Member added' });
});

// Remove member from group
app.delete('/api/groups/:group_name/members/:username', authenticate, (req, res) => {
    const group = groups.get(req.params.group_name);
    if (!group) {
        return res.status(404).json({ error: 'Group not found' });
    }

    group.members = group.members.filter(u => u !== req.params.username);
    res.json({ message: 'Member removed' });
});

const PORT = 3001;
app.listen(PORT, () => {
    console.log(`Mock backend running on http://localhost:${PORT}`);
    console.log('Available endpoints:');
    console.log('  POST /api/auth/register');
    console.log('  POST /api/auth/login');
    console.log('  POST /api/auth/passkeys/register/options');
    console.log('  POST /api/auth/passkeys/register/verify');
    console.log('  POST /api/auth/passkeys/login/options');
    console.log('  POST /api/auth/passkeys/login/verify');
    console.log('  GET  /api/users');
    console.log('  GET  /api/files');
    console.log('  POST /api/files/upload');
    console.log('  GET  /api/files/:id/download');
});
