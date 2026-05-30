import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/views/HomeView.vue'),
  },
  {
    path: '/ambil/:kode',
    name: 'ambil-antrian',
    component: () => import('@/views/AmbilAntrianView.vue'),
    props: true,
  },
  {
    path: '/cek-status',
    name: 'cek-status',
    component: () => import('@/views/CekStatusView.vue'),
  },
  {
    path: '/monitor',
    name: 'monitor',
    component: () => import('@/views/MonitorView.vue'),
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { guest: true },
  },
  {
    path: '/petugas',
    name: 'petugas-dashboard',
    component: () => import('@/views/PetugasDashboardView.vue'),
    meta: { requiresAuth: true, role: ['petugas_loket', 'admin'] },
  },
  {
    path: '/petugas/input/:id',
    name: 'petugas-input',
    component: () => import('@/views/InputDokumenView.vue'),
    props: true,
    meta: { requiresAuth: true, role: ['petugas_loket', 'admin'] },
  },
  {
    path: '/admin/kompetensi',
    name: 'admin-kompetensi',
    component: () => import('@/views/AdminKompetensiView.vue'),
    meta: { requiresAuth: true, role: ['admin'] },
  },
  {
    path: '/admin/laporan',
    name: 'admin-laporan',
    component: () => import('@/views/AdminLaporanView.vue'),
    meta: { requiresAuth: true, role: ['admin'] },
  },
  {
    path: '/admin/settings',
    name: 'admin-settings',
    component: () => import('@/views/AdminSettingsView.vue'),
    meta: { requiresAuth: true, role: ['admin'] },
  },
  {
    path: '/admin/users',
    name: 'admin-users',
    component: () => import('@/views/AdminUsersView.vue'),
    meta: { requiresAuth: true, role: ['admin'] },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  const user = JSON.parse(localStorage.getItem('user') || 'null')

  if (to.meta.requiresAuth) {
    if (!token || !user) {
      return next({ name: 'login', query: { redirect: to.fullPath } })
    }
    if (to.meta.role && !to.meta.role.includes(user.role)) {
      return next({ name: user.role === 'admin' ? 'admin-kompetensi' : 'petugas-dashboard' })
    }
  }

  if (to.meta.guest && token) {
    if (user?.role === 'admin') {
      return next({ name: 'admin-kompetensi' })
    }
    return next({ name: 'petugas-dashboard' })
  }

  next()
})

export default router
