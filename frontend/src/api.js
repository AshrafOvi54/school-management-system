import axios from 'axios';

const API = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080/api',
});

API.interceptors.request.use((req) => {
  const token = localStorage.getItem('school_token');
  if (token) {
    req.headers.Authorization = `Bearer ${token}`;
  }
  return req;
});

API.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response && err.response.status === 401) {
      // Clear stale credentials when the token is rejected.
      if (localStorage.getItem('school_token')) {
        localStorage.removeItem('school_token');
        localStorage.removeItem('school_user');
        window.location.reload();
      }
    }
    return Promise.reject(err);
  }
);

export default API;
