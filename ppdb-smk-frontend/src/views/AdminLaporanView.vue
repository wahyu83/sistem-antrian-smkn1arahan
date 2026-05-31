<template>
  <div class="max-w-5xl mx-auto px-4 py-6">
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold text-gray-800">Laporan Pendaftar</h1>
      <button @click="showPurgeConfirm = true" class="btn-red text-sm py-2 px-4 flex items-center gap-1.5">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
        </svg>
        Hapus Semua Pendaftar
      </button>
    </div>

    <AlertMessage
      :visible="!!error"
      type="error"
      :message="error"
      @close="error = ''"
    />

    <AlertMessage
      :visible="!!successMsg"
      type="success"
      :message="successMsg"
      @close="successMsg = ''"
    />

    <LaporanChart
      :data="laporan"
      :detail="laporanDetail"
      :kompetensi-list="kompetensiStore.list"
      :loading="loading"
      :loading-detail="loadingDetail"
      :filters="filters"
      @filter="handleFilter"
      @export-csv="handleExportCSV"
      @export-pdf="handleExportPDF"
    />

    <div v-if="showPurgeConfirm" class="fixed inset-0 bg-black/60 flex items-center justify-center z-50 p-4" @click.self="showPurgeConfirm = false">
      <div class="bg-white rounded-2xl shadow-2xl max-w-md w-full p-6">
        <div class="text-center mb-4">
          <svg class="w-14 h-14 mx-auto text-red-500 mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4.5c-.77-.833-2.694-.833-3.464 0L3.34 16.5c-.77.833.192 2.5 1.732 2.5z" />
          </svg>
          <h2 class="text-lg font-bold text-red-600">PERINGATAN!</h2>
          <p class="text-sm text-gray-600 mt-2">Anda akan <strong>menghapus SEMUA data pendaftar</strong> secara permanen.</p>
          <p class="text-sm text-gray-500 mt-1">Tindakan ini <strong>tidak dapat dibatalkan</strong>. Semua nomor antrian, data pribadi, dan status akan hilang selamanya.</p>
        </div>
        <div class="bg-red-50 border border-red-200 rounded-lg p-3 text-sm text-red-800 mb-4">
          Ketik <strong>HAPUS</strong> untuk melanjutkan:
          <input v-model="purgeInput" type="text" class="input-field mt-2" placeholder="HAPUS" />
        </div>
        <div class="flex gap-3">
          <button @click="handlePurge" :disabled="purgeInput !== 'HAPUS' || purging" class="btn-red flex-1 flex items-center justify-center gap-2">
            <span v-if="purging" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
            <span>{{ purging ? 'Menghapus...' : 'Hapus Semua' }}</span>
          </button>
          <button @click="showPurgeConfirm = false; purgeInput = ''" class="btn-gray flex-1">Batal</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useKompetensiStore } from '@/stores/kompetensiStore'
import laporanService from '@/services/laporanService'
import LaporanChart from '@/components/admin/LaporanChart.vue'
import AlertMessage from '@/components/common/AlertMessage.vue'

const kompetensiStore = useKompetensiStore()
const laporan = ref([])
const laporanDetail = ref([])
const loading = ref(false)
const loadingDetail = ref(false)
const error = ref('')
const successMsg = ref('')
const showPurgeConfirm = ref(false)
const purgeInput = ref('')
const purging = ref(false)

const filters = reactive({
  tanggal_mulai: '',
  tanggal_selesai: '',
  kompetensi_id: '',
})

onMounted(async () => {
  await kompetensiStore.fetchAll()
  await handleFilter()
})

async function handleFilter(f = null) {
  if (f) {
    filters.tanggal_mulai = f.tanggal_mulai || ''
    filters.tanggal_selesai = f.tanggal_selesai || ''
    filters.kompetensi_id = f.kompetensi_id || ''
  }
  loading.value = true
  loadingDetail.value = true
  error.value = ''
  const params = {
    tanggal_mulai: filters.tanggal_mulai || undefined,
    tanggal_selesai: filters.tanggal_selesai || undefined,
    kompetensi_id: filters.kompetensi_id || undefined,
  }
  try {
    const res = await laporanService.getLaporan(params)
    laporan.value = res.data.data || []
  } catch (err) {
    error.value = 'Gagal mengambil laporan'
  } finally {
    loading.value = false
  }
  try {
    const res = await laporanService.getLaporanDetail(params)
    laporanDetail.value = res.data.data || []
  } catch {
    laporanDetail.value = []
  } finally {
    loadingDetail.value = false
  }
}

function buildExportParams(f) {
  const raw = f || filters
  return {
    tanggal_mulai: raw.tanggal_mulai || undefined,
    tanggal_selesai: raw.tanggal_selesai || undefined,
    kompetensi_id: raw.kompetensi_id || undefined,
  }
}

async function handleExportCSV(f = null) {
  try {
    const res = await laporanService.exportCSV(buildExportParams(f))
    downloadBlob(res.data, 'text/csv', 'csv')
  } catch (err) {
    error.value = 'Gagal export CSV'
  }
}

async function handleExportPDF(f = null) {
  try {
    const res = await laporanService.exportPDF(buildExportParams(f))
    downloadBlob(res.data, 'application/pdf', 'pdf')
  } catch (err) {
    error.value = 'Gagal export PDF'
  }
}

function downloadBlob(data, mime, ext) {
  const blob = new Blob([data], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `laporan-ppdb-${new Date().toISOString().slice(0, 10)}.${ext}`
  a.click()
  URL.revokeObjectURL(url)
}

async function handlePurge() {
  purging.value = true
  error.value = ''
  try {
    await laporanService.purge()
    showPurgeConfirm.value = false
    purgeInput.value = ''
    successMsg.value = 'Semua data pendaftar berhasil dihapus'
    await handleFilter()
  } catch (err) {
    error.value = 'Gagal menghapus data pendaftar'
    showPurgeConfirm.value = false
    purgeInput.value = ''
  } finally {
    purging.value = false
  }
}
</script>
