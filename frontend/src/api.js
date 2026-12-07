import axios from 'axios';

// Backend server base URL
export const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';
export const BACKEND_ORIGIN = API_URL.replace(/\/api\/?$/, ''); //api remove

// Build full URL for backend-hosted uploaded images (/uploads/...)
export function resolveImageUrl(url) {
  if (!url) return '';
  if (url.startsWith('http://') || url.startsWith('https://') || url.startsWith('data:') || url.startsWith('/images/')) {
    return url;
  }
  const cleanPath = url.startsWith('/') ? url : `/${url}`;
  return `${BACKEND_ORIGIN}${cleanPath}`;
}

// Create Axios client instance
const API = axios.create({
  baseURL: API_URL,
});

// Attach Bearer JWT token from localStorage to outgoing requests
API.interceptors.request.use((req) => {
  const token = localStorage.getItem('school_token');
  if (token) {
    req.headers.Authorization = `Bearer ${token}`;
  }
  return req;
});

// Clear expired session on HTTP 401 and redirect to login page
API.interceptors.response.use(
  (res) => res,
  (err) => {
    const isLoginReq = (err.config?.url || '').includes('/auth/login');
    if (err.response && err.response.status === 401 && !isLoginReq) {
      if (localStorage.getItem('school_token')) {
        localStorage.removeItem('school_token');
        localStorage.removeItem('school_user');
        window.location.href = '/login';
      }
    }
    return Promise.reject(err);
  }
);

// Helper function for multipart image uploads
export async function uploadImageFile(file) {
  const formData = new FormData();
  formData.append('image', file);
  const res = await API.post('/upload', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
  return res.data.url;
}

export default API;