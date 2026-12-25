/**
 * Passkey (WebAuthn) Service
 * Uses browser WebAuthn APIs only - no vendor SDKs
 */

class PasskeyService {
    /**
     * Check if WebAuthn is supported in the browser
     */
    isWebAuthnSupported() {
        return window.PublicKeyCredential !== undefined &&
            navigator.credentials !== undefined;
    }

    /**
     * Check if platform authenticator is available (e.g., fingerprint, face recognition)
     */
    async isPlatformAuthenticatorAvailable() {
        if (!this.isWebAuthnSupported()) {
            return false;
        }
        try {
            return await window.PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable();
        } catch (error) {
            console.error('Error checking platform authenticator:', error);
            return false;
        }
    }

    /**
     * Convert ArrayBuffer to Base64URL string
     */
    arrayBufferToBase64Url(buffer) {
        if (!buffer) {
            return '';
        }
        const normalizedBuffer = buffer instanceof ArrayBuffer
            ? buffer
            : buffer.buffer || buffer;
        const bytes = new Uint8Array(normalizedBuffer);
        let binary = '';
        for (let i = 0; i < bytes.byteLength; i++) {
            binary += String.fromCharCode(bytes[i]);
        }
        return btoa(binary)
            .replace(/\+/g, '-')
            .replace(/\//g, '_')
            .replace(/=+$/, '');
    }

    /**
     * Convert Base64URL string to ArrayBuffer
     */
    base64UrlToArrayBuffer(base64Url) {
        if (!base64Url) {
            return new ArrayBuffer(0);
        }
        if (base64Url instanceof ArrayBuffer) {
            return base64Url;
        }
        if (base64Url.buffer instanceof ArrayBuffer) {
            return base64Url.buffer;
        }
        if (typeof base64Url !== 'string') {
            throw new Error('Invalid Base64URL value');
        }
        const base64 = base64Url
            .replace(/-/g, '+')
            .replace(/_/g, '/');
        const paddingLength = (4 - (base64.length % 4)) % 4;
        const padded = base64 + '='.repeat(paddingLength);
        const binary = atob(padded);
        const bytes = new Uint8Array(binary.length);
        for (let i = 0; i < binary.length; i++) {
            bytes[i] = binary.charCodeAt(i);
        }
        return bytes.buffer;
    }

    /**
     * Begin passkey registration
     * @param {Object} registrationOptions - Options from server (/api/auth/passkeys/register/options)
     * @returns {Promise<Object>} Attestation response to send to server
     */
    async registerPasskey(registrationOptions) {
        try {
            if (!this.isWebAuthnSupported()) {
                throw new Error('WebAuthn is not supported in this browser');
            }

            // Handle both nested and flat response formats
            const opts = registrationOptions.options || registrationOptions;
            
            // Convert challenge from Base64URL to ArrayBuffer
            const challenge = this.base64UrlToArrayBuffer(opts.challenge);
            const userId = this.base64UrlToArrayBuffer(opts.userID || opts.user?.id);

            // Determine RP ID - must match current origin
            const rpId = typeof opts.rp === 'string' ? opts.rp : (opts.rp?.id || window.location.hostname);
            const rpName = opts.rpName || opts.rp?.name || 'SudoSecure';

            // Convert excludeCredentials if present
            const excludeCredentials = Array.isArray(opts.excludeCredentials)
                ? opts.excludeCredentials.map((cred) => ({
                    type: cred.type,
                    id: this.base64UrlToArrayBuffer(cred.id),
                    transports: cred.transports || []
                }))
                : [];

            // Prepare credential creation options
            const credentialCreationOptions = {
                challenge: new Uint8Array(challenge),
                rp: {
                    name: rpName,
                    id: rpId
                },
                user: {
                    id: new Uint8Array(userId),
                    name: opts.username || opts.user?.name,
                    displayName: opts.displayName || opts.user?.displayName
                },
                pubKeyCredParams: opts.pubKeyCredParams || [
                    { type: 'public-key', alg: -7 },  // ES256
                    { type: 'public-key', alg: -257 }  // RS256
                ],
                timeout: opts.timeout || 60000,
                attestation: opts.attestation || 'none',
                authenticatorSelection: opts.authenticatorSelection || {
                    userVerification: 'preferred'
                }
            };

            if (excludeCredentials.length > 0) {
                credentialCreationOptions.excludeCredentials = excludeCredentials;
            }

            // Create credential
            const credential = await navigator.credentials.create({
                publicKey: credentialCreationOptions
            });

            if (!credential) {
                throw new Error('Passkey registration cancelled');
            }

            // Convert to server format
            const transports = typeof credential.response.getTransports === 'function'
                ? credential.response.getTransports()
                : undefined;

            return {
                type: credential.type,
                id: this.arrayBufferToBase64Url(credential.rawId),
                rawId: this.arrayBufferToBase64Url(credential.rawId),
                transports: transports && transports.length > 0 ? transports : undefined,
                response: {
                    clientDataJSON: this.arrayBufferToBase64Url(credential.response.clientDataJSON),
                    attestationObject: this.arrayBufferToBase64Url(credential.response.attestationObject)
                }
            };
        } catch (error) {
            console.error('Passkey registration failed:', error);
            throw new Error(error.message || 'Failed to register passkey');
        }
    }

    /**
     * Begin passkey authentication
     * @param {Object} authenticationOptions - Options from server (/api/auth/passkeys/login/options)
     * @returns {Promise<Object>} Assertion response to send to server
     */
    async authenticatePasskey(authenticationOptions) {
        try {
            if (!this.isWebAuthnSupported()) {
                throw new Error('WebAuthn is not supported in this browser');
            }

            const opts = authenticationOptions.options || authenticationOptions;

            // Convert challenge from Base64URL to ArrayBuffer
            const challenge = this.base64UrlToArrayBuffer(opts.challenge);

            // Convert allowCredentials if present
            const allowCredentials = opts.allowCredentials ?
                opts.allowCredentials.map(cred => ({
                    type: cred.type,
                    id: this.base64UrlToArrayBuffer(cred.id),
                    transports: cred.transports || []
                })) : [];

            // Prepare credential request options
            const credentialRequestOptions = {
                challenge: new Uint8Array(challenge),
                timeout: opts.timeout || 60000,
                userVerification: opts.userVerification || 'preferred'
            };

            if (opts.rpId) {
                credentialRequestOptions.rpId = opts.rpId;
            }

            if (allowCredentials.length > 0) {
                credentialRequestOptions.allowCredentials = allowCredentials;
            }

            // Get credential
            const assertion = await navigator.credentials.get({
                publicKey: credentialRequestOptions
            });

            if (!assertion) {
                throw new Error('Passkey authentication cancelled');
            }

            // Convert to server format
            return {
                type: assertion.type,
                id: this.arrayBufferToBase64Url(assertion.rawId),
                rawId: this.arrayBufferToBase64Url(assertion.rawId),
                response: {
                    clientDataJSON: this.arrayBufferToBase64Url(assertion.response.clientDataJSON),
                    authenticatorData: this.arrayBufferToBase64Url(assertion.response.authenticatorData),
                    signature: this.arrayBufferToBase64Url(assertion.response.signature),
                    userHandle: assertion.response.userHandle ?
                        this.arrayBufferToBase64Url(assertion.response.userHandle) : null
                }
            };
        } catch (error) {
            console.error('Passkey authentication failed:', error);
            throw new Error(error.message || 'Failed to authenticate with passkey');
        }
    }

    /**
     * Check if user has any passkeys registered
     * (This is determined by trying to authenticate and catching the error)
     */
    async hasPasskeys() {
        try {
            // This would typically be checked via API call to /api/auth/me
            // to see if the user has passkeys registered
            return false;
        } catch (error) {
            return false;
        }
    }
}

export default new PasskeyService();
