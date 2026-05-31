<template>
  <div class="space-y-6">
    <div class="card">
      <h3 class="font-semibold text-gray-800 mb-4">Laporan Rekap Pendaftar</h3>

      <div class="flex flex-wrap gap-3 mb-6">
        <div class="flex items-center gap-1">
          <input v-model="displayMulai" type="text" inputmode="numeric" placeholder="dd/mm/yyyy" maxlength="10"
            class="input-field max-w-[160px]" @input="onDateInput($event, 'mulai')" />
        </div>
        <span class="text-gray-400 self-center">s/d</span>
        <input v-model="displaySelesai" type="text" inputmode="numeric" placeholder="dd/mm/yyyy" maxlength="10"
          class="input-field max-w-[160px]" @input="onDateInput($event, 'selesai')" />
        <select v-model="filters.kompetensi_id" class="input-field max-w-[220px]">
          <option value="">Semua Kompetensi</option>
          <option v-for="k in kompetensiList" :key="k.id" :value="k.id">{{ k.nama }}</option>
        </select>
        <button @click="$emit('filter', { ...filters })" class="btn-yellow text-sm py-2">Filter</button>
        <button @click="$emit('export-csv', { ...filters })" class="btn-gray text-sm py-2">Export CSV</button>
        <button @click="$emit('export-pdf', { ...filters })" class="btn-blue text-sm py-2">Export PDF</button>
      </div>

      <div v-if="loading" class="py-8">
        <LoadingSpinner text="Memuat laporan..." />
      </div>

      <div v-else-if="!data || data.length === 0" class="text-center py-8 text-gray-400">
        Tidak ada data laporan
      </div>

      <div v-else class="space-y-6">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr class="bg-gray-100 border-b border-gray-200">
                <th class="text-left py-2 px-3 font-semibold text-gray-600">Kompetensi</th>
                <th class="text-center py-2 px-3 font-semibold text-gray-600">Total</th>
                <th class="text-center py-2 px-3 font-semibold text-green-600">Selesai</th>
                <th class="text-center py-2 px-3 font-semibold text-yellow-600">Menunggu</th>
                <th class="text-center py-2 px-3 font-semibold text-blue-600">Dipanggil</th>
                <th class="text-center py-2 px-3 font-semibold text-indigo-600">Diproses</th>
                <th class="text-center py-2 px-3 font-semibold text-red-600">Skip</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in rekapTabel" :key="item.kompetensi_id" class="border-b border-gray-100 hover:bg-gray-50">
                <td class="py-2 px-3 font-medium">{{ item.nama }}</td>
                <td class="py-2 px-3 text-center font-bold">{{ item.total }}</td>
                <td class="py-2 px-3 text-center">{{ item.done }}</td>
                <td class="py-2 px-3 text-center">{{ item.waiting }}</td>
                <td class="py-2 px-3 text-center">{{ item.called }}</td>
                <td class="py-2 px-3 text-center">{{ item.processing }}</td>
                <td class="py-2 px-3 text-center">{{ item.skip }}</td>
              </tr>
              <tr class="bg-gray-50 font-bold border-t-2 border-gray-300">
                <td class="py-2 px-3">TOTAL</td>
                <td class="py-2 px-3 text-center">{{ totalKeseluruhan.total }}</td>
                <td class="py-2 px-3 text-center">{{ totalKeseluruhan.done }}</td>
                <td class="py-2 px-3 text-center">{{ totalKeseluruhan.waiting }}</td>
                <td class="py-2 px-3 text-center">{{ totalKeseluruhan.called }}</td>
                <td class="py-2 px-3 text-center">{{ totalKeseluruhan.processing }}</td>
                <td class="py-2 px-3 text-center">{{ totalKeseluruhan.skip }}</td>
              </tr>
            </tbody>
          </table>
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
              <th class="text-left py-3 px-2 font-semibold text-gray-600 whitespace-nowrap">No. Antrian</th>
              <th class="text-left py-3 px-2 font-semibold text-gray-600">Nama</th>
              <th class="text-left py-3 px-2 font-semibold text-gray-600">NISN</th>
              <th class="text-left py-3 px-2 font-semibold text-gray-600">Asal Sekolah</th>
              <th class="text-left py-3 px-2 font-semibold text-gray-600">Kompetensi</th>
              <th class="text-left py-3 px-2 font-semibold text-gray-600">Status</th>
              <th class="text-center py-3 px-1 font-semibold text-gray-600 w-10" title="Ijazah/SKL">IJZ</th>
              <th class="text-center py-3 px-1 font-semibold text-gray-600 w-10" title="Kartu Keluarga">KK</th>
              <th class="text-center py-3 px-1 font-semibold text-gray-600 w-10" title="Akta Lahir">AKT</th>
              <th class="text-center py-3 px-1 font-semibold text-gray-600 w-10" title="KIP">KIP</th>
              <th class="text-center py-3 px-1 font-semibold text-gray-600 w-10" title="Pas Foto">FTO</th>
              <th class="text-center py-3 px-1 font-semibold text-gray-600 w-10" title="Rapot">RPT</th>
              <th class="text-center py-3 px-1 font-semibold text-gray-600 w-10" title="SPJTM">SPJ</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in detail" :key="item.id" class="border-b border-gray-100 hover:bg-gray-50">
              <td class="py-2 px-2 font-mono font-medium whitespace-nowrap">{{ item.nomor_antrian }}</td>
              <td class="py-2 px-2">{{ item.nama_lengkap }}</td>
              <td class="py-2 px-2">{{ item.nisn }}</td>
              <td class="py-2 px-2">{{ item.asal_sekolah || '-' }}</td>
              <td class="py-2 px-2">{{ item.kompetensi_kode }}</td>
              <td class="py-2 px-2 whitespace-nowrap">
                <span :class="statusClass(item.status)">{{ statusLabel(item.status) }}</span>
              </td>
              <td class="py-2 px-1 text-center">{{ ceklis(item.berkas_ijazah) }}</td>
              <td class="py-2 px-1 text-center">{{ ceklis(item.berkas_kk) }}</td>
              <td class="py-2 px-1 text-center">{{ ceklis(item.berkas_akta) }}</td>
              <td class="py-2 px-1 text-center">{{ ceklis(item.berkas_kip) }}</td>
              <td class="py-2 px-1 text-center">{{ ceklis(item.berkas_foto) }}</td>
              <td class="py-2 px-1 text-center">{{ ceklis(item.berkas_rapot) }}</td>
              <td class="py-2 px-1 text-center">{{ ceklis(item.berkas_spjtm) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { STATUS_MAP } from '@/utils/constants'
import { toDisplay, toStorage, maskDateInput } from '@/utils/dateFormat'

const props = defineProps({
  data: { type: Array, default: () => [] },
  detail: { type: Array, default: () => [] },
  kompetensiList: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  loadingDetail: { type: Boolean, default: false },
  filters: { type: Object, required: true },
})

defineEmits(['filter', 'export-csv', 'export-pdf'])

const displayMulai = computed({
  get: () => toDisplay(props.filters.tanggal_mulai),
  set: (val) => { props.filters.tanggal_mulai = toStorage(val) },
})

const displaySelesai = computed({
  get: () => toDisplay(props.filters.tanggal_selesai),
  set: (val) => { props.filters.tanggal_selesai = toStorage(val) },
})

function onDateInput(e, key) {
  const masked = maskDateInput(e.target.value)
  if (key === 'mulai') {
    props.filters.tanggal_mulai = toStorage(masked)
  } else {
    props.filters.tanggal_selesai = toStorage(masked)
  }
  e.target.value = masked
}

const rekapTabel = computed(() => {
  const map = {}
  for (const komp of props.kompetensiList) {
    map[komp.id] = {
      kompetensi_id: komp.id,
      nama: komp.nama,
      total: 0, done: 0, waiting: 0, called: 0, processing: 0, skip: 0,
    }
  }
  for (const d of props.detail) {
    const kid = d.kompetensi_id
    if (!map[kid]) {
      map[kid] = {
        kompetensi_id: kid,
        nama: d.kompetensi_nama || d.kompetensi_kode || kid,
        total: 0, done: 0, waiting: 0, called: 0, processing: 0, skip: 0,
      }
    }
    map[kid].total++
    const s = d.status
    if (map[kid][s] !== undefined) map[kid][s]++
  }
  return Object.values(map)
})

const totalKeseluruhan = computed(() => {
  const t = { total: 0, done: 0, waiting: 0, called: 0, processing: 0, skip: 0 }
  for (const r of rekapTabel.value) {
    t.total += r.total
    t.done += r.done
    t.waiting += r.waiting
    t.called += r.called
    t.processing += r.processing
    t.skip += r.skip
  }
  return t
})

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

function ceklis(val) {
  return val ? '\u2713' : '\u2717'
}
</script>
