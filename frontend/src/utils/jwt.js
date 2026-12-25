/**
 * Decode JWT token and extract claims
 */
export const decodeJWT = (token) => {
    try {
        if (!token) return null;
        
        // JWT format: header.payload.signature
        const parts = token.split('.');
        if (parts.length !== 3) return null;
        
        // Decode the payload (second part)
        const payload = parts[1];
        const decoded = atob(payload.replace(/-/g, '+').replace(/_/g, '/'));
        
        return JSON.parse(decoded);
    } catch (error) {
        console.error('Failed to decode JWT:', error);
        return null;
    }
};

/**
 * Extract is_root claim from JWT token
 */
export const isRootUser = (token) => {
    const claims = decodeJWT(token);
    return claims?.is_root === true;
};
