<template>
  <nav class="bg-gray-800 text-white shadow-lg sticky top-0 z-50">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex justify-between items-center h-16">
        <router-link to="/" class="flex items-center gap-3 shrink-0">
          <div class="w-9 h-9 bg-yellow-500 rounded-lg flex items-center justify-center">
            <svg class="w-5 h-5 text-gray-800" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4" />
            </svg>
          </div>
          <div>
            <span class="text-lg font-bold text-yellow-400">Sistem Antrian</span>
            <span class="hidden sm:inline text-gray-400 text-sm ml-1">{{ setting.schoolName }}</span>
          </div>
        </router-link>

        <div class="hidden md:flex items-center gap-1">
          <router-link
            to="/"
            class="px-3 py-2 rounded-md text-sm font-medium transition-colors"
            :class="[$route.name === 'home' ? 'bg-gray-700 text-yellow-400' : 'text-gray-300 hover:bg-gray-700 hover:text-white']"
          >
            Beranda
          </router-link>
          <router-link
            to="/cek-status"
            class="px-3 py-2 rounded-md text-sm font-medium transition-colors"
            :class="[$route.name === 'cek-status' ? 'bg-gray-700 text-yellow-400' : 'text-gray-300 hover:bg-gray-700 hover:text-white']"
          >
            Cek Status
          </router-link>
          <router-link
            to="/monitor"
            class="px-3 py-2 rounded-md text-sm font-medium transition-colors"
            :class="[$route.name === 'monitor' ? 'bg-gray-700 text-yellow-400' : 'text-gray-300 hover:bg-gray-700 hover:text-white']"
          >
            Monitor
          </router-link>

          <template v-if="auth.isLoggedIn">
            <router-link
              v-if="auth.isPetugas"
              to="/petugas"
              class="px-3 py-2 rounded-md text-sm font-medium transition-colors"
              :class="[$route.path.startsWith('/petugas') ? 'bg-gray-700 text-yellow-400' : 'text-gray-300 hover:bg-gray-700 hover:text-white']"
            >
              Dashboard
            </router-link>

            <div v-if="auth.isAdmin" class="relative">
              <button
                @click="adminOpen = !adminOpen"
                class="px-3 py-2 rounded-md text-sm font-medium transition-colors inline-flex items-center gap-1"
                :class="[$route.path.startsWith('/admin') ? 'bg-gray-700 text-yellow-400' : 'text-gray-300 hover:bg-gray-700 hover:text-white']"
              >
                Admin
                <svg class="w-3 h-3 transition-transform" :class="adminOpen ? 'rotate-180' : ''" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                </svg>
              </button>
              <div v-if="adminOpen" class="absolute top-full left-0 mt-1 w-48 bg-white rounded-lg shadow-lg border border-gray-200 py-1 z-50">
                <router-link
                  to="/admin/kompetensi"
                  @click="adminOpen = false"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-yellow-50 hover:text-yellow-600"
                >
                  Kompetensi
                </router-link>
                <router-link
                  to="/admin/users"
                  @click="adminOpen = false"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-yellow-50 hover:text-yellow-600"
                >
                  Petugas
                </router-link>
                <router-link
                  to="/admin/laporan"
                  @click="adminOpen = false"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-yellow-50 hover:text-yellow-600"
                >
                  Laporan
                </router-link>
                <router-link
                  to="/admin/settings"
                  @click="adminOpen = false"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-yellow-50 hover:text-yellow-600"
                >
                  Pengaturan
                </router-link>
              </div>
            </div>

            <button
              @click="handleLogout"
              class="ml-2 px-3 py-2 rounded-md text-sm font-medium text-gray-300 hover:bg-red-600 hover:text-white transition-colors"
            >
              Keluar
            </button>
          </template>
          <template v-else>
            <router-link
              to="/login"
              class="ml-3 btn-yellow text-sm py-2 px-4"
            >
              Login
            </router-link>
          </template>
        </div>

        <button
          @click="mobileOpen = !mobileOpen"
          class="md:hidden p-2 rounded-md text-gray-400 hover:bg-gray-700 hover:text-white"
        >
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path v-if="!mobileOpen" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" />
            <path v-else stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>
    </div>

    <div v-if="mobileOpen" class="md:hidden bg-gray-900 border-t border-gray-700">
      <div class="px-4 py-3 space-y-1">
        <router-link to="/" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Beranda</router-link>
        <router-link to="/cek-status" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Cek Status</router-link>
        <router-link to="/monitor" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Monitor</router-link>
        <template v-if="auth.isLoggedIn">
          <router-link v-if="auth.isPetugas" to="/petugas" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Dashboard</router-link>
          <template v-if="auth.isAdmin">
            <router-link to="/admin/kompetensi" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Admin - Kompetensi</router-link>
            <router-link to="/admin/users" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Admin - Petugas</router-link>
            <router-link to="/admin/laporan" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Admin - Laporan</router-link>
            <router-link to="/admin/settings" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium text-gray-300 hover:bg-gray-700 hover:text-white">Admin - Pengaturan</router-link>
          </template>
          <button @click="handleLogout" class="block w-full text-left px-3 py-2 rounded text-base font-medium text-red-400 hover:bg-red-600 hover:text-white">Keluar</button>
        </template>
        <template v-else>
          <router-link to="/login" @click="mobileOpen = false" class="block px-3 py-2 rounded text-base font-medium btn-yellow text-center">Login</router-link>
        </template>
      </div>
    </div>
  </nav>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/authStore'
import { useSettingStore } from '@/stores/settingStore'

const auth = useAuthStore()
const setting = useSettingStore()
const router = useRouter()
const mobileOpen = ref(false)
const adminOpen = ref(false)

onMounted(() => {
  setting.fetch()
})

function handleLogout() {
  auth.logout()
  mobileOpen.value = false
  router.push('/')
}
</script>
