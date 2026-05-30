import { defineStore } from 'pinia'
import authService from '@/services/authService'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: JSON.parse(localStorage.getItem('user') || 'null'),
    token: localStorage.getItem('token') || null,
    loading: false,
    error: null,
  }),

  getters: {
    isLoggedIn: (state) => !!state.token,
    isAdmin: (state) => state.user?.role === 'admin',
    isPetugas: (state) => state.user?.role === 'petugas_loket' || state.user?.role === 'admin',
    currentUser: (state) => state.user,
    kompetensiId: (state) => state.user?.kompetensi_id,
  },

  actions: {
    async login(credentials) {
      this.loading = true
      this.error = null
      try {
        const res = await authService.login(credentials)
        const { token, user } = res.data.data
        this.token = token
        this.user = user
        localStorage.setItem('token', token)
        localStorage.setItem('user', JSON.stringify(user))
        return true
      } catch (err) {
        this.error = err.response?.data?.message || 'Login gagal'
        return false
      } finally {
        this.loading = false
      }
    },

    logout() {
      this.token = null
      this.user = null
      localStorage.removeItem('token')
      localStorage.removeItem('user')
    },

    clearError() {
      this.error = null
    },
  },
})
