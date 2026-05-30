export function formatTanggal(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'long', year: 'numeric' })
}

export function formatWaktu(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}

export function formatDateTime(dateStr) {
  if (!dateStr) return '-'
  return `${formatTanggal(dateStr)} ${formatWaktu(dateStr)}`
}

export function formatNomorAntrian(nomor) {
  return nomor || '-'
}

export function getStatusBadge(status) {
  const map = {
    waiting: 'badge-yellow',
    called: 'badge-blue',
    processing: 'badge-blue',
    done: 'badge-green',
    skip: 'badge-red',
  }
  return map[status] || 'badge-gray'
}

export function getStatusLabel(status) {
  const map = {
    waiting: 'Menunggu',
    called: 'Dipanggil',
    processing: 'Diproses',
    done: 'Selesai',
    skip: 'Dilewati',
  }
  return map[status] || status
}
