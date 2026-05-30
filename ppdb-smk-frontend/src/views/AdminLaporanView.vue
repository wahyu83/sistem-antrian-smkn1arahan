<template>
  <div class="max-w-5xl mx-auto px-4 py-6">
    <h1 class="text-2xl font-bold text-gray-800 mb-6">Laporan PPDB</h1>

    <AlertMessage
      :visible="!!error"
      type="error"
      :message="error"
      @close="error = ''"
    />

    <LaporanChart
      :data="laporan"
      :detail="laporanDetail"
      :kompetensi-list="kompetensiStore.list"
      :loading="loading"
      :loading-detail="loadingDetail"
      :filters="filters"
      @filter="handleFilter"
      @export="handleExport"
    />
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

const filters = reactive({
  tanggal: '',
  kompetensi_id: '',
})

onMounted(async () => {
  await kompetensiStore.fetchAll()
  await handleFilter()
})

async function handleFilter(f = null) {
  if (f) {
    filters.tanggal = f.tanggal || ''
    filters.kompetensi_id = f.kompetensi_id || ''
  }
  loading.value = true
  loadingDetail.value = true
  error.value = ''
  const params = {
    tanggal: filters.tanggal || undefined,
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

async function handleExport(f = null) {
  const params = f || filters
  try {
    const res = await laporanService.exportCSV({
      tanggal: params.tanggal || undefined,
      kompetensi_id: params.kompetensi_id || undefined,
    })
    const blob = new Blob([res.data], { type: 'text/csv' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `laporan-ppdb-${new Date().toISOString().slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
  } catch (err) {
    error.value = 'Gagal export CSV'
  }
}
</script>
