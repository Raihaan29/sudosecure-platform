export const MAX_FILE_SIZE = 50 * 1024 * 1024; // 50MB
export const HASH_ALGORITHM = 'SHA256';
export const KEY_SIZE = 4096;
export const KEY_TYPE = 'rsa';

export const API_ENDPOINTS = {
    AUTH: {
        REGISTER: '/api/auth/register',
        LOGIN: '/api/auth/login',
        ME: '/api/auth/me',
        PASSKEYS: {
            REGISTER_OPTIONS: '/api/auth/passkeys/register/options',
            REGISTER_VERIFY: '/api/auth/passkeys/register/verify',
            LOGIN_OPTIONS: '/api/auth/passkeys/login/options',
            LOGIN_VERIFY: '/api/auth/passkeys/login/verify'
        }
    },
    USERS: {
        LIST: '/api/users'
    },
    KEYS: {
        GET: (username) => `/api/keys/${username}`,
        BULK: '/api/keys/bulk'
    },
    FILES: {
        UPLOAD: '/api/files/upload',
        DOWNLOAD: (fileId) => `/api/files/${fileId}/download`,
        METADATA: (fileId) => `/api/files/${fileId}/metadata`,
        SHARE: (fileId) => `/api/files/${fileId}/share`,
        REVOKE: (fileId) => `/api/files/${fileId}/revoke`,
        AUDIT: (fileId) => `/api/files/${fileId}/audit`,
        DELETE: (fileId) => `/api/files/${fileId}/delete`
    }
};

export const STORAGE_KEYS = {
    ACCESS_TOKEN: 'access_token',
    REFRESH_TOKEN: 'refresh_token',
    ENCRYPTED_PRIVATE_KEY: 'encrypted_private_key',
    PUBLIC_KEY: 'public_key',
    FINGERPRINT: 'fingerprint',
    USERNAME: 'username'
};
