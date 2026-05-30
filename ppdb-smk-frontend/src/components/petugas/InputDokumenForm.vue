<template>
  <div class="card max-w-2xl mx-auto">
    <h2 class="text-xl font-bold text-gray-800 mb-1">Input Data & Dokumen</h2>
    <p class="text-sm text-gray-500 mb-6">Lengkapi data pendaftar dan verifikasi berkas.</p>

    <div v-if="antrian" class="bg-gray-50 rounded-lg p-4 mb-6">
      <div class="flex justify-between items-center">
        <div>
          <p class="text-lg font-bold text-gray-800">{{ antrian.nomor_antrian }}</p>
          <p class="font-medium text-gray-700">{{ antrian.nama_lengkap }}</p>
        </div>
        <span :class="getStatusBadge(antrian.status)">{{ getStatusLabel(antrian.status) }}</span>
      </div>
    </div>

    <AlertMessage
      :visible="!!error"
      type="error"
      :message="error"
      @close="emit('clearError')"
    />

    <div v-if="loadingAntrian" class="py-8">
      <LoadingSpinner text="Memuat data..." />
    </div>

    <form v-else @submit.prevent="handleSubmit" class="space-y-5">
      <div class="border-t pt-4">
        <h3 class="font-semibold text-gray-700 mb-3">Data Pribadi</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Tempat Lahir</label>
            <input v-model="form.tempat_lahir" type="text" class="input-field" placeholder="Kota kelahiran" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Tanggal Lahir</label>
            <input v-model="form.tanggal_lahir" type="date" class="input-field" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Jenis Kelamin</label>
            <select v-model="form.jenis_kelamin" class="input-field">
              <option value="">Pilih</option>
              <option value="L">Laki-laki</option>
              <option value="P">Perempuan</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Nama Orang Tua</label>
            <input v-model="form.nama_ortu" type="text" class="input-field" placeholder="Nama orang tua" />
          </div>
          <div class="md:col-span-2">
            <label class="block text-sm font-medium text-gray-700 mb-1">Alamat</label>
            <textarea v-model="form.alamat" rows="2" class="input-field" placeholder="Alamat lengkap"></textarea>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Pekerjaan Orang Tua</label>
            <input v-model="form.pekerjaan_ortu" type="text" class="input-field" placeholder="Pekerjaan" />
          </div>
        </div>
      </div>

      <div class="border-t pt-4">
        <h3 class="font-semibold text-gray-700 mb-3">Verifikasi Berkas</h3>
        <div class="grid grid-cols-2 md:grid-cols-3 gap-3">
          <label class="flex items-center gap-2 p-3 rounded-lg border cursor-pointer hover:bg-gray-50 transition-colors"
            :class="form.berkas_ijazah ? 'border-green-400 bg-green-50' : 'border-gray-200'"
          >
            <input v-model="form.berkas_ijazah" type="checkbox" class="w-4 h-4 text-yellow-500 rounded" />
            <span class="text-sm font-medium">Ijazah</span>
          </label>
          <label class="flex items-center gap-2 p-3 rounded-lg border cursor-pointer hover:bg-gray-50 transition-colors"
            :class="form.berkas_kk ? 'border-green-400 bg-green-50' : 'border-gray-200'"
          >
            <input v-model="form.berkas_kk" type="checkbox" class="w-4 h-4 text-yellow-500 rounded" />
            <span class="text-sm font-medium">Kartu Keluarga</span>
          </label>
          <label class="flex items-center gap-2 p-3 rounded-lg border cursor-pointer hover:bg-gray-50 transition-colors"
            :class="form.berkas_akta ? 'border-green-400 bg-green-50' : 'border-gray-200'"
          >
            <input v-model="form.berkas_akta" type="checkbox" class="w-4 h-4 text-yellow-500 rounded" />
            <span class="text-sm font-medium">Akta Lahir</span>
          </label>
          <label class="flex items-center gap-2 p-3 rounded-lg border cursor-pointer hover:bg-gray-50 transition-colors"
            :class="form.berkas_kip ? 'border-green-400 bg-green-50' : 'border-gray-200'"
          >
            <input v-model="form.berkas_kip" type="checkbox" class="w-4 h-4 text-yellow-500 rounded" />
            <span class="text-sm font-medium">KIP</span>
          </label>
          <label class="flex items-center gap-2 p-3 rounded-lg border cursor-pointer hover:bg-gray-50 transition-colors"
            :class="form.berkas_foto ? 'border-green-400 bg-green-50' : 'border-gray-200'"
          >
            <input v-model="form.berkas_foto" type="checkbox" class="w-4 h-4 text-yellow-500 rounded" />
            <span class="text-sm font-medium">Pas Foto</span>
          </label>
        </div>
      </div>

      <div class="border-t pt-4">
        <h3 class="font-semibold text-gray-700 mb-3">Upload File</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Scan Ijazah (PDF/JPG max 2MB)</label>
            <input
              type="file"
              accept=".pdf,.jpg,.jpeg,.png"
              class="block w-full text-sm text-gray-500 file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-sm file:font-medium file:bg-yellow-50 file:text-yellow-700 hover:file:bg-yellow-100"
              @change="onFileChange('ijazah', $event)"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Scan Kartu Keluarga (PDF/JPG max 2MB)</label>
            <input
              type="file"
              accept=".pdf,.jpg,.jpeg,.png"
              class="block w-full text-sm text-gray-500 file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-sm file:font-medium file:bg-yellow-50 file:text-yellow-700 hover:file:bg-yellow-100"
              @change="onFileChange('kk', $event)"
            />
          </div>
        </div>
      </div>

      <div class="flex gap-3 pt-2">
        <button
          type="submit"
          :disabled="submitting"
          class="btn-yellow flex-1 flex items-center justify-center gap-2"
        >
          <span v-if="submitting" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
          <span>{{ submitting ? 'Menyimpan...' : 'Simpan & Selesaikan' }}</span>
        </button>
        <button
          type="button"
          @click="emit('back')"
          class="btn-gray"
        >
          Kembali
        </button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import AlertMessage from '@/components/common/AlertMessage.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import antrianService from '@/services/antrianService'
