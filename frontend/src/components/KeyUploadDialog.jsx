import { useState } from 'react';
import { useAuth } from '../contexts/AuthContext';

const KeyUploadDialog = () => {
    const [file, setFile] = useState(null);
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(false);
    const { setUploadedPrivateKey, setShowKeyUploadDialog } = useAuth();

    const handleFileChange = (e) => {
        const selectedFile = e.target.files[0];
        if (!selectedFile) return;

        setFile(selectedFile);
        setError('');
    };

    const handleUpload = async () => {
        if (!file) {
            setError('Please select a private key file');
            return;
        }

        setLoading(true);
        setError('');

        try {
            // Read file content
            const fileContent = await new Promise((resolve, reject) => {
                const reader = new FileReader();
                reader.onload = (e) => resolve(e.target.result);
                reader.onerror = reject;
                reader.readAsText(file);
            });

            // Validate it looks like an armored private key
            if (!fileContent.includes('-----BEGIN PGP PRIVATE KEY BLOCK-----')) {
                throw new Error('Invalid private key format. Expected PGP armored key.');
            }

            // Store the key in memory and close dialog
            setUploadedPrivateKey(fileContent);
            setFile(null);
        } catch (err) {
            setError(err.message || 'Failed to upload key');
        } finally {
            setLoading(false);
        }
    };

    const handleSkip = () => {
        // User can skip for now - will need to upload key before encrypting/decrypting files
        setShowKeyUploadDialog(false);
        setFile(null);
    };

    return (
        <div className="key-upload-backdrop">
            <div className="card key-upload-card">
                <div className="key-upload-header">
                    <div>
                        <h2>Upload Private Key</h2>
                        <p>
                            To encrypt and decrypt files, upload your private key. It is stored securely in memory.
                        </p>
                    </div>
                </div>

                {error && <div className="alert alert-error">{error}</div>}

                <div className="key-upload-field">
                    <label className="form-label">Private key file (.asc)</label>
                    <div className="key-upload-picker">
                        <input
                            id="key-upload-input"
                            type="file"
                            accept=".asc,.txt,.key"
                            onChange={handleFileChange}
                            className="key-upload-input"
                            disabled={loading}
                        />
                        <label className="btn btn-secondary" htmlFor="key-upload-input">
                            Browse file
                        </label>
                        <span className="key-upload-filename">
                            {file ? file.name : 'No file selected'}
                        </span>
                    </div>
                    {file && (
                        <div className="key-upload-selected">
                            ✓ Selected: {file.name}
                        </div>
                    )}
                </div>

                <div className="alert alert-info key-upload-note">
                    <strong>Note:</strong> Use the .asc file downloaded during registration. Your passphrase is required when decrypting files.
                </div>

                <div className="key-upload-actions">
                    <button
                        onClick={handleUpload}
                        className="btn btn-primary"
                        disabled={!file || loading}
                    >
                        {loading ? 'Uploading...' : 'Upload key'}
                    </button>
                </div>
            </div>
        </div>
    );
};

export default KeyUploadDialog;
