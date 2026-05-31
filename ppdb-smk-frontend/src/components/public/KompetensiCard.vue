<template>
  <router-link
    :to="`/ambil/${kompetensi.kode}`"
    class="card group cursor-pointer border-t-4 hover:scale-[1.02]"
    :style="{ borderTopColor: kompetensi.warna || '#eab308' }"
  >
    <div class="flex justify-between items-start mb-3">
      <div class="flex items-center gap-2.5">
        <div
          class="w-10 h-10 rounded-lg flex items-center justify-center text-white font-bold text-sm"
          :style="{ backgroundColor: kompetensi.warna || '#eab308' }"
        >
          {{ kompetensi.kode }}
        </div>
        <div>
          <h3 class="font-semibold text-gray-800 text-sm leading-tight">{{ kompetensi.nama }}</h3>
          <p class="text-xs text-gray-500">Loket {{ kompetensi.loket }}</p>
        </div>
      </div>
      <span
        class="text-xs font-medium px-2.5 py-0.5 rounded-full"
        :class="sisa === 0 ? 'bg-red-100 text-red-700' : 'bg-yellow-100 text-yellow-800'"
      >
        {{ sisa === 0 ? 'Lebih Kuota' : `${sisa} tersisa` }}
      </span>
    </div>

    <div class="w-full bg-gray-200 rounded-full h-2">
      <div
        class="h-2 rounded-full transition-all duration-500"
        :style="{ width: persen + '%', backgroundColor: kompetensi.warna || '#eab308' }"
      ></div>
    </div>
    <div class="flex justify-between text-xs text-gray-500 mt-1.5">
      <span>{{ kompetensi.terisi }} terisi</span>
      <span>{{ kompetensi.kuota }} kuota</span>
      <span v-if="kompetensi.terisi > kompetensi.kuota" class="text-red-500 font-medium">+{{ kompetensi.terisi - kompetensi.kuota }} lebih</span>
    </div>

    <div class="mt-4 flex items-center gap-2 text-yellow-600 group-hover:text-yellow-700 transition-colors">
      <span class="text-sm font-medium">Ambil Antrian</span>
      <svg class="w-4 h-4 transform group-hover:translate-x-1 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7l5 5m0 0l-5 5m5-5H6" />
      </svg>
    </div>
  </router-link>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  kompetensi: { type: Object, required: true },
})

const sisa = computed(() => Math.max(0, (props.kompetensi.kuota || 0) - (props.kompetensi.terisi || 0)))
const persen = computed(() => {
  if (!props.kompetensi.kuota) return 0
  return Math.min(100, ((props.kompetensi.terisi || 0) / props.kompetensi.kuota) * 100)
})
</script>
