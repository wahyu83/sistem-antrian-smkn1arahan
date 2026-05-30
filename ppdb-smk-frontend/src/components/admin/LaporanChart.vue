<template>
  <div class="space-y-6">
    <div class="card">
      <h3 class="font-semibold text-gray-800 mb-4">Laporan Rekap PPDB</h3>

      <div class="flex flex-wrap gap-3 mb-6">
        <input v-model="filters.tanggal" type="date" class="input-field max-w-[200px]" />
        <select v-model="filters.kompetensi_id" class="input-field max-w-[220px]">
          <option value="">Semua Kompetensi</option>
          <option v-for="k in kompetensiList" :key="k.id" :value="k.id">{{ k.nama }}</option>
        </select>
        <button @click="$emit('filter', { ...filters })" class="btn-yellow text-sm py-2">Filter</button>
        <button @click="$emit('export', { ...filters })" class="btn-gray text-sm py-2">Export CSV</button>
      </div>

      <div v-if="loading" class="py-8">
        <LoadingSpinner text="Memuat laporan..." />
      </div>

      <div v-else-if="!data || data.length === 0" class="text-center py-8 text-gray-400">
        Tidak ada data laporan
      </div>

      <div v-else class="space-y-4">
        <div v-for="item in data" :key="item.kompetensi_id" class="bg-gray-50 rounded-lg p-4">
          <div class="flex justify-between items-center mb-3">
            <h4 class="font-semibold text-gray-800">{{ item.kompetensi_nama }}</h4>
            <span class="badge-yellow">{{ item.total }} pendaftar</span>
          </div>
          <div class="grid grid-cols-3 gap-3 text-center text-sm">
            <div class="bg-white rounded p-2">
              <p class="text-lg font-bold text-green-600">{{ item.selesai || 0 }}</p>
              <p class="text-xs text-gray-500">Selesai</p>
            </div>
            <div class="bg-white rounded p-2">
              <p class="text-lg font-bold text-yellow-600">{{ item.menunggu || 0 }}</p>
              <p class="text-xs text-gray-500">Menunggu</p>
            </div>
            <div class="bg-white rounded p-2">
              <p class="text-lg font-bold text-red-600">{{ item.skip || 0 }}</p>
              <p class="text-xs text-gray-500">Skip</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="card">
      <h3 class="font-semibold text-gray-800 mb-4">Detail Pendaftar</h3>

      <div v-if="loadingDetail" class="py-8">
        <LoadingSpinner text="Memuat detail..." />
      </div>

      <div v-else-if="!detail || detail.length === 0" class="text-center py-8 text-gray-400">
        Belum ada data pendaftar
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="bg-gray-50 border-b border-gray-200">
              <th class="text-left py-3 px-4 font-semibold text-gray-600">No. Antrian</th>
              <th class="text-left py-3 px-4 font-semibold text-gray-600">Nama Pendaftar</th>
              <th class="text-left py-3 px-4 font-semibold text-gray-600">NISN</th>
              <th class="text-left py-3 px-4 font-semibold text-gray-600">Asal Sekolah</th>
              <th class="text-left py-3 px-4 font-semibold text-gray-600">Kompetensi</th>
              <th class="text-left py-3 px-4 font-semibold text-gray-600">Status</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in detail" :key="item.id" class="border-b border-gray-100 hover:bg-gray-50">
              <td class="py-3 px-4 font-mono font-medium">{{ item.nomor_antrian }}</td>
              <td class="py-3 px-4">{{ item.nama_lengkap }}</td>
              <td class="py-3 px-4">{{ item.nisn }}</td>
              <td class="py-3 px-4">{{ item.asal_sekolah || '-' }}</td>
              <td class="py-3 px-4">{{ item.kompetensi_kode }}</td>
              <td class="py-3 px-4">
                <span :class="statusClass(item.status)">{{ statusLabel(item.status) }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { STATUS_MAP } from '@/utils/constants'

defineProps({
  data: { type: Array, default: () => [] },
  detail: { type: Array, default: () => [] },
  kompetensiList: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  loadingDetail: { type: Boolean, default: false },
  filters: { type: Object, required: true },
})

defineEmits(['filter', 'export'])

function statusLabel(status) {
  return STATUS_MAP[status]?.label || status
}

function statusClass(status) {
  const map = {
    done: 'badge-green',
    waiting: 'badge-yellow',
    called: 'badge-blue',
    processing: 'badge-blue',
    skip: 'badge-red',
  }
  return map[status] || 'badge-gray'
}
</script>
