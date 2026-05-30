<template>
  <footer class="bg-gray-800 text-gray-400 mt-auto">
    <div class="max-w-7xl mx-auto px-4 py-8">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
        <div>
          <div class="flex items-center gap-2 mb-3">
            <div class="w-8 h-8 bg-yellow-500 rounded flex items-center justify-center">
              <svg class="w-4 h-4 text-gray-800" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                  d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4" />
              </svg>
            </div>
            <span class="text-white font-semibold">Sistem Antrian</span>
          </div>
          <p class="text-sm">{{ setting.schoolName || 'Sistem Antrian' }}</p>
        </div>
        <div>
          <h4 class="text-white font-medium mb-3">Navigasi</h4>
          <ul class="space-y-2 text-sm">
            <li><router-link to="/" class="hover:text-yellow-400 transition-colors">Beranda</router-link></li>
            <li><router-link to="/cek-status" class="hover:text-yellow-400 transition-colors">Cek Status</router-link></li>
            <li><router-link to="/monitor" class="hover:text-yellow-400 transition-colors">Monitor Antrian</router-link></li>
            <li><router-link to="/login" class="hover:text-yellow-400 transition-colors">Login Petugas</router-link></li>
          </ul>
        </div>
        <div>
          <h4 class="text-white font-medium mb-3">Informasi</h4>
          <p class="text-sm">Tahun Ajaran {{ setting.schoolYear || '-' }}</p>
          <p class="text-sm mt-1">Jam Operasional: {{ setting.settings.jam_operasional || '08:00 - 16:00 WIB' }}</p>
        </div>
      </div>
      <div class="border-t border-gray-700 mt-6 pt-6 text-center text-sm">
        &copy; {{ new Date().getFullYear() }} Sistem Antrian Pendaftaran by WA-13
      </div>
    </div>
  </footer>
</template>

<script setup>
import { useSettingStore } from '@/stores/settingStore'
const setting = useSettingStore()
</script>
