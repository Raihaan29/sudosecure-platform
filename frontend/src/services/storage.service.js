import { STORAGE_KEYS } from '../config/constants';

class StorageService {
    constructor() {
        // Session storage for non-sensitive data
        this.sessionStorage = {
            [STORAGE_KEYS.PUBLIC_KEY]: null,
            [STORAGE_KEYS.FINGERPRINT]: null,
            [STORAGE_KEYS.USERNAME]: null
        };
        // In-memory storage for private key (not persisted to cookie due to size)
        this.memoryStorage = {
            [STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY]: null
        };
    }

    /**
     * Set a cookie
     */
    setCookie(name, value, days = 7) {
        const date = new Date();
        date.setTime(date.getTime() + (days * 24 * 60 * 60 * 1000));
        const expires = `expires=${date.toUTCString()}`;
        const path = 'path=/';
        document.cookie = `${name}=${value}; ${expires}; ${path}; SameSite=Strict`;
    }

    /**
     * Get a cookie
     */
    getCookie(name) {
        const nameEQ = `${name}=`;
        const cookies = document.cookie.split(';');
        for (let cookie of cookies) {
            cookie = cookie.trim();
            if (cookie.indexOf(nameEQ) === 0) {
                return cookie.substring(nameEQ.length);
            }
        }
        return null;
    }

    /**
     * Delete a cookie
     */
    deleteCookie(name) {
        this.setCookie(name, '', -1);
    }

    setItem(key, value) {
        // Store tokens in cookies for persistence
        if (key === STORAGE_KEYS.ACCESS_TOKEN) {
            this.setCookie(STORAGE_KEYS.ACCESS_TOKEN, value, 7);
        } else if (key === STORAGE_KEYS.REFRESH_TOKEN) {
            this.setCookie(STORAGE_KEYS.REFRESH_TOKEN, value, 30);
        } else if (key === STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY) {
            // Store private key in memory (cookies are too small for large keys)
            this.memoryStorage[STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY] = value;
        } else {
            // Non-sensitive data in session storage
            this.sessionStorage[key] = value;
        }
    }

    getItem(key) {
        // Check cookies for tokens
        if (key === STORAGE_KEYS.ACCESS_TOKEN || key === STORAGE_KEYS.REFRESH_TOKEN) {
            return this.getCookie(key);
        } else if (key === STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY) {
            // Private key is stored in memory
            return this.memoryStorage[STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY];
        } else {
            // Check session storage
            return this.sessionStorage[key] || null;
        }
    }

    removeItem(key) {
        if (key === STORAGE_KEYS.ACCESS_TOKEN || key === STORAGE_KEYS.REFRESH_TOKEN) {
            this.deleteCookie(key);
        } else if (key === STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY) {
            this.memoryStorage[STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY] = null;
        } else {
            this.sessionStorage[key] = null;
        }
    }

    clear() {
        // Clear cookies
        this.deleteCookie(STORAGE_KEYS.ACCESS_TOKEN);
        this.deleteCookie(STORAGE_KEYS.REFRESH_TOKEN);
        
        // Clear memory storage
        this.memoryStorage[STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY] = null;
        
        // Clear session storage
        Object.keys(this.sessionStorage).forEach(key => {
            this.sessionStorage[key] = null;
        });
    }

    // Token management
    setTokens(accessToken, refreshToken) {
        this.setItem(STORAGE_KEYS.ACCESS_TOKEN, accessToken);
        this.setItem(STORAGE_KEYS.REFRESH_TOKEN, refreshToken);
    }

    getAccessToken() {
        return this.getItem(STORAGE_KEYS.ACCESS_TOKEN);
    }

    getRefreshToken() {
        return this.getItem(STORAGE_KEYS.REFRESH_TOKEN);
    }

    clearTokens() {
        this.removeItem(STORAGE_KEYS.ACCESS_TOKEN);
        this.removeItem(STORAGE_KEYS.REFRESH_TOKEN);
    }

    // Key management
    setEncryptedPrivateKey(key) {
        this.setItem(STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY, key);
    }

    getEncryptedPrivateKey() {
        return this.getItem(STORAGE_KEYS.ENCRYPTED_PRIVATE_KEY);
    }

    setPublicKey(key) {
        this.setItem(STORAGE_KEYS.PUBLIC_KEY, key);
    }

    getPublicKey() {
        return this.getItem(STORAGE_KEYS.PUBLIC_KEY);
    }

    setFingerprint(fingerprint) {
        this.setItem(STORAGE_KEYS.FINGERPRINT, fingerprint);
    }

    getFingerprint() {
        return this.getItem(STORAGE_KEYS.FINGERPRINT);
    }

    setUsername(username) {
        this.setItem(STORAGE_KEYS.USERNAME, username);
    }

    getUsername() {
        return this.getItem(STORAGE_KEYS.USERNAME);
    }

    clearAll() {
        this.clear();
    }
}

export default new StorageService();
