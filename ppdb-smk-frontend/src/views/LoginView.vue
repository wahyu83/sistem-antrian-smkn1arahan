<template>
  <div class="min-h-[80vh] flex items-center justify-center px-4">
    <div class="card max-w-md w-full">
      <div class="text-center mb-6">
        <div class="w-14 h-14 bg-yellow-500 rounded-xl flex items-center justify-center mx-auto mb-3">
          <svg class="w-7 h-7 text-gray-800" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
          </svg>
        </div>
        <h1 class="text-xl font-bold text-gray-800">Login Petugas</h1>
        <p class="text-sm text-gray-500 mt-1">Masuk ke Sistem Antrian</p>
      </div>

      <AlertMessage
        :visible="!!auth.error"
        type="error"
        :message="auth.error"
        @close="auth.clearError()"
      />

      <form @submit.prevent="handleLogin" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Username</label>
          <input
            v-model="username"
            type="text"
            class="input-field"
            placeholder="Masukkan username"
            required
            autocomplete="username"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Password</label>
          <input
            v-model="password"
            type="password"
            class="input-field"
            placeholder="Masukkan password"
            required
            autocomplete="current-password"
          />
        </div>
        <button
          type="submit"
          :disabled="auth.loading"
          class="btn-yellow w-full flex items-center justify-center gap-2"
        >
          <span v-if="auth.loading" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
          <span>{{ auth.loading ? 'Memproses...' : 'Masuk' }}</span>
        </button>
      </form>

      <p class="text-center text-xs text-gray-400 mt-6">
        Hanya untuk petugas loket dan admin yang terdaftar.
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/authStore'
import AlertMessage from '@/components/common/AlertMessage.vue'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()

const username = ref('')
const password = ref('')

async function handleLogin() {
  const success = await auth.login({
    username: username.value,
    password: password.value,
  })
  if (success) {
    const redirect = route.query.redirect || (
      auth.user?.role === 'admin' ? '/admin/kompetensi' : '/petugas'
    )
    router.push(redirect)
  }
}
</script>
