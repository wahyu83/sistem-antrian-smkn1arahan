import api from './api'

export default {
  getAll() {
    return api.get('/settings')
  },
  update(key, value) {
    return api.put(`/admin/settings/${key}`, { value })
  },
}
