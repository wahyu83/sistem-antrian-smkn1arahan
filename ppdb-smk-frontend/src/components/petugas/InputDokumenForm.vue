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
            <input v-model="displayTanggalLahir" type="text" inputmode="numeric" placeholder="dd/mm/yyyy" maxlength="10"
              class="input-field" @input="onTglInput" />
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
            <span class="text-sm font-medium">Ijazah/SKL</span>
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
          <label class="flex items-center gap-2 p-3 rounded-lg border cursor-pointer hover:bg-gray-50 transition-colors"
            :class="form.berkas_rapot ? 'border-green-400 bg-green-50' : 'border-gray-200'"
          >
            <input v-model="form.berkas_rapot" type="checkbox" class="w-4 h-4 text-yellow-500 rounded" />
            <span class="text-sm font-medium">Rapot</span>
          </label>
          <label class="flex items-center gap-2 p-3 rounded-lg border cursor-pointer hover:bg-gray-50 transition-colors"
            :class="form.berkas_spjtm ? 'border-green-400 bg-green-50' : 'border-gray-200'"
          >
            <input v-model="form.berkas_spjtm" type="checkbox" class="w-4 h-4 text-yellow-500 rounded" />
            <span class="text-sm font-medium">SPJTM</span>
          </label>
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
import { toDisplay, toStorage, maskDateInput } from '@/utils/dateFormat'

const props = defineProps({
  antrianId: { type: [Number, String], required: true },
  error: { type: String, default: '' },
  submitting: { type: Boolean, default: false },
})

const emit = defineEmits(['submit', 'back', 'clearError'])

const antrian = ref(null)
const loadingAntrian = ref(true)
const displayTanggalLahir = ref('')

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
  berkas_rapot: false,
  berkas_spjtm: false,
})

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

function onTglInput(e) {
  const masked = maskDateInput(e.target.value)
  form.tanggal_lahir = toStorage(masked)
  displayTanggalLahir.value = masked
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
  fd.append('berkas_rapot', form.berkas_rapot)
  fd.append('berkas_spjtm', form.berkas_spjtm)

  emit('submit', fd)
}
</script>
