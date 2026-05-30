<template>
  <div class="card max-w-lg mx-auto">
    <h2 class="text-xl font-bold text-gray-800 mb-1">Ambil Antrian</h2>
    <p class="text-sm text-gray-500 mb-6">Isi data diri untuk mendapatkan nomor antrian.</p>

    <AlertMessage
      :visible="!!error"
      type="error"
      :message="error"
      @close="emit('clearError')"
    />

    <form @submit.prevent="handleSubmit" class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Nama Lengkap *</label>
        <input
          v-model="form.nama_lengkap"
          type="text"
          class="input-field"
          placeholder="Masukkan nama lengkap"
          :class="{ 'border-red-400 focus:ring-red-400': errors.nama_lengkap }"
        />
        <p v-if="errors.nama_lengkap" class="text-red-500 text-xs mt-1">{{ errors.nama_lengkap }}</p>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">NISN *</label>
        <input
          v-model="form.nisn"
          type="text"
          inputmode="numeric"
          maxlength="10"
          class="input-field"
          placeholder="10 digit NISN"
          :class="{ 'border-red-400 focus:ring-red-400': errors.nisn }"
        />
        <p v-if="errors.nisn" class="text-red-500 text-xs mt-1">{{ errors.nisn }}</p>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Asal Sekolah</label>
        <input
          v-model="form.asal_sekolah"
          type="text"
          class="input-field"
          placeholder="Nama sekolah asal"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">No. WhatsApp</label>
        <input
          v-model="form.no_wa"
          type="text"
          inputmode="numeric"
          class="input-field"
          placeholder="08xxxxxxxxxx"
          :class="{ 'border-red-400 focus:ring-red-400': errors.no_wa }"
        />
        <p v-if="errors.no_wa" class="text-red-500 text-xs mt-1">{{ errors.no_wa }}</p>
      </div>

      <button
        type="submit"
        :disabled="loading"
        class="btn-yellow w-full flex items-center justify-center gap-2"
      >
        <span v-if="loading" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
        <span>{{ loading ? 'Memproses...' : 'Ambil Antrian' }}</span>
      </button>
    </form>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import AlertMessage from '@/components/common/AlertMessage.vue'
import { validateNISN, validateNama, validateNoWA } from '@/utils/validators'

const props = defineProps({
  kompetensiId: { type: [Number, String], required: true },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const emit = defineEmits(['submit', 'clearError'])

const form = reactive({
  nama_lengkap: '',
  nisn: '',
  asal_sekolah: '',
  no_wa: '',
  kompetensi_id: props.kompetensiId,
})

const errors = reactive({
  nama_lengkap: '',
  nisn: '',
  no_wa: '',
})

function validate() {
  errors.nama_lengkap = validateNama(form.nama_lengkap) || ''
  errors.nisn = validateNISN(form.nisn) || ''
  errors.no_wa = validateNoWA(form.no_wa) || ''
  return !errors.nama_lengkap && !errors.nisn && !errors.no_wa
}

function handleSubmit() {
  if (!validate()) return
  emit('submit', { ...form })
}
</script>
