import api from './httpClient'

export const fetchContacts = () => api.get('/messages/contacts')
export const fetchConversation = (userId) => api.get(`/messages/${userId}`)
export const sendMessage = (payload) => api.post('/messages', payload)
