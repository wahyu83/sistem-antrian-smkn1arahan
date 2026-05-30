import { defineStore } from 'pinia'
import antrianService from '@/services/antrianService'

export const useAntrianStore = defineStore('antrian', {
  state: () => ({
    currentTicket: null,
    statusData: null,
    dashboardData: null,
    loading: false,
    error: null,
    polling: null,
  }),

  actions: {
    async ambilAntrian(data) {
      this.loading = true
      this.error = null
      try {
        const res = await antrianService.ambilAntrian(data)
        this.currentTicket = res.data.data
        return res.data
      } catch (err) {
        this.error = err.response?.data?.message || 'Gagal mengambil antrian'
        return null
      } finally {
        this.loading = false
      }
    },

    async cekStatusByNomor(nomor) {
      try {
        const res = await antrianService.statusByNomor(nomor)
        this.statusData = res.data.data
        return res.data.data
      } catch (err) {
        return null
      }
    },

    async cekStatusByNisn(nisn) {
      this.loading = true
      try {
        const res = await antrianService.statusByNisn(nisn)
        this.statusData = res.data.data
        return res.data.data
      } catch (err) {
        this.error = err.response?.data?.message || 'Data tidak ditemukan'
        return null
      } finally {
        this.loading = false
      }
    },

    async fetchDashboard() {
      this.loading = true
      try {
        const res = await antrianService.petugasDashboard()
        this.dashboardData = res.data.data
      } catch (err) {
        this.error = 'Gagal mengambil dashboard'
      } finally {
        this.loading = false
      }
    },

    async panggilAntrian() {
      try {
        const res = await antrianService.panggil()
        return res.data
      } catch (err) {
        this.error = err.response?.data?.message || 'Gagal memanggil'
        return null
      }
    },

    async selesaikan(formData) {
      try {
        const res = await antrianService.selesaikan(formData)
        return res.data
      } catch (err) {
        this.error = err.response?.data?.message || 'Gagal menyimpan'
        return null
      }
    },

    startPolling(nomor, interval = 5000) {
      this.stopPolling()
      this.polling = setInterval(() => {
        this.cekStatusByNomor(nomor)
      }, interval)
    },

    stopPolling() {
      if (this.polling) {
        clearInterval(this.polling)
        this.polling = null
      }
    },

    clearError() {
      this.error = null
    },

    clearTicket() {
      this.currentTicket = null
    },
  },
})
