import api from './api'

export default {
  getLaporan(params) {
    return api.get('/admin/laporan', { params })
  },
  getLaporanDetail(params) {
    return api.get('/admin/laporan/detail', { params })
  },
  exportCSV(params) {
    return api.get('/admin/laporan/export', {
      params,
      responseType: 'blob',
    })
  },
}
