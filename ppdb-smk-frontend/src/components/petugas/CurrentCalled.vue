<template>
  <div class="card bg-yellow-50 border-yellow-200">
    <h3 class="font-semibold text-gray-800 mb-3 flex items-center gap-2">
      <svg class="w-5 h-5 text-yellow-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.536 8.464a5 5 0 010 7.072m2.828-9.9a9 9 0 010 12.728M5.586 15.536a5 5 0 001.414 1.414m0 0l-2.828 2.828a5 5 0 010-7.072L5.586 15.536z" />
      </svg>
      Sedang Dilayani
    </h3>

    <div v-if="!current" class="text-center py-6 text-gray-400">
      <p>Tidak ada yang sedang dipanggil</p>
      <button
        @click="$emit('panggil')"
        :disabled="loading"
        class="btn-yellow mt-3 text-sm py-2"
      >
        <span v-if="loading" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin inline-block mr-1"></span>
        Panggil Berikutnya
      </button>
    </div>

    <div v-else class="space-y-3">
      <div class="bg-white rounded-lg p-4">
        <p class="text-2xl font-extrabold text-gray-800">{{ current.nomor_antrian }}</p>
        <p class="font-medium text-gray-700 mt-1">{{ current.nama_lengkap }}</p>
        <p class="text-sm text-gray-500">NISN: {{ current.nisn }}</p>
        <p v-if="current.asal_sekolah" class="text-sm text-gray-500">Asal: {{ current.asal_sekolah }}</p>
      </div>
      <div class="flex gap-2">
        <router-link
          :to="`/petugas/input/${current.id}`"
          class="btn-yellow flex-1 text-center text-sm py-2"
        >
          Input Dokumen
        </router-link>
        <button
          @click="$emit('skip', current.id)"
          class="btn-gray text-sm py-2 px-4"
        >
          Skip
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  current: { type: Object, default: null },
  loading: { type: Boolean, default: false },
})

defineEmits(['panggil', 'skip'])
</script>
