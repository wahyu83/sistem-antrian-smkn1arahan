<template>
  <div class="max-w-7xl mx-auto px-4 py-6">
    <div class="flex justify-between items-center mb-6">
      <div>
        <h1 class="text-2xl font-bold text-gray-800">Dashboard Petugas</h1>
        <p v-if="dashboard?.kompetensi" class="text-sm text-gray-500">
          {{ dashboard.kompetensi.nama }} - Loket {{ dashboard.kompetensi.loket }}
        </p>
      </div>
      <div class="flex items-center gap-3">
        <span class="text-sm text-gray-500">{{ auth.currentUser?.nama_lengkap }}</span>
        <span class="badge-gray">{{ auth.currentUser?.role === 'admin' ? 'Admin' : 'Petugas' }}</span>
      </div>
    </div>

    <AlertMessage
      :visible="!!error"
      type="error"
      :message="error"
      @close="error = ''"
    />

    <AlertMessage
      :visible="!!successMsg"
      type="success"
      :message="successMsg"
      @close="successMsg = ''"
    />

    <LoadingSpinner v-if="loading" text="Memuat dashboard..." />

    <template v-else-if="dashboard">
      <DashboardStats :stats="dashboard.stats" />

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mt-6">
        <div class="lg:col-span-2">
          <CurrentCalled
            :current="current"
            :loading="panggilLoading"
            @panggil="handlePanggil"
            @skip="handleSkip"
          />
          <SkippedList
            v-if="dashboard.skipped_list && dashboard.skipped_list.length > 0"
            class="mt-6"
            :list="dashboard.skipped_list"
            @unskip="handleUnskip"
          />
        </div>
        <div>
          <WaitingList :list="dashboard.waiting_list" />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/authStore'
import antrianService from '@/services/antrianService'
import DashboardStats from '@/components/petugas/DashboardStats.vue'
import WaitingList from '@/components/petugas/WaitingList.vue'
import CurrentCalled from '@/components/petugas/CurrentCalled.vue'
import SkippedList from '@/components/petugas/SkippedList.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import AlertMessage from '@/components/common/AlertMessage.vue'

const auth = useAuthStore()
const dashboard = ref(null)
const loading = ref(true)
const panggilLoading = ref(false)
const error = ref('')
const successMsg = ref('')
let polling = null

const current = computed(() => dashboard.value?.current_called)

async function fetchDashboard() {
  try {
    const res = await antrianService.petugasDashboard()
    dashboard.value = res.data.data
  } catch (err) {
    error.value = err.response?.data?.message || 'Gagal mengambil dashboard'
  } finally {
    loading.value = false
  }
}

async function handlePanggil() {
  panggilLoading.value = true
  error.value = ''
  try {
    const res = await antrianService.panggil()
    await fetchDashboard()
    successMsg.value = `Memanggil antrian: ${res.data.data?.nomor_antrian}`
  } catch (err) {
    error.value = err.response?.data?.message || 'Gagal memanggil'
  } finally {
    panggilLoading.value = false
  }
}

async function handleSkip(id) {
  if (!confirm('Yakin ingin melewati antrian ini?')) return
  try {
    await antrianService.skip(id)
    await fetchDashboard()
    successMsg.value = 'Antrian dilewati'
  } catch (err) {
    error.value = err.response?.data?.message || 'Gagal skip'
  }
}

async function handleUnskip(id) {
  if (!confirm('Proses ulang antrian ini?')) return
  try {
    await antrianService.unskip(id)
    await fetchDashboard()
    successMsg.value = 'Antrian dikembalikan ke daftar menunggu'
  } catch (err) {
    error.value = err.response?.data?.message || 'Gagal mengembalikan antrian'
  }
}

onMounted(() => {
  fetchDashboard()
  polling = setInterval(fetchDashboard, 10000)
})

onUnmounted(() => {
  if (polling) clearInterval(polling)
})
</script>
