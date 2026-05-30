<template>
  <div class="max-w-2xl mx-auto px-4 py-8">
    <router-link to="/" class="inline-flex items-center gap-1 text-sm text-gray-500 hover:text-yellow-600 mb-6 transition-colors">
      <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
      </svg>
      Kembali ke Beranda
    </router-link>

    <LoadingSpinner v-if="loadingKompetensi" text="Memuat data..." />

    <div v-else-if="kompetensi" class="space-y-6">
      <!-- Kompetensi Info -->
      <div class="card border-t-4" :style="{ borderTopColor: kompetensi.warna || '#eab308' }">
        <div class="flex items-center gap-3 mb-4">
          <div
            class="w-12 h-12 rounded-lg flex items-center justify-center text-white font-bold text-lg"
            :style="{ backgroundColor: kompetensi.warna || '#eab308' }"
          >
            {{ kompetensi.kode }}
          </div>
          <div>
            <h1 class="text-xl font-bold text-gray-800">{{ kompetensi.nama }}</h1>
            <p class="text-sm text-gray-500">Loket {{ kompetensi.loket }}</p>
          </div>
        </div>

        <div class="flex gap-4 text-sm">
          <div class="flex-1 bg-gray-50 rounded-lg p-3 text-center">
            <p class="text-2xl font-bold" :class="sisa === 0 ? 'text-red-500' : 'text-yellow-600'">{{ sisa }}</p>
            <p class="text-gray-500">Kuota Tersisa</p>
          </div>
          <div class="flex-1 bg-gray-50 rounded-lg p-3 text-center">
            <p class="text-2xl font-bold text-gray-700">{{ kompetensi.kuota }}</p>
            <p class="text-gray-500">Total Kuota</p>
          </div>
          <div class="flex-1 bg-gray-50 rounded-lg p-3 text-center">
            <p class="text-2xl font-bold text-gray-700">{{ kompetensi.terisi }}</p>
            <p class="text-gray-500">Terisi</p>
          </div>
        </div>
      </div>

      <!-- Form or Full Alert -->
      <div v-if="sisa === 0" class="card text-center py-10">
        <svg class="w-16 h-16 mx-auto text-red-300 mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4.5c-.77-.833-2.694-.833-3.464 0L3.34 16.5c-.77.833.192 2.5 1.732 2.5z" />
        </svg>
        <h2 class="text-xl font-bold text-gray-800 mb-2">Kuota Penuh</h2>
        <p class="text-gray-500 mb-4">Maaf, kuota untuk kompetensi ini sudah terpenuhi.</p>
        <router-link to="/" class="btn-yellow">Pilih Kompetensi Lain</router-link>
      </div>

      <AmbilAntrianForm
        v-else
        :kompetensi-id="kompetensi.id"
        :loading="antrianStore.loading"
        :error="antrianStore.error"
        @submit="handleAmbil"
        @clear-error="antrianStore.clearError()"
      />
    </div>

    <div v-else class="text-center py-10 text-gray-400">
      <p>Kompetensi tidak ditemukan</p>
      <router-link to="/" class="btn-yellow mt-4 inline-block">Kembali</router-link>
    </div>

    <!-- Ticket Modal -->
    <TiketModal
      :ticket="antrianStore.currentTicket"
      @close="antrianStore.clearTicket()"
      @cek-status="goToCekStatus"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useKompetensiStore } from '@/stores/kompetensiStore'
import { useAntrianStore } from '@/stores/antrianStore'
import AmbilAntrianForm from '@/components/public/AmbilAntrianForm.vue'
import TiketModal from '@/components/public/TiketModal.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const props = defineProps({
  kode: { type: String, required: true },
})

const router = useRouter()
const kompetensiStore = useKompetensiStore()
const antrianStore = useAntrianStore()

const kompetensi = computed(() => kompetensiStore.selected)
const loadingKompetensi = computed(() => kompetensiStore.loading)
const sisa = computed(() => {
  if (!kompetensi.value) return 0
  return Math.max(0, (kompetensi.value.kuota || 0) - (kompetensi.value.terisi || 0))
})

onMounted(() => {
  kompetensiStore.fetchByKode(props.kode)
})

onUnmounted(() => {
  antrianStore.stopPolling()
})

async function handleAmbil(data) {
  const result = await antrianStore.ambilAntrian(data)
  if (result) {
    antrianStore.startPolling(result.data.nomor_antrian)
  }
}

function goToCekStatus() {
  antrianStore.clearTicket()
  router.push('/cek-status')
}
</script>