import { getStatusBadge, getStatusLabel } from '@/utils/formatters'

const props = defineProps({
  antrianId: { type: [Number, String], required: true },
  error: { type: String, default: '' },
  submitting: { type: Boolean, default: false },
})

const emit = defineEmits(['submit', 'back', 'clearError'])

const antrian = ref(null)
const loadingAntrian = ref(true)

const form = reactive({
  antrian_id: props.antrianId,
  tempat_lahir: '',
  tanggal_lahir: '',
  jenis_kelamin: '',
  alamat: '',
  nama_ortu: '',
  pekerjaan_ortu: '',
  berkas_ijazah: false,
  berkas_kk: false,
  berkas_akta: false,
  berkas_kip: false,
  berkas_foto: false,
})

const fileIjazah = ref(null)
const fileKk = ref(null)

onMounted(async () => {
  try {
    const res = await antrianService.getById(props.antrianId)
    antrian.value = res.data.data
  } catch {
    // handled
  } finally {
    loadingAntrian.value = false
  }
})

function onFileChange(type, event) {
  const file = event.target.files?.[0]
  if (file) {
    if (file.size > 2 * 1024 * 1024) {
      alert('File maksimal 2MB')
      event.target.value = ''
      return
    }
    if (type === 'ijazah') fileIjazah.value = file
    else fileKk.value = file
  }
}

function handleSubmit() {
  const fd = new FormData()
  fd.append('antrian_id', form.antrian_id)
  fd.append('tempat_lahir', form.tempat_lahir)
  fd.append('tanggal_lahir', form.tanggal_lahir)
  fd.append('jenis_kelamin', form.jenis_kelamin)
  fd.append('alamat', form.alamat)
  fd.append('nama_ortu', form.nama_ortu)
  fd.append('pekerjaan_ortu', form.pekerjaan_ortu)
  fd.append('berkas_ijazah', form.berkas_ijazah)
  fd.append('berkas_kk', form.berkas_kk)
  fd.append('berkas_akta', form.berkas_akta)
  fd.append('berkas_kip', form.berkas_kip)
  fd.append('berkas_foto', form.berkas_foto)
  if (fileIjazah.value) fd.append('file_ijazah', fileIjazah.value)
  if (fileKk.value) fd.append('file_kk', fileKk.value)

  emit('submit', fd)
}
</script>
