import { createContext, useContext, useState, useEffect } from 'react';
import { authAPI } from '../services/api';
import storageService from '../services/storage.service';
import cryptoService from '../services/crypto.service';
import passkeyService from '../services/passkey.service';
import { isRootUser } from '../utils/jwt';

const AuthContext = createContext(null);

export const useAuth = () => {
    const context = useContext(AuthContext);
    if (!context) {
        throw new Error('useAuth must be used within AuthProvider');
    }
    return context;
};

export const AuthProvider = ({ children }) => {
    const [user, setUser] = useState(null);
    const [loading, setLoading] = useState(true);
    const [privateKey, setPrivateKey] = useState(null);
    const [showKeyUploadDialog, setShowKeyUploadDialog] = useState(false);

    useEffect(() => {
        const initializeSession = async () => {
            try {
                // Check if we have a token in memory
                const token = storageService.getAccessToken();
                const username = storageService.getUsername();
                const storedPrivateKey = storageService.getEncryptedPrivateKey();
                
                // Restore private key if available
                if (storedPrivateKey) {
                    setPrivateKey(storedPrivateKey);
                }
                
                if (token && username) {
                    // Validate token by calling /me
                    try {
                        const me = await authAPI.me();
                        console.log('Auth /me response:', me);
                        if (me?.username) {
                            // Extract is_root from JWT token
                            const is_root = isRootUser(token);
                            console.log('Is root user:', is_root);
                            setUser({ username: me.username, is_root });
                        } else {
                            setUser(null);
                        }
                    } catch (error) {
                        // Token invalid, clear it
                        console.log('Token validation failed:', error.message);
                        storageService.clearAll();
                        setUser(null);
                    }
                } else {
                    // No token in memory, try to fetch from cookie-based session
                    try {
                        const me = await authAPI.me();
                        if (me?.username) {
                            storageService.setUsername(me.username);
                            // Extract is_root from JWT token
                            const token = storageService.getAccessToken();
                            const is_root = isRootUser(token);
                            console.log('Is root user:', is_root);
                            setUser({ username: me.username, is_root });
                        } else {
                            setUser(null);
                        }
                    } catch (error) {
                        // Not authenticated
                        console.log('No active session:', error.message);
                        setUser(null);
                    }
                }
            } catch (error) {
                // Critical error
                console.error('Session initialization error:', error);
                setUser(null);
            } finally {
                setLoading(false);
            }
        };

        initializeSession();
    }, []);

    const register = async (username, email, password, passphrase) => {
        try {
            // Generate keypair
            const { privateKey, publicKey, fingerprint } = await cryptoService.generateKeyPair(
                username,
                email,
                passphrase
            );

            // Register with backend
            await authAPI.register(username, email, password, publicKey);

            // Return key and fingerprint for download
            // Don't store in localStorage - let user download it
            return {
                success: true,
                fingerprint,
                privateKey,
                publicKey
            };
        } catch (error) {
            throw new Error(error.response?.data?.message || 'Registration failed');
        }
    };

    const login = async (username, password) => {
        try {
            // Login to backend
            const data = await authAPI.login(username, password);

            // Store tokens in memory
            storageService.setTokens(data.access_token, data.refresh_token || '');
            storageService.setUsername(username);

            // Extract is_root from JWT token
            const is_root = isRootUser(data.access_token);
            console.log('Login - Is root user:', is_root);
            setUser({ username, is_root });
            
            // Trigger key upload dialog
            setShowKeyUploadDialog(true);

            return { success: true };
        } catch (error) {
            throw new Error(error.response?.data?.message || error.message || 'Login failed');
        }
    };

    const loginWithPasskey = async (username) => {
        try {
            // Check browser support
            if (!passkeyService.isWebAuthnSupported()) {
                throw new Error('WebAuthn is not supported in your browser');
            }

            if (!username) {
                throw new Error('Username is required for passkey login');
            }

            // Step 1: Get authentication options from server
            const optionsResponse = await authAPI.passkeys.loginOptions(username);
            const sessionId = optionsResponse.session_id;
            const authenticationOptions = optionsResponse.options || optionsResponse;

            // Step 2: Authenticate with passkey
            const assertionResponse = await passkeyService.authenticatePasskey(authenticationOptions);

            // Step 3: Verify with server and get token - send both session_id and assertion_response
            const data = await authAPI.passkeys.loginVerify(sessionId, assertionResponse);

            // Store tokens in memory
            storageService.setTokens(data.access_token, data.refresh_token || '');
            
            // Extract is_root from JWT token
            const is_root = isRootUser(data.access_token);
            
            // Extract username from the response
            const responseUsername = data?.username;
            if (responseUsername) {
                storageService.setUsername(responseUsername);
                console.log('Passkey login - Is root user:', is_root);
                setUser({ username: responseUsername, is_root });
            } else {
                // Try to fetch from /me endpoint
                try {
                    const me = await authAPI.me();
                    if (me?.username) {
                        storageService.setUsername(me.username);
                        console.log('Passkey login (from /me) - Is root user:', is_root);
                        setUser({ username: me.username, is_root });
                    }
                } catch {
                    // ignore
                }
            }

            // Show key upload dialog
            setShowKeyUploadDialog(true);

            return { success: true };
        } catch (error) {
            throw new Error(error.message || 'Passkey login failed');
        }
    };

    const setUploadedPrivateKey = (encryptedPrivateKeyArmored) => {
        // Store private key in memory only
        storageService.setEncryptedPrivateKey(encryptedPrivateKeyArmored);
        setPrivateKey(encryptedPrivateKeyArmored);
        setShowKeyUploadDialog(false);
    };

    const logout = () => {
        storageService.clearAll();
        setUser(null);
        setPrivateKey(null);
        setShowKeyUploadDialog(false);
    };

    const value = {
        user,
        loading,
        privateKey,
        showKeyUploadDialog,
        setShowKeyUploadDialog,
        register,
        login,
        loginWithPasskey,
        logout,
        setUploadedPrivateKey,
        isAuthenticated: !!user
    };

    return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

