import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const Register = () => {
    const [formData, setFormData] = useState({
        username: '',
        email: '',
        password: '',
        confirmPassword: '',
        passphrase: '',
        confirmPassphrase: ''
    });
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [fingerprint, setFingerprint] = useState('');
    const [success, setSuccess] = useState(false);
    const [privateKey, setPrivateKey] = useState('');
    const [keyExported, setKeyExported] = useState(false);

    const { register } = useAuth();
    const navigate = useNavigate();

    const handleChange = (e) => {
        setFormData({ ...formData, [e.target.name]: e.target.value });
    };

    const downloadPrivateKey = (privateKeyPem) => {
        const element = document.createElement('a');
        const file = new Blob([privateKeyPem], {type: 'text/plain'});
        element.href = URL.createObjectURL(file);
        
        // Create filename with username and timestamp
        const timestamp = new Date().toISOString().split('T')[0];
        element.download = `${formData.username}-private-key-${timestamp}.asc`;
        
        document.body.appendChild(element);
        element.click();
        document.body.removeChild(element);
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setError('');

        if (formData.password !== formData.confirmPassword) {
            setError('Passwords do not match');
            return;
        }

        if (formData.passphrase !== formData.confirmPassphrase) {
            setError('Passphrases do not match');
            return;
        }

        if (formData.passphrase.length < 8) {
            setError('Passphrase must be at least 8 characters');
            return;
        }

        setLoading(true);

        try {
            const result = await register(
                formData.username,
                formData.email,
                formData.password,
                formData.passphrase
            );
            
            setFingerprint(result.fingerprint);
            setPrivateKey(result.privateKey);
            setSuccess(true);
            setKeyExported(false);
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    };

    const handleDownloadKey = () => {
        downloadPrivateKey(privateKey);
        setKeyExported(true);
    };

    return (
        <div style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: '2rem' }}>
            <div className="card" style={{ maxWidth: '500px', width: '100%' }}>
                <h1 style={{ marginBottom: '0.5rem', fontSize: '2rem' }}>Create Account</h1>
                <p style={{ color: 'var(--text-secondary)', marginBottom: '2rem' }}>
                    Register for secure file sharing
                </p>

                {error && <div className="alert alert-error">{error}</div>}

                {success && (
                    <div className="alert alert-success">
                        <p style={{ marginBottom: '1rem', fontWeight: '500' }}>Registration successful! 🎉</p>
                        
                        <p style={{ fontSize: '0.9rem', marginBottom: '0.5rem' }}>Your public key fingerprint:</p>
                        <div className="fingerprint" style={{ marginBottom: '1rem', wordBreak: 'break-all' }}>
                            {fingerprint}
                        </div>

                        <div className="alert alert-warning" style={{ fontSize: '0.85rem', marginBottom: '1rem' }}>
                            <strong>⚠️ Important:</strong> You must download and save your private key before proceeding. This is your only copy and cannot be recovered if lost.
                        </div>

                        {!keyExported ? (
                            <button 
                                onClick={handleDownloadKey}
                                style={{ width: '100%', marginBottom: '1rem' }}
                                className="btn btn-primary"
                            >
                                📥 Download Private Key
                            </button>
                        ) : (
                            <div style={{ 
                                padding: '0.75rem', 
                                background: 'var(--success)', 
                                borderRadius: '4px',
                                marginBottom: '1rem',
                                textAlign: 'center',
                                color: 'white'
                            }}>
                                ✓ Private key downloaded successfully
                            </div>
                        )}

                        {keyExported && (
                            <>
                                <p style={{ fontSize: '0.85rem', marginBottom: '1rem', color: 'var(--text-secondary)' }}>
                                    Your key has been downloaded. Keep it safe and secure!
                                </p>
                                <button
                                    onClick={() => navigate('/login')}
                                    style={{ width: '100%' }}
                                    className="btn btn-primary"
                                >
                                    Go to Login
                                </button>
                            </>
                        )}
                    </div>
                )}

                {!success && (
                    <form onSubmit={handleSubmit}>
                        <div className="form-group">
                            <label className="form-label">Username</label>
                            <input
                                type="text"
                                name="username"
                                className="input"
                                value={formData.username}
                                onChange={handleChange}
                                required
                            />
                        </div>

                        <div className="form-group">
                            <label className="form-label">Email</label>
                            <input
                                type="email"
                                name="email"
                                className="input"
                                value={formData.email}
                                onChange={handleChange}
                                required
                            />
                        </div>

                        <div className="form-group">
                            <label className="form-label">Password</label>
                            <input
                                type="password"
                                name="password"
                                className="input"
                                value={formData.password}
                                onChange={handleChange}
                                required
                            />
                        </div>

                        <div className="form-group">
                            <label className="form-label">Confirm Password</label>
                            <input
                                type="password"
                                name="confirmPassword"
                                className="input"
                                value={formData.confirmPassword}
                                onChange={handleChange}
                                required
                            />
                        </div>

                        <div className="form-group">
                            <label className="form-label">Key Passphrase</label>
                            <input
                                type="password"
                                name="passphrase"
                                className="input"
                                placeholder="Protects your private key"
                                value={formData.passphrase}
                                onChange={handleChange}
                                required
                            />
                            <small style={{ color: 'var(--text-secondary)', fontSize: '0.8rem' }}>
                                This encrypts your private key. Never share it.
                            </small>
                        </div>

                        <div className="form-group">
                            <label className="form-label">Confirm Passphrase</label>
                            <input
                                type="password"
                                name="confirmPassphrase"
                                className="input"
                                value={formData.confirmPassphrase}
                                onChange={handleChange}
                                required
                            />
                        </div>

                        <button type="submit" className="btn btn-primary" style={{ width: '100%' }} disabled={loading}>
                            {loading ? 'Generating Keys...' : 'Register'}
                        </button>

                        <p style={{ textAlign: 'center', marginTop: '1.5rem', color: 'var(--text-secondary)' }}>
                            Already have an account? <Link to="/login" style={{ color: 'var(--primary)' }}>Login</Link>
                        </p>
                    </form>
                )}
            </div>
        </div>
    );
};

export default Register;
