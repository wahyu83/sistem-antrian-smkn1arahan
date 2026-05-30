<template>
  <div class="max-w-2xl mx-auto px-4 py-8">
    <h1 class="text-2xl font-bold text-gray-800 mb-6">Cek Status Antrian</h1>

    <StatusCek
      :loading="antrianStore.loading"
      :error="antrianStore.error"
      @cek="handleCek"
      @clear-error="antrianStore.clearError()"
    />

    <!-- Status Result -->
    <div v-if="antrianStore.statusData" class="mt-6 card">
      <div class="flex justify-between items-start mb-4">
        <div>
          <p class="text-2xl font-extrabold text-gray-800">{{ antrianStore.statusData.nomor_antrian }}</p>
          <p class="text-sm text-gray-500">{{ antrianStore.statusData.kompetensi }} - Loket {{ antrianStore.statusData.loket }}</p>
        </div>
        <span :class="getStatusBadge(antrianStore.statusData.status)">
          {{ getStatusLabel(antrianStore.statusData.status) }}
        </span>
      </div>

      <div class="bg-gray-50 rounded-lg p-4 space-y-2 text-sm">
        <div class="flex justify-between">
          <span class="text-gray-500">Status</span>
          <span class="font-medium text-gray-700">{{ antrianStore.statusData.status_text }}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">Antrian Sebelum Anda</span>
          <span class="font-bold text-yellow-600">{{ antrianStore.statusData.antrian_sebelum }} orang</span>
        </div>
        <div class="flex justify-between">
          <span class="text-gray-500">Estimasi</span>
          <span class="font-medium text-gray-700">{{ antrianStore.statusData.perkiraan_waktu }}</span>
        </div>
      </div>

      <button
        v-if="antrianStore.statusData.status === 'waiting'"
        @click="startPolling"
        class="btn-outline w-full mt-4 text-sm"
      >
        Auto-refresh Status
      </button>
    </div>
  </div>
</template>

<script setup>
import { onUnmounted } from 'vue'
import { useAntrianStore } from '@/stores/antrianStore'
import StatusCek from '@/components/public/StatusCek.vue'
import { getStatusBadge, getStatusLabel } from '@/utils/formatters'

const antrianStore = useAntrianStore()

onUnmounted(() => {
  antrianStore.stopPolling()
})

async function handleCek({ mode, value }) {
  if (mode === 'nomor') {
    await antrianStore.cekStatusByNomor(value)
  } else {
    await antrianStore.cekStatusByNisn(value)
  }
}

function startPolling() {
  if (antrianStore.statusData?.nomor_antrian) {
    antrianStore.startPolling(antrianStore.statusData.nomor_antrian)
  }
}
</script>
