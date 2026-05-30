import { defineStore } from 'pinia'
import antrianService from '@/services/antrianService'

export const useMonitorStore = defineStore('monitor', {
  state: () => ({
    data: [],
    loading: false,
    polling: null,
  }),

  actions: {
    async fetchData() {
      try {
        const res = await antrianService.getMonitorData()
        this.data = res.data.data || []
      } catch {
        // silent fail for monitor
      }
    },

    startPolling(interval = 5000) {
      this.stopPolling()
      this.fetchData()
      this.polling = setInterval(() => {
        this.fetchData()
      }, interval)
    },

    stopPolling() {
      if (this.polling) {
        clearInterval(this.polling)
        this.polling = null
      }
    },
  },
})
