import { defineStore } from 'pinia'
import { computed } from 'vue'
import { login as loginRequest, register as registerRequest, fetchMe } from '../services/authService'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('moviescore.token') ?? '',
    profile: null,
    loading: false,
    error: null,
  }),
  getters: {
    isAuthenticated: (state) => Boolean(state.token),
    initials: (state) => {
      if (!state.profile?.displayName) return 'CT'
      return state.profile.displayName
        .split(' ')
        .map((part) => part[0])
        .join('')
        .slice(0, 2)
        .toUpperCase()
    },
  },
  actions: {
    setSession(token, profile) {
      this.token = token
      this.profile = profile
      localStorage.setItem('moviescore.token', token)
    },
    clearSession() {
      this.token = ''
      this.profile = null
      localStorage.removeItem('moviescore.token')
    },
    async hydrate() {
      if (!this.token) return
      try {
        const { data } = await fetchMe()
        this.profile = data.data
      } catch (error) {
        this.clearSession()
      }
    },
    async login(payload) {
      this.loading = true
      this.error = null
      try {
        const { data } = await loginRequest(payload)
        this.setSession(data.data.token, data.data.user)
        return true
      } catch (error) {
        this.error = error.response?.data?.error ?? 'Giriş yapılamadı'
        return false
      } finally {
        this.loading = false
      }
    },
    async register(payload) {
      this.loading = true
      this.error = null
      try {
        const { data } = await registerRequest(payload)
        this.setSession(data.data.token, data.data.user)
        return true
      } catch (error) {
        this.error = error.response?.data?.error ?? 'Kayıt başarısız'
        return false
      } finally {
        this.loading = false
      }
    },
    logout() {
      this.clearSession()
    },
  },
})

export const useAuthComputed = () => {
  const store = useAuthStore()
  return {
    isAuthenticated: computed(() => store.isAuthenticated),
    profile: computed(() => store.profile),
  }
}
