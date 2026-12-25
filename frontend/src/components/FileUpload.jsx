import { useState, useEffect } from 'react';
import { userAPI, fileAPI, groupAPI } from '../services/api';
import cryptoService from '../services/crypto.service';
import blockchainService from '../services/blockchain.service';
import storageService from '../services/storage.service';
import { MAX_FILE_SIZE } from '../config/constants';
import RecipientPicker from './RecipientPicker';
import { useAuth } from '../contexts/AuthContext';

const FileUpload = ({ onClose, onSuccess, privateKey }) => {
    const { setShowKeyUploadDialog } = useAuth();
    const [file, setFile] = useState(null);
    const [recipients, setRecipients] = useState([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [step, setStep] = useState(1);
    const [passphrase, setPassphrase] = useState('');

    const handleFileChange = (e) => {
        const selectedFile = e.target.files[0];
        if (!selectedFile) return;

        try {
            cryptoService.validateFileSize(selectedFile, MAX_FILE_SIZE);
            setFile(selectedFile);
            setError('');
        } catch (err) {
            setError(err.message);
            setFile(null);
        }
    };

    const handleUpload = async () => {
        if (!file || recipients.length === 0) {
            setError('Please select a file and at least one recipient');
            return;
        }

        if (!passphrase) {
            setError('Please enter your passphrase');
            return;
        }

        setLoading(true);
        setError('');

        try {
            if (!privateKey) {
                setShowKeyUploadDialog(true);
                setError('Private key not loaded. Please upload your key first.');
                return;
            }

            const currentUsername = storageService.getUsername();
            
            // Separate users and groups
            const userRecipients = recipients.filter(r => !r.startsWith('group:'));
            const groupNames = recipients.filter(r => r.startsWith('group:')).map(r => r.replace('group:', ''));
            
            // Resolve groups to usernames
            let resolvedUsers = [...userRecipients];
            for (const groupName of groupNames) {
                try {
                    const groupMembers = await groupAPI.getMembers(groupName);
                    resolvedUsers = [...new Set([...resolvedUsers, ...(groupMembers.members || [])])];
                } catch (err) {
                    setError(`Failed to resolve group members: ${err.message}`);
                    return;
                }
            }
            
            // Always include uploader
            const allRecipients = [...new Set([...resolvedUsers, currentUsername])];

            // Fetch public keys
            const { keys } = await userAPI.bulkGetPublicKeys(allRecipients);
            const publicKeys = keys.map(k => k.public_key);

            // Read file
            const fileData = await cryptoService.readFileAsArrayBuffer(file);

            // Compute plaintext hash (base64)
            const plaintextHash = await cryptoService.computeHash(fileData);

            // BLOCKCHAIN ANCHORING FLOW
            // Generate file ID placeholder (UUID)
            const fileIdPlaceholder = cryptoService.generateUUID();

            // Get current timestamp
            const timestamp = new Date().toISOString();

            // Convert plaintext hash to hex for blockchain anchor
            const fileDataForHashing = await cryptoService.readFileAsArrayBuffer(file);
            const anchorHash = await cryptoService.computeHashHex(fileDataForHashing);

            // Send blockchain transaction with the file hash as anchor
            let blockchainTxHash;
            try {
                blockchainTxHash = await blockchainService.sendAnchorTransaction(anchorHash);
            } catch (blockchainError) {
                setError('Blockchain transaction failed: ' + blockchainError.message);
                return;
            }

            // Encrypt and sign
            const encryptedData = await cryptoService.encryptAndSignFile(
                fileData,
                publicKeys,
                privateKey,
                passphrase
            );

            // Create blob
            const blob = new Blob([encryptedData], { type: 'application/octet-stream' });

            // Upload with blockchain metadata
            const metadata = {
                filename: file.name,
                recipients: allRecipients,
                hash_algorithm: 'SHA256',
                plaintext_hash: plaintextHash,
                blockchain_network: 'sepolia',
                blockchain_tx_hash: blockchainTxHash,
                anchor_hash: anchorHash,
                anchor_timestamp: timestamp
            };

            await fileAPI.upload(blob, metadata);
            onSuccess();
        } catch (err) {
            setError(err.message || 'Upload failed');
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="modal-overlay" onClick={onClose}>
            <div className="modal" onClick={(e) => e.stopPropagation()}>
                <h2 style={{ marginBottom: '1.5rem' }}>Upload Encrypted File</h2>

                {error && <div className="alert alert-error">{error}</div>}

                {step === 1 && (
                    <>
                        <div className="form-group">
                            <label className="form-label">Select File (Max 50MB)</label>
                            <input
                                type="file"
                                onChange={handleFileChange}
                                className="input"
                            />
                            {file && (
                                <p style={{ marginTop: '0.5rem', color: 'var(--success)', fontSize: '0.9rem' }}>
                                    Selected: {file.name} ({(file.size / (1024 * 1024)).toFixed(2)} MB)
                                </p>
                            )}
                        </div>

                        <button
                            onClick={() => setStep(2)}
                            className="btn btn-primary"
                            disabled={!file}
                            style={{ width: '100%' }}
                        >
                            Next: Select Recipients
                        </button>
                    </>
                )}

                {step === 2 && (
                    <>
                        <RecipientPicker
                            selected={recipients}
                            onChange={setRecipients}
                        />

                        <div className="form-group" style={{ marginTop: '1.5rem' }}>
                            <label className="form-label">Your Passphrase</label>
                            <input
                                type="password"
                                className="input"
                                value={passphrase}
                                onChange={(e) => setPassphrase(e.target.value)}
                                placeholder="To sign the file"
                            />
                        </div>

                        <div className="alert alert-warning" style={{ fontSize: '0.85rem' }}>
                            Only selected recipients can decrypt this file. Adding users later via sharing will only update access control, not grant cryptographic access.
                        </div>

                        <div style={{ display: 'flex', gap: '1rem', marginTop: '1rem' }}>
                            <button onClick={() => setStep(1)} className="btn btn-secondary" style={{ flex: 1 }}>
                                Back
                            </button>
                            <button
                                onClick={handleUpload}
                                className="btn btn-primary"
                                disabled={loading || recipients.length === 0}
                                style={{ flex: 1 }}
                            >
                                {loading ? 'Processing...' : 'Upload'}
                            </button>
                        </div>
                    </>
                )}

                <button
                    onClick={onClose}
                    style={{
                        position: 'absolute',
                        top: '1rem',
                        right: '1rem',
                        background: 'transparent',
                        border: 'none',
                        color: 'var(--text-secondary)',
                        cursor: 'pointer',
                        fontSize: '1.5rem'
                    }}
                >
                    ×
                </button>
            </div>
        </div>
    );
};

export default FileUpload;
