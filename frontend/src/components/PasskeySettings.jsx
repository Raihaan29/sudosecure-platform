import { useState } from 'react';
import { authAPI } from '../services/api';
import passkeyService from '../services/passkey.service';

const PasskeySettings = () => {
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [success, setSuccess] = useState('');
    const [passkeyRegistered, setPasskeyRegistered] = useState(false);

    const handleAddPasskey = async () => {
        setError('');
        setSuccess('');
        setLoading(true);

        try {
            // Check browser support
            if (!passkeyService.isWebAuthnSupported()) {
                throw new Error('WebAuthn is not supported in your browser');
            }

            // Step 1: Get registration options from server
            const optionsResponse = await authAPI.passkeys.registerOptions();
            console.log('Registration options received:', optionsResponse);
            
            // Extract session_id from response
            const sessionId = optionsResponse.session_id;
            const registrationOptions = optionsResponse.options || optionsResponse;

            // Step 2: Register passkey using WebAuthn
            // Supports platform authenticators (biometric) and cross-platform (YubiKey, etc.)
            const attestationResponse = await passkeyService.registerPasskey(registrationOptions);
            console.log('Attestation response created:', attestationResponse);

            // Step 3: Verify with server - send both session_id and attestation_response
            await authAPI.passkeys.registerVerify(sessionId, attestationResponse);

            setSuccess('Passkey registered successfully! You can now use it for login.');
            setPasskeyRegistered(true);
        } catch (err) {
            const errorMessage = err.message || 'Failed to register passkey';
            setError(errorMessage);
            console.error('Passkey registration error:', err);
            console.error('Error name:', err.name);
            console.error('Error stack:', err.stack);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="card" style={{ marginBottom: '2rem' }}>
            <h3 style={{ marginBottom: '1rem' }}>Passkey Settings</h3>
            
            <p style={{ marginBottom: '1.5rem', color: 'var(--text-secondary)' }}>
                Add a passkey to your account for passwordless login using biometrics or security keys.
            </p>

            {error && (
                <div className="alert alert-error" style={{ marginBottom: '1rem' }}>
                    {error}
                </div>
            )}

            {success && (
                <div className="alert alert-success" style={{ marginBottom: '1rem' }}>
                    {success}
                </div>
            )}

            <div style={{ marginBottom: '1.5rem' }}>
                {passkeyRegistered ? (
                    <div style={{ 
                        padding: '1rem', 
                        background: 'var(--success)', 
                        borderRadius: '4px',
                        color: 'white'
                    }}>
                        ✓ Passkey registered
                    </div>
                ) : (
                    <button
                        onClick={handleAddPasskey}
                        className="btn btn-primary"
                        disabled={loading}
                    >
                        {loading ? 'Setting up passkey...' : '+ Add Passkey'}
                    </button>
                )}
            </div>

            <div className="alert alert-info" style={{ fontSize: '0.85rem' }}>
                <strong>What is a passkey?</strong> A passkey is a secure way to authenticate using your device's built-in biometrics (fingerprint, face) or a security key, without needing to remember a password.
            </div>
        </div>
    );
};

export default PasskeySettings;
