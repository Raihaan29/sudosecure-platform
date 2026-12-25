import { useState, useEffect } from 'react';
import { fileAPI, userAPI } from '../services/api';
import blockchainService from '../services/blockchain.service';
import cryptoService from '../services/crypto.service';
import storageService from '../services/storage.service';
import { useAuth } from '../contexts/AuthContext';

const FileDetails = ({ file, onClose, onDelete, isUploader }) => {
    const { privateKey } = useAuth();
    const [metadata, setMetadata] = useState(null);
    const [auditLog, setAuditLog] = useState([]);
    const [activeTab, setActiveTab] = useState('info');
    const [loading, setLoading] = useState(true);
    const [shareUsername, setShareUsername] = useState('');
    const [deleting, setDeleting] = useState(false);
    const [verifying, setVerifying] = useState(false);
    const [verificationResult, setVerificationResult] = useState(null);

    useEffect(() => {
        loadData();
    }, [file.file_id]);

    const loadData = async () => {
        try {
            const meta = await fileAPI.getMetadata(file.file_id);
            setMetadata(meta);
            
            // Load audit log separately so it doesn't block metadata
            try {
                const audit = await fileAPI.getAuditLog(file.file_id);
                setAuditLog(audit.events || []);
            } catch (auditError) {
                console.error('Failed to load audit log:', auditError);
                setAuditLog([]);
            }
        } catch (error) {
            console.error('Failed to load file metadata:', error);
        } finally {
            setLoading(false);
        }
    };

    const handleShare = async () => {
        if (!shareUsername) return;

        try {
            await fileAPI.share(file.file_id, shareUsername);
            alert('User added to access control list. Note: They can only decrypt if they were included during encryption.');
            setShareUsername('');
            loadData();
        } catch (error) {
            alert('Share failed: ' + error.message);
        }
    };

    const handleRevoke = async (username) => {
        if (!confirm(`Revoke access for ${username}?`)) return;

        try {
            await fileAPI.revoke(file.file_id, username);
            loadData();
        } catch (error) {
            alert('Revoke failed: ' + error.message);
        }
    };

    const handleDelete = async () => {
        setDeleting(true);
        try {
            await onDelete(file.file_id);
        } finally {
            setDeleting(false);
        }
    };

    const handleVerifyBlockchain = async () => {
        setVerifying(true);
        setVerificationResult(null);

        try {
            // Get private key from AuthContext
            if (!privateKey) {
                alert('Private key not available. Please upload your key first.');
                setVerifying(false);
                return;
            }

            const passphrase = prompt('Enter your passphrase to decrypt the file:');
            if (!passphrase) {
                setVerifying(false);
                return;
            }

            // Download and decrypt the file
            const encryptedData = await fileAPI.download(file.file_id);
            const encryptedArray = new Uint8Array(encryptedData);

            // Get uploader's public key for verification
            const uploaderKeyData = await userAPI.getPublicKey(metadata.uploader);
            const uploaderPublicKey = uploaderKeyData.public_key;

            // Decrypt the file
            const decryptedData = await cryptoService.decryptAndVerifyFile(
                encryptedArray,
                privateKey,
                passphrase,
                uploaderPublicKey
            );

            // Compute plaintext hash (base64 for consistency with stored hash)
            const plaintextHash = await cryptoService.computeHash(decryptedData);

            // Compute plaintext hash as hex for blockchain comparison
            const plaintextHashHex = await cryptoService.computeHashHex(decryptedData);

            console.log('Plaintext hash (hex):', plaintextHashHex);
            console.log('Blockchain anchor hash:', metadata.blockchain.anchor_hash);

            // Verify on blockchain - just compare the file hash directly
            const isValid = await blockchainService.verifyAnchorHash(
                metadata.blockchain.tx_hash,
                plaintextHashHex
            );

            if (isValid) {
                setVerificationResult({
                    success: true,
                    message: 'Verified on blockchain ✓',
                    details: 'File integrity confirmed. The plaintext hash matches the blockchain anchor.'
                });
            } else {
                setVerificationResult({
                    success: false,
                    message: 'Integrity compromised ✗',
                    details: 'The file hash does not match the blockchain anchor. The file may have been tampered with.'
                });
            }
        } catch (error) {
            setVerificationResult({
                success: false,
                message: 'Verification failed',
                details: error.message
            });
        } finally {
            setVerifying(false);
        }
    };

    return (
        <div className="modal-overlay" onClick={onClose}>
            <div className="modal" onClick={(e) => e.stopPropagation()} style={{ maxWidth: '700px' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem' }}>
                    <h2>{file.filename}</h2>
                    {isUploader && (
                        <button
                            onClick={handleDelete}
                            style={{
                                background: 'var(--danger)',
                                color: 'white',
                                border: 'none',
                                padding: '0.5rem 1rem',
                                borderRadius: '0.25rem',
                                cursor: 'pointer',
                                fontSize: '0.9rem'
                            }}
                            disabled={deleting}
                        >
                            {deleting ? 'Deleting...' : 'Delete'}
                        </button>
                    )}
                </div>

                <div style={{ display: 'flex', gap: '1rem', marginBottom: '1.5rem', borderBottom: '1px solid var(--border)' }}>
                    <button
                        onClick={() => setActiveTab('info')}
                        style={{
                            background: 'transparent',
                            border: 'none',
                            padding: '0.75rem 1rem',
                            color: activeTab === 'info' ? 'var(--primary)' : 'var(--text-secondary)',
                            borderBottom: activeTab === 'info' ? '2px solid var(--primary)' : 'none',
                            cursor: 'pointer',
                            fontFamily: 'Poppins'
                        }}
                    >
                        Information
                    </button>
                    <button
                        onClick={() => setActiveTab('blockchain')}
                        style={{
                            background: 'transparent',
                            border: 'none',
                            padding: '0.75rem 1rem',
                            color: activeTab === 'blockchain' ? 'var(--primary)' : 'var(--text-secondary)',
                            borderBottom: activeTab === 'blockchain' ? '2px solid var(--primary)' : 'none',
                            cursor: 'pointer',
                            fontFamily: 'Poppins'
                        }}
                    >
                        Blockchain
                    </button>
                    <button
                        onClick={() => setActiveTab('audit')}
                        style={{
                            background: 'transparent',
                            border: 'none',
                            padding: '0.75rem 1rem',
                            color: activeTab === 'audit' ? 'var(--primary)' : 'var(--text-secondary)',
                            borderBottom: activeTab === 'audit' ? '2px solid var(--primary)' : 'none',
                            cursor: 'pointer',
                            fontFamily: 'Poppins'
                        }}
                    >
                        Audit Log
                    </button>
                </div>

                {loading ? (
                    <div style={{ textAlign: 'center', padding: '2rem' }}>
                        <div className="spinner" style={{ margin: '0 auto' }}></div>
                    </div>
                ) : (
                    <>
                        {activeTab === 'info' && metadata && (
                            <div>
                                <div style={{ marginBottom: '1.5rem' }}>
                                    <h3 style={{ marginBottom: '1rem' }}>Recipients</h3>
                                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.5rem' }}>
                                        {metadata.recipients?.map(recipient => (
                                            <div
                                                key={recipient}
                                                style={{
                                                    background: 'var(--surface-light)',
                                                    padding: '0.5rem 1rem',
                                                    borderRadius: '0.5rem',
                                                    display: 'flex',
                                                    alignItems: 'center',
                                                    gap: '0.5rem'
                                                }}
                                            >
                                                <span>{recipient}</span>
                                                {recipient !== metadata.uploader && (
                                                    <button
                                                        onClick={() => handleRevoke(recipient)}
                                                        style={{
                                                            background: 'transparent',
                                                            border: 'none',
                                                            color: 'var(--danger)',
                                                            cursor: 'pointer',
                                                            padding: '0 0.25rem'
                                                        }}
                                                    >
                                                        ×
                                                    </button>
                                                )}
                                            </div>
                                        ))}
                                    </div>
                                </div>

                                <div className="alert alert-warning" style={{ fontSize: '0.85rem', marginBottom: '1rem' }}>
                                    Adding new recipients only updates access control. They cannot decrypt unless they were included during encryption. Re-upload required for cryptographic access.
                                </div>

                                <div style={{ display: 'flex', gap: '0.5rem' }}>
                                    <input
                                        type="text"
                                        className="input"
                                        placeholder="Username to share with"
                                        value={shareUsername}
                                        onChange={(e) => setShareUsername(e.target.value)}
                                        style={{ flex: 1 }}
                                    />
                                    <button onClick={handleShare} className="btn btn-primary">
                                        Share
                                    </button>
                                </div>
                            </div>
                        )}

                        {activeTab === 'blockchain' && metadata && (
                            <div>
                                {metadata.blockchain ? (
                                    <div>
                                        <div style={{ marginBottom: '1.5rem', padding: '1rem', background: 'var(--surface-light)', borderRadius: '0.5rem', border: '1px solid var(--border)' }}>
                                            <h3 style={{ marginBottom: '1rem', display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                                                🔗 Blockchain Anchor
                                            </h3>
                                            <div style={{ marginBottom: '0.75rem' }}>
                                                <strong>Network:</strong>{' '}
                                                <span style={{ textTransform: 'capitalize' }}>
                                                    {metadata.blockchain.network}
                                                </span>
                                            </div>
                                            <div style={{ marginBottom: '0.75rem' }}>
                                                <strong>Transaction:</strong>{' '}
                                                <a
                                                    href={blockchainService.getEtherscanUrl(metadata.blockchain.tx_hash)}
                                                    target="_blank"
                                                    rel="noopener noreferrer"
                                                    style={{ color: 'var(--primary)', textDecoration: 'none', wordBreak: 'break-all' }}
                                                >
                                                    {metadata.blockchain.tx_hash}
                                                </a>
                                            </div>
                                            <div style={{ marginBottom: '0.75rem' }}>
                                                <strong>Anchor Hash:</strong>{' '}
                                                <span style={{ fontFamily: 'monospace', fontSize: '0.85rem', wordBreak: 'break-all' }}>
                                                    {metadata.blockchain.anchor_hash}
                                                </span>
                                            </div>
                                            <div style={{ marginBottom: '1rem' }}>
                                                <strong>Timestamp:</strong>{' '}
                                                {new Date(metadata.blockchain.timestamp).toLocaleString()}
                                            </div>
                                            
                                            <button
                                                onClick={handleVerifyBlockchain}
                                                disabled={verifying}
                                                style={{
                                                    background: 'var(--primary)',
                                                    color: 'white',
                                                    border: 'none',
                                                    padding: '0.5rem 1rem',
                                                    borderRadius: '0.25rem',
                                                    cursor: verifying ? 'not-allowed' : 'pointer',
                                                    fontSize: '0.9rem',
                                                    width: '100%'
                                                }}
                                            >
                                                {verifying ? 'Verifying...' : 'Verify on Blockchain'}
                                            </button>

                                            {verificationResult && (
                                                <div
                                                    style={{
                                                        marginTop: '1rem',
                                                        padding: '0.75rem',
                                                        background: verificationResult.success ? '#d4edda' : '#f8d7da',
                                                        color: verificationResult.success ? '#155724' : '#721c24',
                                                        borderRadius: '0.25rem',
                                                        border: `1px solid ${verificationResult.success ? '#c3e6cb' : '#f5c6cb'}`
                                                    }}
                                                >
                                                    <div style={{ fontWeight: 'bold', marginBottom: '0.25rem' }}>
                                                        {verificationResult.message}
                                                    </div>
                                                    <div style={{ fontSize: '0.85rem' }}>
                                                        {verificationResult.details}
                                                    </div>
                                                </div>
                                            )}
                                        </div>

                                        <div className="alert alert-info" style={{ fontSize: '0.85rem' }}>
                                            <strong>How it works:</strong>
                                            <ul style={{ marginTop: '0.5rem', marginBottom: 0, paddingLeft: '1.5rem' }}>
                                                <li>A hash of the file metadata was anchored on the Sepolia blockchain</li>
                                                <li>Click "Verify on Blockchain" to decrypt the file and verify its integrity</li>
                                                <li>Verification ensures the file hasn't been tampered with since upload</li>
                                            </ul>
                                        </div>
                                    </div>
                                ) : (
                                    <div className="alert alert-warning">
                                        No blockchain anchor information available for this file.
                                    </div>
                                )}
                            </div>
                        )}

                        {activeTab === 'audit' && (
                            <div style={{ maxHeight: '400px', overflowY: 'auto' }}>
                                {auditLog.length === 0 ? (
                                    <p style={{ color: 'var(--text-secondary)', textAlign: 'center', padding: '2rem' }}>
                                        No audit events yet
                                    </p>
                                ) : (
                                    auditLog.map((event, idx) => (
                                        <div
                                            key={idx}
                                            style={{
                                                padding: '1rem',
                                                background: 'var(--surface-light)',
                                                borderRadius: '0.5rem',
                                                marginBottom: '0.75rem'
                                            }}
                                        >
                                            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '0.25rem' }}>
                                                <span style={{ fontWeight: '500' }}>{event.action}</span>
                                                <span style={{ color: 'var(--text-secondary)', fontSize: '0.85rem' }}>
                                                    {new Date(event.timestamp).toLocaleString()}
                                                </span>
                                            </div>
                                            <div style={{ fontSize: '0.9rem', color: 'var(--text-secondary)' }}>
                                                {event.username} • {event.ip}
                                            </div>
                                        </div>
                                    ))
                                )}
                            </div>
                        )}
                    </>
                )}

                <button
                    onClick={onClose}
                    className="btn btn-secondary"
                    style={{ width: '100%', marginTop: '1.5rem' }}
                >
                    Close
                </button>
            </div>
        </div>
    );
};

export default FileDetails;
