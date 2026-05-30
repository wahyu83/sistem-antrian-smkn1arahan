import api from './api'

export default {
  getAll() {
    return api.get('/admin/users')
  },
  create(data) {
    return api.post('/admin/users', data)
  },
  resetPassword(id, password) {
    return api.put(`/admin/users/${id}/password`, { new_password: password })
  },
  delete(id) {
    return api.delete(`/admin/users/${id}`)
  },
}
