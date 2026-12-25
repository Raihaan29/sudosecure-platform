import apiClient from './api.service';
import { API_ENDPOINTS } from '../config/constants';

export const authAPI = {
    register: async (username, email, password, publicKey) => {
        const response = await apiClient.post(API_ENDPOINTS.AUTH.REGISTER, {
            username,
            email,
            password,
            public_key: publicKey
        });
        return response.data;
    },

    login: async (username, password) => {
        const response = await apiClient.post(API_ENDPOINTS.AUTH.LOGIN, {
            username,
            password
        });
        return response.data;
    },

    me: async () => {
        const response = await apiClient.get(API_ENDPOINTS.AUTH.ME);
        return response.data;
    },

    // Passkey registration
    passkeys: {
        registerOptions: async () => {
            const response = await apiClient.post(API_ENDPOINTS.AUTH.PASSKEYS.REGISTER_OPTIONS);
            return response.data;
        },

        registerVerify: async (sessionId, attestationResponse) => {
            const response = await apiClient.post(API_ENDPOINTS.AUTH.PASSKEYS.REGISTER_VERIFY, {
                session_id: sessionId,
                attestation_response: attestationResponse
            });
            return response.data;
        },

        loginOptions: async (username) => {
            const response = await apiClient.post(API_ENDPOINTS.AUTH.PASSKEYS.LOGIN_OPTIONS, {
                username
            });
            return response.data;
        },

        loginVerify: async (sessionId, assertionResponse) => {
            const response = await apiClient.post(API_ENDPOINTS.AUTH.PASSKEYS.LOGIN_VERIFY, {
                session_id: sessionId,
                assertion_response: assertionResponse
            });
            return response.data;
        }
    }
};

export const userAPI = {
    listUsers: async () => {
        const response = await apiClient.get(API_ENDPOINTS.USERS.LIST);
        return response.data;
    },

    getPublicKey: async (username) => {
        const response = await apiClient.get(API_ENDPOINTS.KEYS.GET(username));
        return response.data;
    },

    bulkGetPublicKeys: async (usernames) => {
        const response = await apiClient.post(API_ENDPOINTS.KEYS.BULK, {
            usernames
        });
        return response.data;
    }
};

export const fileAPI = {
    upload: async (encryptedFile, metadata) => {
        const formData = new FormData();
        formData.append('encrypted_file', encryptedFile);
        formData.append('metadata', JSON.stringify(metadata));

        const response = await apiClient.post(API_ENDPOINTS.FILES.UPLOAD, formData, {
            headers: {
                'Content-Type': 'multipart/form-data'
            }
        });
        return response.data;
    },

    download: async (fileId) => {
        const response = await apiClient.get(API_ENDPOINTS.FILES.DOWNLOAD(fileId), {
            responseType: 'arraybuffer'
        });
        return response.data;
    },

    getMetadata: async (fileId) => {
        const response = await apiClient.get(API_ENDPOINTS.FILES.METADATA(fileId));
        return response.data;
    },

    share: async (fileId, username) => {
        const response = await apiClient.post(API_ENDPOINTS.FILES.SHARE(fileId), {
            username
        });
        return response.data;
    },

    revoke: async (fileId, username) => {
        const response = await apiClient.post(API_ENDPOINTS.FILES.REVOKE(fileId), {
            username
        });
        return response.data;
    },

    getAuditLog: async (fileId) => {
        const response = await apiClient.get(API_ENDPOINTS.FILES.AUDIT(fileId));
        return response.data;
    },

    delete: async (fileId) => {
        const response = await apiClient.delete(API_ENDPOINTS.FILES.DELETE(fileId));
        return response.data;
    }
};

export const groupAPI = {
    listGroups: async () => {
        const response = await apiClient.get('/api/groups');
        return response.data;
    },

    createGroup: async (name, description) => {
        const response = await apiClient.post('/api/groups', {
            name,
            description
        });
        return response.data;
    },

    getGroup: async (groupName) => {
        const response = await apiClient.get(`/api/groups/${groupName}`);
        return response.data;
    },

    updateGroup: async (groupName, name, description) => {
        const response = await apiClient.put(`/api/groups/${groupName}`, {
            name,
            description
        });
        return response.data;
    },

    deleteGroup: async (groupName) => {
        const response = await apiClient.delete(`/api/groups/${groupName}`);
        return response.data;
    },

    addMember: async (groupName, username) => {
        const response = await apiClient.post(`/api/groups/${groupName}/members`, {
            username
        });
        return response.data;
    },

    removeMember: async (groupName, username) => {
        const response = await apiClient.delete(`/api/groups/${groupName}/members/${username}`);
        return response.data;
    },

    getMembers: async (groupName) => {
        const response = await apiClient.get(`/api/groups/${groupName}/members`);
        return response.data;
    }
};

export const rootAPI = {
    getAllFiles: async () => {
        const response = await apiClient.get('/api/root/files');
        return response.data;
    },

    getFileAudit: async (fileId) => {
        const response = await apiClient.get(`/api/root/files/${fileId}/audit`);
        return response.data;
    }
};
