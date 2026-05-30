<template>
  <div class="max-w-2xl mx-auto px-4 py-6">
    <h1 class="text-2xl font-bold text-gray-800 mb-6">Pengaturan</h1>

    <AlertMessage :visible="!!error" type="error" :message="error" @close="error = ''" />
    <AlertMessage :visible="!!success" type="success" :message="success" @close="success = ''" />

    <LoadingSpinner v-if="loading" text="Memuat pengaturan..." />

    <div v-else class="space-y-6">
      <div class="card">
        <h2 class="text-lg font-semibold text-gray-800 mb-4">Informasi Sekolah</h2>

        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Nama Sekolah</label>
            <input
              v-model="form.school_name"
              type="text"
              class="input"
              placeholder="Nama Sekolah"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Alamat Sekolah</label>
            <textarea
              v-model="form.school_address"
              rows="2"
              class="input"
              placeholder="Alamat Sekolah"
            ></textarea>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Tahun Ajaran</label>
            <input
              v-model="form.school_year"
              type="text"
              class="input"
              placeholder="2026/2027"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Jam Operasional</label>
            <input
              v-model="form.jam_operasional"
              type="text"
              class="input"
              placeholder="08:00 - 16:00 WIB"
            />
          </div>
        </div>
      </div>

      <div class="flex justify-end">
        <button
          @click="handleSave"
          :disabled="saving"
          class="btn-yellow px-6"
        >
          <span v-if="saving" class="inline-flex items-center gap-2">
            <svg class="animate-spin w-4 h-4" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
            </svg>
            Menyimpan...
          </span>
          <span v-else>Simpan</span>
        </button>
      </div>

      <div class="card">
        <h2 class="text-lg font-semibold text-gray-800 mb-4">Ganti Password</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Password Saat Ini</label>
            <input v-model="passForm.current_password" type="password" class="input" placeholder="Password saat ini" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Password Baru</label>
            <input v-model="passForm.new_password" type="password" class="input" placeholder="Minimal 6 karakter" />
          </div>
        </div>
        <AlertMessage :visible="!!passError" type="error" :message="passError" @close="passError = ''" />
        <AlertMessage :visible="!!passSuccess" type="success" :message="passSuccess" @close="passSuccess = ''" />
        <div class="flex justify-end mt-4">
          <button @click="handleChangePassword" :disabled="savingPass" class="btn-yellow px-6 text-sm">
            <span v-if="savingPass">Menyimpan...</span>
            <span v-else>Ganti Password</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import AlertMessage from '@/components/common/AlertMessage.vue'
import settingService from '@/services/settingService'
import authService from '@/services/authService'

const loading = ref(true)
const saving = ref(false)
const error = ref('')
const success = ref('')
const form = reactive({
  school_name: '',
  school_address: '',
  school_year: '',
  jam_operasional: '',
})

const passForm = reactive({ current_password: '', new_password: '' })
const savingPass = ref(false)
const passError = ref('')
const passSuccess = ref('')

onMounted(async () => {
  try {
    const res = await settingService.getAll()
    const data = res.data.data
    form.school_name = data.school_name || ''
    form.school_address = data.school_address || ''
    form.school_year = data.school_year || ''
    form.jam_operasional = data.jam_operasional || ''
  } catch {
    error.value = 'Gagal memuat pengaturan'
  } finally {
    loading.value = false
  }
})

async function handleSave() {
  saving.value = true
  error.value = ''
  success.value = ''
  try {
    const keys = ['school_name', 'school_address', 'school_year', 'jam_operasional']
    for (const key of keys) {
      await settingService.update(key, form[key])
    }
    success.value = 'Pengaturan berhasil disimpan'
  } catch {
    error.value = 'Gagal menyimpan pengaturan'
  } finally {
    saving.value = false
  }
}

async function handleChangePassword() {
  savingPass.value = true
  passError.value = ''
  passSuccess.value = ''
  try {
    await authService.changePassword({
      current_password: passForm.current_password,
      new_password: passForm.new_password,
    })
    passSuccess.value = 'Password berhasil diganti'
    passForm.current_password = ''
    passForm.new_password = ''
  } catch (err) {
    passError.value = err.response?.data?.message || 'Gagal mengganti password'
  } finally {
    savingPass.value = false
  }
}
</script>
