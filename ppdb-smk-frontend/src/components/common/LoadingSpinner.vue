<template>
  <div class="flex justify-center items-center py-12">
    <div class="flex flex-col items-center gap-3">
      <div class="w-10 h-10 border-4 border-yellow-400 border-t-transparent rounded-full animate-spin"></div>
      <p class="text-gray-500 text-sm">{{ text || 'Memuat...' }}</p>
    </div>
  </div>
</template>

<script setup>
defineProps({
  text: { type: String, default: '' },
})
</script>
