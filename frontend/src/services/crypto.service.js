import * as openpgp from 'openpgp';
import { KEY_SIZE, KEY_TYPE, HASH_ALGORITHM } from '../config/constants';

class CryptoService {
    /**
     * Generate a new OpenPGP keypair
     */
    async generateKeyPair(name, email, passphrase) {
        const { privateKey, publicKey } = await openpgp.generateKey({
            type: KEY_TYPE,
            rsaBits: KEY_SIZE,
            userIDs: [{ name, email }],
            passphrase
        });

        const fingerprint = await this.getFingerprint(publicKey);

        return {
            privateKey,
            publicKey,
            fingerprint
        };
    }

    /**
     * Get fingerprint from public key
     */
    async getFingerprint(armoredPublicKey) {
        const publicKey = await openpgp.readKey({ armoredKey: armoredPublicKey });
        return publicKey.getFingerprint().toUpperCase();
    }

    /**
     * Encrypt and sign file for multiple recipients
     */
    async encryptAndSignFile(fileData, recipientPublicKeys, signerPrivateKey, passphrase) {
        try {
            // Read all public keys
            const publicKeys = await Promise.all(
                recipientPublicKeys.map(key => openpgp.readKey({ armoredKey: key }))
            );

            // Decrypt private key with passphrase
            const privateKey = await openpgp.decryptKey({
                privateKey: await openpgp.readPrivateKey({ armoredKey: signerPrivateKey }),
                passphrase
            });

            // Encrypt and sign
            const encrypted = await openpgp.encrypt({
                message: await openpgp.createMessage({ binary: fileData }),
                encryptionKeys: publicKeys,
                signingKeys: privateKey,
                format: 'binary'
            });

            return encrypted;
        } catch (error) {
            console.error('Encryption failed:', error.message);
            throw new Error('Failed to encrypt file');
        }
    }

    /**
     * Decrypt and verify file
     */
    async decryptAndVerifyFile(encryptedData, privateKeyArmored, passphrase, senderPublicKeyArmored) {
        try {
            // Decrypt private key
            const privateKey = await openpgp.decryptKey({
                privateKey: await openpgp.readPrivateKey({ armoredKey: privateKeyArmored }),
                passphrase
            });

            // Read sender's public key for verification
            const publicKey = await openpgp.readKey({ armoredKey: senderPublicKeyArmored });

            // Read encrypted message
            const message = await openpgp.readMessage({ binaryMessage: encryptedData });

            // Decrypt and verify
            const { data, signatures } = await openpgp.decrypt({
                message,
                decryptionKeys: privateKey,
                verificationKeys: publicKey,
                format: 'binary'
            });

            // Verify signature
            await signatures[0].verified;

            if (!signatures || signatures.length === 0) {
                throw new Error('No signature found');
            }

            const verified = await signatures[0].verified;
            if (!verified) {
                throw new Error('Signature verification failed');
            }

            return data;
        } catch (error) {
            console.error('Decryption/verification failed:', error.message);
            throw new Error('Failed to decrypt or verify file');
        }
    }

    /**
     * Compute SHA-256 hash of data
     */
    async computeHash(data) {
        const hashBuffer = await crypto.subtle.digest('SHA-256', data);
        const hashArray = Array.from(new Uint8Array(hashBuffer));
        const hashBase64 = btoa(String.fromCharCode(...hashArray));
        return hashBase64;
    }

    /**
     * Validate file size
     */
    validateFileSize(file, maxSize) {
        if (file.size > maxSize) {
            throw new Error(`File size exceeds maximum limit of ${maxSize / (1024 * 1024)}MB`);
        }
        return true;
    }

    /**
     * Read file as ArrayBuffer
     */
    async readFileAsArrayBuffer(file) {
        return new Promise((resolve, reject) => {
            const reader = new FileReader();
            reader.onload = () => resolve(new Uint8Array(reader.result));
            reader.onerror = reject;
            reader.readAsArrayBuffer(file);
        });
    }

    /**
     * Generate random UUID v4
     */
    generateUUID() {
        return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
            const r = Math.random() * 16 | 0;
            const v = c === 'x' ? r : (r & 0x3 | 0x8);
            return v.toString(16);
        });
    }

    /**
     * Build blockchain anchor input string
     * Format: file_id_placeholder|uploader_username|plaintext_hash|timestamp
     * @param {string} fileId - File ID (UUID)
     * @param {string} uploader - Username of uploader
     * @param {string} plaintextHash - Base64 SHA-256 hash
     * @param {string} timestamp - ISO timestamp string
     * @returns {string} Anchor input string
     */
    buildAnchorInput(fileId, uploader, plaintextHash, timestamp) {
        return `${fileId}|${uploader}|${plaintextHash}|${timestamp}`;
    }

    /**
     * Compute anchor hash from anchor input
     * @param {string} anchorInput - Anchor input string
     * @returns {string} Hex-encoded SHA-256 hash
     */
    async computeAnchorHash(anchorInput) {
        const encoder = new TextEncoder();
        const data = encoder.encode(anchorInput);
        const hashBuffer = await crypto.subtle.digest('SHA-256', data);
        const hashArray = Array.from(new Uint8Array(hashBuffer));
        const hashHex = hashArray.map(b => b.toString(16).padStart(2, '0')).join('');
        return hashHex;
    }

    /**
     * Compute SHA-256 hash as hex string
     * @param {Uint8Array} data - Binary data
     * @returns {string} Hex-encoded hash
     */
    async computeHashHex(data) {
        const hashBuffer = await crypto.subtle.digest('SHA-256', data);
        const hashArray = Array.from(new Uint8Array(hashBuffer));
        const hashHex = hashArray.map(b => b.toString(16).padStart(2, '0')).join('');
        return hashHex;
    }
}

export default new CryptoService();
