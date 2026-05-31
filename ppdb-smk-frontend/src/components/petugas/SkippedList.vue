<template>
  <div class="card">
    <h3 class="font-semibold text-gray-800 mb-4 flex items-center gap-2">
      <svg class="w-5 h-5 text-red-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
      </svg>
      Antrian Terlewat
    </h3>

    <div v-if="!list || list.length === 0" class="text-center py-6 text-gray-400">
      <p>Tidak ada antrian terlewat</p>
    </div>

    <div v-else class="space-y-2 max-h-[400px] overflow-y-auto">
      <div
        v-for="item in list"
        :key="item.id"
        class="flex items-center gap-3 p-3 rounded-lg bg-red-50 border border-red-200"
      >
        <div class="flex-1 min-w-0">
          <p class="font-medium text-gray-800 truncate">{{ item.nama_lengkap }}</p>
          <p class="text-xs text-gray-500">{{ item.nomor_antrian }}</p>
        </div>
        <button
          @click="$emit('unskip', item.id)"
          class="text-xs bg-yellow-500 hover:bg-yellow-600 text-white font-medium py-1.5 px-3 rounded-lg transition-colors"
        >
          Proses Ulang
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  list: { type: Array, default: () => [] },
})

defineEmits(['unskip'])
</script>
