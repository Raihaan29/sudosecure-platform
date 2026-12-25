import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import passkeyService from '../services/passkey.service';

const Login = () => {
    const [formData, setFormData] = useState({
        username: '',
        password: ''
    });
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [showPasskeyOption, setShowPasskeyOption] = useState(false);

    const { login, loginWithPasskey } = useAuth();
    const navigate = useNavigate();

    const handleChange = (e) => {
        setFormData({ ...formData, [e.target.name]: e.target.value });
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setError('');
        setLoading(true);

        try {
            await login(formData.username, formData.password);
            // Navigation will happen after key upload dialog
            navigate('/dashboard');
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    };

    const handlePasskeyLogin = async () => {
        if (!formData.username) {
            setError('Please enter your username');
            return;
        }

        setError('');
        setLoading(true);

        try {
            await loginWithPasskey(formData.username);
            navigate('/dashboard');
        } catch (err) {
            setError(err.message);
            console.error('Passkey login error:', err);
        } finally {
            setLoading(false);
        }
    };

    const checkPasskeySupport = () => {
        if (passkeyService.isWebAuthnSupported()) {
            setShowPasskeyOption(true);
        } else {
            setError('WebAuthn is not supported in your browser');
        }
    };

    return (
        <div className="login-page" style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: '2rem' }}>
            <div className="card login-card" style={{ maxWidth: '450px', width: '100%' }}>
                <h1 style={{ marginBottom: '0.5rem', fontSize: '2rem' }}>Welcome Back</h1>
                <p style={{ color: 'var(--text-secondary)', marginBottom: '2rem' }}>
                    Login to access your secure files
                </p>

                {error && <div className="alert alert-error">{error}</div>}

                {!showPasskeyOption ? (
                    <>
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
                                    disabled={loading}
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
                                    disabled={loading}
                                />
                            </div>

                            <button type="submit" className="btn btn-primary" style={{ width: '100%' }} disabled={loading}>
                                {loading ? 'Logging in...' : 'Login'}
                            </button>

                            <button
                                type="button"
                                onClick={checkPasskeySupport}
                                className="btn btn-secondary"
                                style={{ width: '100%', marginTop: '1rem' }}
                                disabled={loading}
                            >
                                🔐 Login with Passkey
                            </button>

                            <p style={{ textAlign: 'center', marginTop: '1.5rem', color: 'var(--text-secondary)' }}>
                                Don't have an account? <Link to="/register" style={{ color: 'var(--primary)' }}>Register</Link>
                            </p>
                        </form>
                    </>
                ) : (
                    <>
                        <div style={{ marginBottom: '2rem' }}>
                            <div className="form-group">
                                <label className="form-label">Username</label>
                                <input
                                    type="text"
                                    name="username"
                                    className="input"
                                    value={formData.username}
                                    onChange={handleChange}
                                    required
                                    disabled={loading}
                                    placeholder="Enter your username"
                                />
                            </div>
                            
                            <p style={{ marginBottom: '1rem', color: 'var(--text-secondary)' }}>
                                Use your passkey to authenticate
                            </p>
                            <button
                                onClick={handlePasskeyLogin}
                                className="btn btn-primary"
                                style={{ width: '100%', marginBottom: '1rem' }}
                                disabled={loading}
                            >
                                {loading ? 'Authenticating...' : '🔐 Authenticate with Passkey'}
                            </button>
                            <button
                                onClick={() => {
                                    setShowPasskeyOption(false);
                                    setError('');
                                }}
                                className="btn btn-secondary"
                                style={{ width: '100%' }}
                                disabled={loading}
                            >
                                Back to Password Login
                            </button>
                        </div>
                    </>
                )}
            </div>
        </div>
    );
};

export default Login;
