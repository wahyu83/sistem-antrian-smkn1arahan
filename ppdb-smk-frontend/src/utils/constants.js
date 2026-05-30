export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api'

export const STATUS_MAP = {
  waiting: { label: 'Menunggu', color: 'badge-yellow' },
  called: { label: 'Dipanggil', color: 'badge-blue' },
  processing: { label: 'Diproses', color: 'badge-blue' },
  done: { label: 'Selesai', color: 'badge-green' },
  skip: { label: 'Dilewati', color: 'badge-red' },
}

export const STATUS_TEXT = {
  waiting: 'Menunggu dipanggil',
  called: 'Sedang dipanggil, silakan menuju loket',
  processing: 'Sedang diproses',
  done: 'Selesai',
  skip: 'Dibatalkan',
}

export const DEFAULT_KOMPETENSI_WARNA = [
  '#eab308', '#4b5563', '#f59e0b', '#6b7280',
  '#ca8a04', '#374151', '#a16207', '#9ca3af',
]
