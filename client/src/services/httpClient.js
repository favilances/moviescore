import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL ?? 'http://127.0.0.1:8080/api',
  timeout: 15000,
  withCredentials: false,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('moviescore.token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export default api
