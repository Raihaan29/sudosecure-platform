import axios from 'axios';
import storageService from './storage.service';

const apiClient = axios.create({
    baseURL: import.meta.env.VITE_API_BASE_URL || '',
    headers: {
        'Content-Type': 'application/json'
    },
    withCredentials: true
});

// Request interceptor to add auth token
apiClient.interceptors.request.use(
    (config) => {
        const token = storageService.getAccessToken();
        if (token) {
            config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
    },
    (error) => Promise.reject(error)
);

// Response interceptor for error handling
apiClient.interceptors.response.use(
    (response) => response,
    async (error) => {
        if (error.response?.status === 401) {
            storageService.clearTokens();
            window.location.href = '/login';
        }
        return Promise.reject(error);
    }
);

export default apiClient;
