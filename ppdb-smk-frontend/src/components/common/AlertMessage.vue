<template>
  <div
    v-if="visible"
    class="rounded-lg p-4 mb-4 text-sm font-medium flex items-start gap-3 animate-[fadeIn_0.3s_ease]"
    :class="typeClasses"
  >
    <svg v-if="type === 'success'" class="w-5 h-5 shrink-0 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
    </svg>
    <svg v-else-if="type === 'error'" class="w-5 h-5 shrink-0 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z" />
    </svg>
    <svg v-else class="w-5 h-5 shrink-0 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
    </svg>
    <div class="flex-1">
      <p v-if="title" class="font-semibold mb-0.5">{{ title }}</p>
      <p>{{ message }}</p>
    </div>
    <button @click="$emit('close')" class="shrink-0 ml-2 opacity-60 hover:opacity-100">&times;</button>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  type: { type: String, default: 'info', validator: v => ['success', 'error', 'info', 'warning'].includes(v) },
  message: { type: String, default: '' },
  title: { type: String, default: '' },
  visible: { type: Boolean, default: false },
})

defineEmits(['close'])

const typeClasses = computed(() => ({
  success: 'bg-green-50 text-green-800 border border-green-200',
  error: 'bg-red-50 text-red-800 border border-red-200',
  info: 'bg-blue-50 text-blue-800 border border-blue-200',
  warning: 'bg-yellow-50 text-yellow-800 border border-yellow-200',
}[props.type]))
</script>
