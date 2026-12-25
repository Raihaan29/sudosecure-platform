import { useState } from 'react';
import { useAuth } from '../contexts/AuthContext';
import FileUpload from '../components/FileUpload';
import FileList from '../components/FileList';
import PasskeySettings from '../components/PasskeySettings';
import AdminPanel from '../components/AdminPanel';
import storageService from '../services/storage.service';

const Dashboard = () => {
    const { user, logout, privateKey } = useAuth();
    const [showUpload, setShowUpload] = useState(false);
    const [refreshKey, setRefreshKey] = useState(0);
    const [activeSection, setActiveSection] = useState('my');
    const [searchQuery, setSearchQuery] = useState('');
    const [stats, setStats] = useState({ total: 0, my: 0, shared: 0 });

    const handleUploadSuccess = () => {
        setShowUpload(false);
        setRefreshKey(prev => prev + 1);
    };

    const fingerprint = storageService.getFingerprint();
    const hasPrivateKey = !!privateKey;

    return (
        <div className="dashboard-shell">
            <aside className="dashboard-sidebar">
                <div className="dashboard-logo">
                    <div className="dashboard-logo-mark">S</div>
                    <div>
                        <div className="dashboard-logo-name">SudoSecure</div>
                        <div className="dashboard-logo-sub">Secure Workspace</div>
                    </div>
                </div>

                <nav className="dashboard-nav">
                    <button
                        className={`dashboard-nav-item ${activeSection === 'my' ? 'active' : ''}`}
                        onClick={() => setActiveSection('my')}
                    >
                        My Files
                    </button>
                    <button
                        className={`dashboard-nav-item ${activeSection === 'shared' ? 'active' : ''}`}
                        onClick={() => setActiveSection('shared')}
                    >
                        Shared Files
                    </button>
                    <button
                        className={`dashboard-nav-item ${activeSection === 'passkeys' ? 'active' : ''}`}
                        onClick={() => setActiveSection('passkeys')}
                    >
                        Passkeys
                    </button>
                    <button
                        className={`dashboard-nav-item ${activeSection === 'settings' ? 'active' : ''}`}
                        onClick={() => setActiveSection('settings')}
                    >
                        Settings
                    </button>
                </nav>

                <div className="dashboard-sidebar-footer">
                    <div className="dashboard-user">
                        <div className="dashboard-user-avatar">
                            {user?.username?.slice(0, 1)?.toUpperCase() || 'U'}
                        </div>
                        <div>
                            <div className="dashboard-user-name">{user?.username || 'User'}</div>
                            <div className="dashboard-user-meta">
                                {user?.is_root ? 'Root user' : 'Standard user'}
                            </div>
                        </div>
                    </div>
                    <button onClick={logout} className="btn btn-secondary" style={{ width: '100%' }}>
                        Logout
                    </button>
                </div>
            </aside>

            <main className="dashboard-main">
                <div className="dashboard-topbar">
                    <div className="dashboard-search">
                        <input
                            className="dashboard-search-input"
                            type="text"
                            value={searchQuery}
                            onChange={(e) => setSearchQuery(e.target.value)}
                            placeholder="Search files"
                        />
                    </div>
                    <div className="dashboard-actions">
                        <button onClick={() => setShowUpload(true)} className="btn btn-primary">
                            + Add New
                        </button>
                    </div>
                </div>

                <div className="dashboard-content">
                    {(activeSection === 'my' || activeSection === 'shared') && (
                        <>
                            <div className="dashboard-header">
                                <div>
                                    <h2 className="dashboard-title">
                                        {activeSection === 'my' ? 'My Files' : 'Shared Files'}
                                    </h2>
                                    <p className="dashboard-subtitle">
                                        {activeSection === 'my'
                                            ? `You have ${stats.my} uploaded file${stats.my === 1 ? '' : 's'}.`
                                            : `You have ${stats.shared} shared file${stats.shared === 1 ? '' : 's'}.`}
                                    </p>
                                </div>
                            </div>

                            <FileList
                                key={`${refreshKey}-${activeSection}`}
                                mode={activeSection}
                                searchQuery={searchQuery}
                                refreshToken={refreshKey}
                                onStats={setStats}
                            />
                        </>
                    )}

                    {activeSection === 'passkeys' && (
                        <div className="dashboard-section">
                            <h2 className="dashboard-title">Passkeys</h2>
                            <p className="dashboard-subtitle">Manage your passwordless authentication options.</p>
                            <PasskeySettings />
                        </div>
                    )}

                    {activeSection === 'settings' && (
                        <div className="dashboard-section">
                            <h2 className="dashboard-title">Settings</h2>
                            <p className="dashboard-subtitle">Account and security details for this session.</p>

                            <div className="card" style={{ marginBottom: '1.5rem' }}>
                                <h3 style={{ marginBottom: '0.75rem' }}>Account</h3>
                                <div style={{ display: 'grid', gap: '0.5rem', fontSize: '0.95rem' }}>
                                    <div><strong>Username:</strong> {user?.username || 'Unknown'}</div>
                                    <div><strong>Role:</strong> {user?.is_root ? 'Root user' : 'Standard user'}</div>
                                    <div><strong>Private key loaded:</strong> {hasPrivateKey ? 'Yes' : 'No'}</div>
                                    <div><strong>Fingerprint:</strong> {fingerprint || 'Not available'}</div>
                                </div>
                            </div>

                            {user?.is_root && (
                                <div className="card">
                                    <h3 style={{ marginBottom: '0.75rem' }}>Admin</h3>
                                    <AdminPanel />
                                </div>
                            )}
                        </div>
                    )}
                </div>
            </main>

            {showUpload && (
                <FileUpload
                    onClose={() => setShowUpload(false)}
                    onSuccess={handleUploadSuccess}
                    privateKey={privateKey}
                />
            )}
        </div>
    );
};

export default Dashboard;
