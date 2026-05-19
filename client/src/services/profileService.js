import api from './httpClient'

export const fetchProfile = (id) => api.get(`/users/${id}`)
export const updateProfile = (payload) => api.put('/users/me', payload)
export const upsertWatch = (payload) => api.post('/users/me/watchlist', payload)
export const removeWatch = (imdbId) => api.delete(`/users/me/watchlist/${imdbId}`)
export const addPinned = (payload) => api.post('/users/me/pinned', payload)
export const removePinned = (imdbId) => api.delete(`/users/me/pinned/${imdbId}`)
export const searchProfiles = (q) => api.get('/users/search', { params: { q } })
