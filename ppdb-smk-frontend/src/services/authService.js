import api from './api'

export default {
  login(credentials) {
    return api.post('/auth/login', credentials)
  },
  me() {
    return api.get('/auth/me')
  },
  logout() {
    return api.post('/auth/logout')
  },
  changePassword(data) {
    return api.put('/auth/change-password', data)
  },
}
