import api from './httpClient'

export const fetchMetadata = (imdbId) => api.get(`/movies/${imdbId}`)
export const listComments = (imdbId) => api.get(`/movies/${imdbId}/comments`)
export const addComment = (imdbId, payload) => api.post(`/movies/${imdbId}/comments`, payload)
export const searchMovies = (params) => api.get('/movies/search', { params })
export const discoverMovies = () => api.get('/movies/discover')
