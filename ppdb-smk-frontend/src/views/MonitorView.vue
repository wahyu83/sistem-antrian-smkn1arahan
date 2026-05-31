<template>
  <div class="min-h-[calc(100vh-4rem)] bg-gray-900 text-white">
    <div class="max-w-7xl mx-auto px-4 py-6">
      <!-- Header -->
      <div class="text-center mb-8">
        <h1 class="text-3xl font-extrabold text-yellow-400">MONITOR ANTRIAN</h1>
        <p class="text-gray-400 mt-1">{{ setting.schoolName }}{{ setting.schoolYear ? ' Tahun Ajaran ' + setting.schoolYear : '' }}</p>
        <div class="text-5xl font-mono text-yellow-300 mt-2" id="clock">{{ waktu }}</div>
      </div>

      <!-- Grid Cards -->
      <div v-if="monitorStore.data.length === 0 && !monitorStore.loading" class="text-center py-20 text-gray-500">
        <svg class="w-16 h-16 mx-auto mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" />
        </svg>
        <p>Belum ada data antrian</p>
      </div>

      <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        <div
          v-for="item in monitorStore.data"
          :key="item.id || item.kode"
          class="bg-gray-800 border border-gray-700 rounded-xl p-5"
          :class="{ 'ring-2 ring-yellow-400': item.current_called }"
        >
          <!-- Header -->
          <div class="flex justify-between items-center mb-4">
            <span
              class="text-xs font-bold px-2.5 py-1 rounded"
              :style="{ backgroundColor: item.warna || '#eab308', color: '#fff' }"
            >
              {{ item.kode }}
            </span>
            <span class="text-xs text-gray-400">Loket {{ item.loket }}</span>
          </div>

          <!-- Current Called -->
          <div class="mb-4">
            <p class="text-xs text-gray-500 uppercase tracking-wider mb-1">Sekarang</p>
            <p v-if="item.current_called" class="text-center bg-yellow-400/10 border border-yellow-400/30 rounded-lg py-3">
              <span class="text-2xl font-extrabold text-yellow-400">{{ item.current_nomor }}</span>
            </p>
            <p v-else class="text-center bg-gray-700 rounded-lg py-3 text-gray-500 text-sm">
              -
            </p>
          </div>

          <!-- Next Queue -->
          <div class="mb-4">
            <p class="text-xs text-gray-500 uppercase tracking-wider mb-2">Berikutnya</p>
            <div v-if="item.next_queue && item.next_queue.length > 0" class="space-y-1">
              <div
                v-for="(next, idx) in item.next_queue"
                :key="idx"
                class="flex items-center gap-2 bg-gray-700/50 rounded px-3 py-1.5 text-sm"
              >
                <span class="text-gray-400 text-xs">{{ idx + 1 }}.</span>
                <span class="text-gray-300">{{ next }}</span>
              </div>
            </div>
            <p v-else class="text-gray-600 text-sm text-center">-</p>
          </div>

          <!-- Stats -->
          <div class="flex justify-between text-xs pt-3 border-t border-gray-700">
            <span class="text-gray-400">Sisa Kuota</span>
            <span class="font-bold" :class="(item.sisa || 0) === 0 ? 'text-red-400' : 'text-green-400'">
              {{ item.sisa || 0 }}
            </span>
          </div>
          <div class="w-full bg-gray-700 rounded-full h-1.5 mt-2">
            <div
              class="h-1.5 rounded-full transition-all"
              :style="{ width: Math.min(100, ((item.terisi || 0) / (item.kuota || 1) * 100)) + '%', backgroundColor: item.warna || '#eab308' }"
            ></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useMonitorStore } from '@/stores/monitorStore'
import { useSettingStore } from '@/stores/settingStore'

const monitorStore = useMonitorStore()
const setting = useSettingStore()
const waktu = ref('')

let clockInterval = null

function updateClock() {
  const now = new Date()
  const h = String(now.getHours()).padStart(2, '0')
  const m = String(now.getMinutes()).padStart(2, '0')
  const s = String(now.getSeconds()).padStart(2, '0')
  waktu.value = `${h}:${m}:${s}`
}

onMounted(() => {
  monitorStore.startPolling(5000)
  updateClock()
  clockInterval = setInterval(updateClock, 1000)
})

onUnmounted(() => {
  monitorStore.stopPolling()
  if (clockInterval) clearInterval(clockInterval)
})
</script>
