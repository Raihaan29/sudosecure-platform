import { useState, useEffect, useMemo } from 'react';
import { fileAPI, userAPI } from '../services/api';
import cryptoService from '../services/crypto.service';
import storageService from '../services/storage.service';
import { useAuth } from '../contexts/AuthContext';
import FileDetails from './FileDetails';
import apiClient from '../services/api.service';

const FileList = ({ mode = 'all', searchQuery = '', refreshToken = 0, onStats }) => {
    const [files, setFiles] = useState([]);
    const [loading, setLoading] = useState(true);
    const [selectedFile, setSelectedFile] = useState(null);
    const [deletingFileId, setDeletingFileId] = useState(null);
    const { user, privateKey, setShowKeyUploadDialog } = useAuth();

    useEffect(() => {
        loadFiles();
    }, [refreshToken]);

    const loadFiles = async () => {
        try {
            const response = await apiClient.get('/api/files');
            setFiles(response.data.files || []);
        } catch (error) {
            console.error('Failed to load files');
            setFiles([]);
        } finally {
            setLoading(false);
        }
    };

    const handleDownload = async (fileId, filename, uploader) => {
        if (!privateKey) {
            setShowKeyUploadDialog(true);
            return;
        }

        const passphrase = prompt('Enter your passphrase to decrypt:');
        if (!passphrase) return;

        try {
            // Download encrypted file
            const encryptedData = await fileAPI.download(fileId);

            // Get uploader's public key for signature verification
            const { public_key } = await userAPI.getPublicKey(uploader);

            // Decrypt and verify
            const encryptedPrivateKey = storageService.getEncryptedPrivateKey();
            if (!encryptedPrivateKey) {
                setShowKeyUploadDialog(true);
                return;
            }

            const decryptedData = await cryptoService.decryptAndVerifyFile(
                new Uint8Array(encryptedData),
                encryptedPrivateKey,
                passphrase,
                public_key
            );

            // Trigger download
            const blob = new Blob([decryptedData]);
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = filename;
            a.click();
            URL.revokeObjectURL(url);
        } catch (error) {
            alert('Decryption failed: ' + error.message);
        }
    };

    const handleDelete = async (fileId) => {
        if (!window.confirm('Are you sure you want to delete this file? This action cannot be undone.')) {
            return;
        }

        setDeletingFileId(fileId);

        try {
            await fileAPI.delete(fileId);
            // Remove from UI immediately
            setFiles(files.filter(f => f.file_id !== fileId));
            setSelectedFile(null);
        } catch (error) {
            alert('Failed to delete file: ' + error.message);
        } finally {
            setDeletingFileId(null);
        }
    };

    const { myFiles, sharedFiles } = useMemo(() => {
        const my = files.filter(f => f.uploader === user?.username);
        const shared = files.filter(f => f.uploader !== user?.username);
        return { myFiles: my, sharedFiles: shared };
    }, [files, user?.username]);

    useEffect(() => {
        if (onStats) {
            onStats({ total: files.length, my: myFiles.length, shared: sharedFiles.length });
        }
    }, [files.length, myFiles.length, sharedFiles.length, onStats]);

    const normalizedQuery = searchQuery.trim().toLowerCase();
    const visibleFiles = useMemo(() => {
        const source = mode === 'my' ? myFiles : mode === 'shared' ? sharedFiles : files;
        if (!normalizedQuery) return source;
        return source.filter(file => file.filename.toLowerCase().includes(normalizedQuery));
    }, [mode, myFiles, sharedFiles, files, normalizedQuery]);

    if (loading) {
        return (
            <div style={{ textAlign: 'center', padding: '3rem' }}>
                <div className="spinner" style={{ margin: '0 auto' }}></div>
            </div>
        );
    }

    if (visibleFiles.length === 0) {
        return (
            <div className="card" style={{ textAlign: 'center', padding: '3rem' }}>
                <p style={{ color: 'var(--text-secondary)', fontSize: '1.1rem' }}>
                    {mode === 'shared'
                        ? 'No shared files yet.'
                        : 'No files yet. Upload your first encrypted file to get started.'}
                </p>
            </div>
        );
    }

    return (
        <>
            <div className="file-grid">
                {visibleFiles.map(file => (
                    <div key={file.file_id} className="file-card">
                        <div>
                            <div className="file-card-title">{file.filename}</div>
                            <div className="file-card-meta">
                                Uploaded by {file.uploader} • {new Date(file.created_at).toLocaleDateString()}
                            </div>
                        </div>
                        <div className="file-card-actions">
                            <button
                                onClick={() => handleDownload(file.file_id, file.filename, file.uploader)}
                                className="btn btn-primary"
                            >
                                Download
                            </button>
                            <button
                                onClick={() => setSelectedFile(file)}
                                className="btn btn-secondary"
                            >
                                Details
                            </button>
                            {user?.username === file.uploader && (
                                <button
                                    onClick={() => handleDelete(file.file_id)}
                                    className="btn btn-danger"
                                    disabled={deletingFileId === file.file_id}
                                >
                                    {deletingFileId === file.file_id ? 'Deleting...' : 'Delete'}
                                </button>
                            )}
                        </div>
                    </div>
                ))}
            </div>

            {selectedFile && (
                <FileDetails
                    file={selectedFile}
                    onClose={() => setSelectedFile(null)}
                    onDelete={handleDelete}
                    isUploader={user?.username === selectedFile.uploader}
                />
            )}
        </>
    );
};

export default FileList;
