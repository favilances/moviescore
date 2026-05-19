import api from './httpClient'

export const register = (payload) => api.post('/auth/register', payload)
export const login = (payload) => api.post('/auth/login', payload)
export const fetchMe = () => api.get('/users/me')
