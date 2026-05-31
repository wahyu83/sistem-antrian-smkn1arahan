import api from './api'

export default {
  ambilAntrian(data) {
    return api.post('/antrian/ambil', data)
  },
  statusByNomor(nomor) {
    return api.get(`/antrian/status/nomor/${encodeURIComponent(nomor)}`)
  },
  statusByNisn(nisn) {
    return api.get(`/antrian/status/nisn/${nisn}`)
  },
  panggil() {
    return api.post('/antrian/panggil')
  },
  panggilUlang(id) {
    return api.post(`/antrian/panggil-ulang/${id}`)
  },
  getById(id) {
    return api.get(`/antrian/${id}`)
  },
  selesaikan(formData) {
    return api.post('/antrian/selesai', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  skip(id) {
    return api.post(`/antrian/skip/${id}`)
  },
  unskip(id) {
    return api.post(`/antrian/unskip/${id}`)
  },
  petugasDashboard() {
    return api.get('/petugas/dashboard')
  },
  getMonitorData() {
    return api.get('/monitor')
  },
}
