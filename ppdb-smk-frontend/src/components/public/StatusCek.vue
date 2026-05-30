<template>
  <div class="card max-w-lg mx-auto">
    <h2 class="text-xl font-bold text-gray-800 mb-4">Cek Status Antrian</h2>

    <div class="flex gap-2 mb-4">
      <button
        @click="mode = 'nomor'"
        class="flex-1 py-2 text-sm font-medium rounded-lg transition-colors"
        :class="mode === 'nomor' ? 'bg-yellow-500 text-white' : 'bg-gray-100 text-gray-600 hover:bg-gray-200'"
      >
        Berdasarkan Nomor
      </button>
      <button
        @click="mode = 'nisn'"
        class="flex-1 py-2 text-sm font-medium rounded-lg transition-colors"
        :class="mode === 'nisn' ? 'bg-yellow-500 text-white' : 'bg-gray-100 text-gray-600 hover:bg-gray-200'"
      >
        Berdasarkan NISN
      </button>
    </div>

    <AlertMessage
      :visible="!!error"
      type="error"
      :message="error"
      @close="emit('clearError')"
    />

    <form @submit.prevent="handleCek" class="space-y-3">
      <div>
        <input
          v-model="inputValue"
          type="text"
          class="input-field"
          :placeholder="mode === 'nomor' ? 'Masukkan nomor antrian (contoh: TKJ-260601-0001)' : 'Masukkan NISN 10 digit'"
        />
      </div>
      <button type="submit" :disabled="loading || !inputValue" class="btn-yellow w-full">
        <span v-if="loading" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin inline-block mr-2"></span>
        Cek Status
      </button>
    </form>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import AlertMessage from '@/components/common/AlertMessage.vue'

defineProps({
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const emit = defineEmits(['cek', 'clearError'])

const mode = ref('nomor')
const inputValue = ref('')

function handleCek() {
  if (!inputValue.value) return
  emit('cek', { mode: mode.value, value: inputValue.value.trim() })
}
</script>
