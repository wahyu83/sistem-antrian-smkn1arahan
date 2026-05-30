<template>
  <div>
    <!-- Hero -->
    <section class="bg-gray-800 text-white">
      <div class="max-w-7xl mx-auto px-4 py-16 md:py-24">
        <div class="text-center max-w-3xl mx-auto">
          <div class="inline-flex items-center gap-2 bg-yellow-500/20 text-yellow-400 px-4 py-1.5 rounded-full text-sm font-medium mb-6">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            Tahun Ajaran {{ setting.schoolYear }}
          </div>
          <h1 class="text-4xl md:text-5xl font-extrabold mb-4 leading-tight">
            Pendaftaran
          </h1>
          <p class="text-lg text-gray-300 mb-8 max-w-2xl mx-auto">
            Pilih kompetensi keahlian dan ambil nomor antrian Anda dengan mudah.
          </p>
          <div class="flex flex-wrap justify-center gap-3">
            <router-link to="/cek-status" class="btn-outline bg-transparent border-white text-white hover:bg-white hover:text-gray-800">
              Cek Status Antrian
            </router-link>
            <router-link to="/monitor" class="bg-gray-600 hover:bg-gray-500 text-white font-semibold py-2.5 px-6 rounded-lg transition-all">
              Monitor Antrian
            </router-link>
          </div>
        </div>
      </div>
    </section>

    <!-- Kompetensi Cards -->
    <section class="max-w-7xl mx-auto px-4 py-12">
      <div class="text-center mb-10">
        <h2 class="text-2xl md:text-3xl font-bold text-gray-800">Pilih Kompetensi Keahlian</h2>
        <p class="text-gray-500 mt-2">Pilih jurusan yang diminati untuk mengambil nomor antrian</p>
      </div>

      <LoadingSpinner v-if="kompetensiStore.loading" text="Memuat data kompetensi..." />

      <div v-else-if="kompetensiStore.error" class="text-center py-8">
        <p class="text-red-500">{{ kompetensiStore.error }}</p>
        <button @click="kompetensiStore.fetchAll()" class="btn-yellow mt-3">Coba Lagi</button>
      </div>

      <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
        <KompetensiCard
          v-for="k in kompetensiStore.list"
          :key="k.id"
          :kompetensi="k"
        />
      </div>
    </section>

    <!-- How it Works -->
    <section class="bg-gray-100 py-12">
      <div class="max-w-7xl mx-auto px-4">
        <h2 class="text-2xl font-bold text-gray-800 text-center mb-10">Cara Menggunakan</h2>
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
          <div class="text-center">
            <div class="w-12 h-12 bg-yellow-500 text-white rounded-full flex items-center justify-center mx-auto mb-3 text-xl font-bold">1</div>
            <h3 class="font-semibold text-gray-800 mb-1">Pilih Jurusan</h3>
            <p class="text-sm text-gray-500">Pilih kompetensi keahlian yang diminati</p>
          </div>
          <div class="text-center">
            <div class="w-12 h-12 bg-yellow-500 text-white rounded-full flex items-center justify-center mx-auto mb-3 text-xl font-bold">2</div>
            <h3 class="font-semibold text-gray-800 mb-1">Isi Data</h3>
            <p class="text-sm text-gray-500">Lengkapi nama, NISN, dan data diri</p>
          </div>
          <div class="text-center">
            <div class="w-12 h-12 bg-yellow-500 text-white rounded-full flex items-center justify-center mx-auto mb-3 text-xl font-bold">3</div>
            <h3 class="font-semibold text-gray-800 mb-1">Dapatkan Nomor</h3>
            <p class="text-sm text-gray-500">Simpan nomor antrian yang diberikan</p>
          </div>
          <div class="text-center">
            <div class="w-12 h-12 bg-yellow-500 text-white rounded-full flex items-center justify-center mx-auto mb-3 text-xl font-bold">4</div>
            <h3 class="font-semibold text-gray-800 mb-1">Tunggu Panggilan</h3>
            <p class="text-sm text-gray-500">Cek status dan tunggu dipanggil ke loket</p>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useKompetensiStore } from '@/stores/kompetensiStore'
import { useSettingStore } from '@/stores/settingStore'
import KompetensiCard from '@/components/public/KompetensiCard.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const kompetensiStore = useKompetensiStore()
const setting = useSettingStore()

onMounted(() => {
  kompetensiStore.fetchAll()
})
</script>
