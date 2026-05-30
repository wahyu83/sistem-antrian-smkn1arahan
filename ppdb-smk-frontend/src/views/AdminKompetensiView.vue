<template>
  <div class="max-w-5xl mx-auto px-4 py-6">
    <h1 class="text-2xl font-bold text-gray-800 mb-6">Manajemen Kompetensi</h1>

    <AlertMessage
      :visible="!!error"
      type="error"
      :message="error"
      @close="error = ''"
    />

    <AlertMessage
      :visible="!!success"
      type="success"
      :message="success"
      @close="success = ''"
    />

    <LoadingSpinner v-if="loading" text="Memuat data..." />

    <KompetensiTable
      v-else
      :list="kompetensiStore.list"
      @add="openForm()"
      @edit="openForm"
      @delete="handleDelete"
    />

    <KompetensiForm
      :show="showForm"
      :data="selected"
      :error="formError"
      :submitting="formSubmitting"
      @submit="handleSave"
      @close="closeForm"
      @clear-error="formError = ''"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useKompetensiStore } from '@/stores/kompetensiStore'
import KompetensiTable from '@/components/admin/KompetensiTable.vue'
import KompetensiForm from '@/components/admin/KompetensiForm.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import AlertMessage from '@/components/common/AlertMessage.vue'

const kompetensiStore = useKompetensiStore()
const loading = ref(true)
const error = ref('')
const success = ref('')
const showForm = ref(false)
const selected = ref(null)
const formError = ref('')
const formSubmitting = ref(false)

onMounted(async () => {
  await fetchData()
})

async function fetchData() {
  loading.value = true
  try {
    await kompetensiStore.fetchAllAdmin()
  } catch {
    error.value = 'Gagal mengambil data'
  } finally {
    loading.value = false
  }
}

function openForm(data = null) {
  selected.value = data
  showForm.value = true
  formError.value = ''
}

function closeForm() {
  showForm.value = false
  selected.value = null
}

async function handleSave(formData) {
  formSubmitting.value = true
  formError.value = ''
  try {
    if (formData.id) {
      await kompetensiStore.update(formData.id, formData)
    } else {
      await kompetensiStore.create(formData)
    }
    success.value = formData.id ? 'Kompetensi berhasil diperbarui' : 'Kompetensi berhasil ditambahkan'
    closeForm()
    await fetchData()
  } catch (err) {
    formError.value = err.response?.data?.message || 'Gagal menyimpan'
  } finally {
    formSubmitting.value = false
  }
}

async function handleDelete(item) {
  if (!confirm(`Hapus kompetensi "${item.nama}"?`)) return
  try {
    await kompetensiStore.remove(item.id)
    success.value = 'Kompetensi berhasil dihapus'
    await fetchData()
  } catch (err) {
    error.value = err.response?.data?.message || 'Gagal menghapus'
  }
}
</script>
