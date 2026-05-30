<template>
  <div class="max-w-4xl mx-auto px-4 py-6">
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold text-gray-800">Kelola Petugas</h1>
      <button @click="openCreate" class="btn-yellow text-sm">+ Tambah Petugas</button>
    </div>

    <AlertMessage :visible="!!error" type="error" :message="error" @close="error = ''" />
    <AlertMessage :visible="!!success" type="success" :message="success" @close="success = ''" />

    <LoadingSpinner v-if="loading" text="Memuat data..." />

    <div v-else-if="users.length === 0" class="text-center py-12 text-gray-400">
      Belum ada petugas
    </div>

    <div v-else class="card overflow-hidden !p-0">
      <table class="w-full text-sm">
        <thead>
          <tr class="bg-gray-50 border-b border-gray-200">
            <th class="text-left py-3 px-4 font-semibold text-gray-600">Username</th>
            <th class="text-left py-3 px-4 font-semibold text-gray-600">Nama Lengkap</th>
            <th class="text-left py-3 px-4 font-semibold text-gray-600">Role</th>
            <th class="text-left py-3 px-4 font-semibold text-gray-600">Kompetensi</th>
            <th class="text-center py-3 px-4 font-semibold text-gray-600">Aksi</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id" class="border-b border-gray-100 hover:bg-gray-50">
            <td class="py-3 px-4 font-medium">{{ u.username }}</td>
            <td class="py-3 px-4">{{ u.nama_lengkap }}</td>
            <td class="py-3 px-4">
              <span :class="u.role === 'admin' ? 'badge-yellow' : 'badge-blue'">{{ u.role === 'admin' ? 'Admin' : 'Petugas' }}</span>
            </td>
            <td class="py-3 px-4 text-gray-500">{{ getKompetensiName(u.kompetensi_id) }}</td>
            <td class="py-3 px-4">
              <div v-if="u.id !== 1" class="flex justify-center gap-1">
                <button @click="openReset(u)" class="text-xs px-2 py-1 rounded bg-blue-100 text-blue-700 hover:bg-blue-200">Reset Pass</button>
                <button @click="handleDelete(u)" class="text-xs px-2 py-1 rounded bg-red-100 text-red-700 hover:bg-red-200">Hapus</button>
              </div>
              <span v-else class="text-xs text-gray-400">Admin Utama</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create / Reset Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/60 flex items-center justify-center z-50 p-4" @click.self="closeModal">
      <div class="bg-white rounded-2xl shadow-2xl max-w-md w-full p-6">
        <h2 class="text-lg font-bold text-gray-800 mb-4">
          {{ mode === 'create' ? 'Tambah Petugas' : 'Reset Password' }}
        </h2>

        <AlertMessage :visible="!!modalError" type="error" :message="modalError" @close="modalError = ''" />

        <div class="space-y-4">
          <template v-if="mode === 'create'">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Username</label>
              <input v-model="form.username" type="text" class="input" placeholder="Username" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Nama Lengkap</label>
              <input v-model="form.nama_lengkap" type="text" class="input" placeholder="Nama Lengkap" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Password</label>
              <input v-model="form.password" type="text" class="input" placeholder="Minimal 6 karakter" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Kompetensi</label>
              <select v-model="form.kompetensi_id" class="input" required>
                <option :value="null">Pilih Kompetensi</option>
                <option v-for="k in kompetensiList" :key="k.id" :value="k.id">{{ k.nama }}</option>
              </select>
            </div>
          </template>

          <template v-else>
            <p class="text-sm text-gray-600">
              Reset password untuk <strong>{{ selectedUser?.username }}</strong>
            </p>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Password Baru</label>
              <input v-model="form.password" type="text" class="input" placeholder="Minimal 6 karakter" />
            </div>
          </template>
        </div>

        <div class="flex justify-end gap-2 mt-6">
          <button @click="closeModal" class="btn-gray text-sm">Batal</button>
          <button @click="handleSubmit" :disabled="submitting" class="btn-yellow text-sm">
            <span v-if="submitting">Menyimpan...</span>
            <span v-else>{{ mode === 'create' ? 'Simpan' : 'Reset' }}</span>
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
import userService from '@/services/userService'
import { useKompetensiStore } from '@/stores/kompetensiStore'

const kompetensiStore = useKompetensiStore()
const users = ref([])
const kompetensiList = ref([])
const loading = ref(true)
const error = ref('')
const success = ref('')
const showModal = ref(false)
const mode = ref('create')
const selectedUser = ref(null)
const modalError = ref('')
const submitting = ref(false)

const form = reactive({
  username: '',
  nama_lengkap: '',
  password: '',
  kompetensi_id: null,
})

onMounted(async () => {
  await fetchData()
  await kompetensiStore.fetchAll()
  kompetensiList.value = kompetensiStore.list
})

async function fetchData() {
  loading.value = true
  try {
    const res = await userService.getAll()
    users.value = res.data.data || []
  } catch {
    error.value = 'Gagal memuat data'
  } finally {
    loading.value = false
  }
}

function getKompetensiName(id) {
  if (!id) return '-'
  const k = kompetensiList.value.find((k) => k.id === id)
  return k ? k.nama : '-'
}

function openCreate() {
  mode.value = 'create'
  selectedUser.value = null
  form.username = ''
  form.nama_lengkap = ''
  form.password = ''
  form.kompetensi_id = null
  modalError.value = ''
  showModal.value = true
}

function openReset(user) {
  mode.value = 'reset'
  selectedUser.value = user
  form.password = ''
  modalError.value = ''
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  selectedUser.value = null
}

async function handleSubmit() {
  submitting.value = true
  modalError.value = ''
  try {
    if (mode.value === 'create') {
      if (!form.username || !form.nama_lengkap || !form.password) {
        modalError.value = 'Semua field wajib diisi'
        submitting.value = false
        return
      }
      await userService.create({
        username: form.username,
        nama_lengkap: form.nama_lengkap,
        password: form.password,
        role: 'petugas_loket',
        kompetensi_id: form.kompetensi_id,
      })
      success.value = 'Petugas berhasil ditambahkan'
    } else {
      if (!form.password || form.password.length < 6) {
        modalError.value = 'Password minimal 6 karakter'
        submitting.value = false
        return
      }
      await userService.resetPassword(selectedUser.value.id, form.password)
      success.value = 'Password berhasil direset'
    }
    closeModal()
    await fetchData()
  } catch (err) {
    modalError.value = err.response?.data?.message || 'Gagal menyimpan'
  } finally {
    submitting.value = false
  }
}

async function handleDelete(user) {
  if (!confirm(`Hapus petugas "${user.username}"?`)) return
  try {
    await userService.delete(user.id)
    success.value = 'Petugas berhasil dihapus'
    await fetchData()
  } catch (err) {
    error.value = err.response?.data?.message || 'Gagal menghapus'
  }
}
</script>
