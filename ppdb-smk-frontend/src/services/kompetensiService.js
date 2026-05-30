import api from './api'

export default {
  getAll() {
    return api.get('/kompetensi')
  },
  getByKode(kode) {
    return api.get(`/kompetensi/${kode}`)
  },
  getAllAdmin() {
    return api.get('/admin/kompetensi')
  },
  create(data) {
    return api.post('/admin/kompetensi', data)
  },
  update(id, data) {
    return api.put(`/admin/kompetensi/${id}`, data)
  },
  remove(id) {
    return api.delete(`/admin/kompetensi/${id}`)
  },
}
