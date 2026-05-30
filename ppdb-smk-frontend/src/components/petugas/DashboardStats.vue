<template>
  <div class="grid grid-cols-2 md:grid-cols-5 gap-4">
    <div class="card text-center !p-4">
      <p class="text-3xl font-bold text-yellow-500">{{ stats?.waiting || 0 }}</p>
      <p class="text-xs text-gray-500 mt-1">Menunggu</p>
    </div>
    <div class="card text-center !p-4">
      <p class="text-3xl font-bold text-blue-500">{{ stats?.called || 0 }}</p>
      <p class="text-xs text-gray-500 mt-1">Dipanggil</p>
    </div>
    <div class="card text-center !p-4">
      <p class="text-3xl font-bold text-purple-500">{{ stats?.processing || 0 }}</p>
      <p class="text-xs text-gray-500 mt-1">Diproses</p>
    </div>
    <div class="card text-center !p-4">
      <p class="text-3xl font-bold text-green-500">{{ stats?.done || 0 }}</p>
      <p class="text-xs text-gray-500 mt-1">Selesai</p>
    </div>
    <div class="card text-center !p-4">
      <p class="text-3xl font-bold text-red-500">{{ stats?.skip || 0 }}</p>
      <p class="text-xs text-gray-500 mt-1">Skip</p>
    </div>
  </div>
</template>

<script setup>
defineProps({
  stats: { type: Object, default: () => ({}) },
})
</script>
