<template>
  <div class="max-w-4xl mx-auto px-4 py-6">
    <router-link to="/petugas" class="inline-flex items-center gap-1 text-sm text-gray-500 hover:text-yellow-600 mb-6 transition-colors">
      <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
      </svg>
      Kembali ke Dashboard
    </router-link>

    <AlertMessage
      :visible="!!successMsg"
      type="success"
      :message="successMsg"
      @close="successMsg = ''"
    />

    <InputDokumenForm
      :antrian-id="id"
      :error="error"
      :submitting="submitting"
      @submit="handleSubmit"
      @back="$router.push('/petugas')"
      @clear-error="error = ''"
    />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import antrianService from '@/services/antrianService'
import InputDokumenForm from '@/components/petugas/InputDokumenForm.vue'
import AlertMessage from '@/components/common/AlertMessage.vue'

const props = defineProps({
  id: { type: [Number, String], required: true },
})

const router = useRouter()
const error = ref('')
const successMsg = ref('')
const submitting = ref(false)

async function handleSubmit(formData) {
  submitting.value = true
  error.value = ''
  try {
    await antrianService.selesaikan(formData)
    successMsg.value = 'Data berhasil disimpan! Antrian selesai.'
    setTimeout(() => {
      router.push('/petugas')
    }, 1500)
  } catch (err) {
    error.value = err.response?.data?.message || 'Gagal menyimpan data'
  } finally {
    submitting.value = false
  }
}
</script>
