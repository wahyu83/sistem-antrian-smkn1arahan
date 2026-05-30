<template>
  <div class="card">
    <h3 class="font-semibold text-gray-800 mb-4 flex items-center gap-2">
      <svg class="w-5 h-5 text-yellow-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      Daftar Menunggu
    </h3>

    <div v-if="!list || list.length === 0" class="text-center py-8 text-gray-400">
      <svg class="w-12 h-12 mx-auto mb-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" />
      </svg>
      <p>Tidak ada antrian menunggu</p>
    </div>

    <div v-else class="space-y-2 max-h-[500px] overflow-y-auto">
      <div
        v-for="(item, idx) in list"
        :key="item.id"
        class="flex items-center gap-3 p-3 rounded-lg"
        :class="idx === 0 ? 'bg-yellow-50 border border-yellow-200' : 'bg-gray-50'"
      >
        <div class="w-8 h-8 rounded-full bg-gray-200 flex items-center justify-center text-xs font-bold text-gray-600">
          {{ idx + 1 }}
        </div>
        <div class="flex-1 min-w-0">
          <p class="font-medium text-gray-800 truncate">{{ item.nama_lengkap }}</p>
          <p class="text-xs text-gray-500">{{ item.nomor_antrian }}</p>
        </div>
        <span v-if="idx === 0" class="badge-yellow">Berikutnya</span>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  list: { type: Array, default: () => [] },
})
</script>
