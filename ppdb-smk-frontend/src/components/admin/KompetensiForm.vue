<template>
  <div v-if="show" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4" @click.self="$emit('close')">
    <div class="bg-white rounded-xl shadow-2xl max-w-md w-full p-6 animate-[scaleIn_0.2s_ease]">
      <h3 class="text-lg font-bold text-gray-800 mb-4">{{ isEdit ? 'Edit' : 'Tambah' }} Kompetensi</h3>

      <AlertMessage
        :visible="!!error"
        type="error"
        :message="error"
        @close="emit('clearError')"
      />

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Kode *</label>
          <input v-model="form.kode" type="text" maxlength="5" class="input-field" placeholder="Contoh: TKJ" required />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Nama *</label>
          <input v-model="form.nama" type="text" class="input-field" placeholder="Nama kompetensi" required />
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Kuota *</label>
            <input v-model.number="form.kuota" type="number" min="1" class="input-field" required />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Loket *</label>
            <input v-model="form.loket" type="text" class="input-field" placeholder="A1" required />
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Warna</label>
          <div class="flex gap-2">
            <input v-model="form.warna" type="color" class="w-10 h-10 rounded cursor-pointer border" />
            <input v-model="form.warna" type="text" class="input-field flex-1" placeholder="#eab308" />
          </div>
        </div>
        <div class="flex gap-3 pt-2">
          <button type="submit" :disabled="submitting" class="btn-yellow flex-1">
            {{ submitting ? 'Menyimpan...' : 'Simpan' }}
          </button>
          <button type="button" @click="$emit('close')" class="btn-gray">Batal</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { reactive, watch } from 'vue'
import AlertMessage from '@/components/common/AlertMessage.vue'

const props = defineProps({
  show: { type: Boolean, default: false },
  data: { type: Object, default: null },
  error: { type: String, default: '' },
  submitting: { type: Boolean, default: false },
})

const emit = defineEmits(['submit', 'close', 'clearError'])

const isEdit = !!props.data

const form = reactive({
  kode: '',
  nama: '',
  kuota: 36,
  loket: '',
  warna: '#eab308',
  is_active: true,
})

watch(() => props.data, (val) => {
  if (val) {
    form.kode = val.kode || ''
    form.nama = val.nama || ''
    form.kuota = val.kuota || 36
    form.loket = val.loket || ''
    form.warna = val.warna || '#eab308'
    form.is_active = val.is_active ?? true
  } else {
    form.kode = ''
    form.nama = ''
    form.kuota = 36
    form.loket = ''
    form.warna = '#eab308'
    form.is_active = true
  }
}, { immediate: true })

function handleSubmit() {
  emit('submit', { ...form, id: props.data?.id })
}
</script>
