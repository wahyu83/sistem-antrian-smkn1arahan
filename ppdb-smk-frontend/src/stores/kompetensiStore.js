import { defineStore } from 'pinia'
import kompetensiService from '@/services/kompetensiService'

export const useKompetensiStore = defineStore('kompetensi', {
  state: () => ({
    list: [],
    selected: null,
    loading: false,
    error: null,
  }),

  actions: {
    async fetchAll() {
      this.loading = true
      try {
        const res = await kompetensiService.getAll()
        this.list = res.data.data || []
      } catch (err) {
        this.error = 'Gagal mengambil data kompetensi'
      } finally {
        this.loading = false
      }
    },

    async fetchByKode(kode) {
      this.loading = true
      try {
        const res = await kompetensiService.getByKode(kode)
        this.selected = res.data.data
      } catch (err) {
        this.error = 'Gagal mengambil detail kompetensi'
      } finally {
        this.loading = false
      }
    },

    async fetchAllAdmin() {
      this.loading = true
      try {
        const res = await kompetensiService.getAllAdmin()
        this.list = res.data.data || []
      } catch (err) {
        this.error = 'Gagal mengambil data kompetensi'
      } finally {
        this.loading = false
      }
    },

    async create(data) {
      const res = await kompetensiService.create(data)
      return res.data
    },

    async update(id, data) {
      const res = await kompetensiService.update(id, data)
      return res.data
    },

    async remove(id) {
      const res = await kompetensiService.remove(id)
      return res.data
    },
  },
})
