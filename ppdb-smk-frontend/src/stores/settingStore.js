import { defineStore } from 'pinia'
import settingService from '@/services/settingService'

export const useSettingStore = defineStore('setting', {
  state: () => ({
    settings: {},
  }),

  getters: {
    schoolName: (state) => state.settings.school_name || '',
    schoolYear: (state) => state.settings.school_year || '',
    schoolAddress: (state) => state.settings.school_address || '',
    jamOperasional: (state) => state.settings.jam_operasional || '',
  },

  actions: {
    async fetch() {
      try {
        const res = await settingService.getAll()
        this.settings = res.data.data || {}
      } catch {
        // silent fail
      }
    },
  },
})
