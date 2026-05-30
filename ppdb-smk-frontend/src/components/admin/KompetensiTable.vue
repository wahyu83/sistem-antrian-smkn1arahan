<template>
  <div class="card">
    <div class="flex justify-between items-center mb-4">
      <h3 class="font-semibold text-gray-800">Daftar Kompetensi Keahlian</h3>
      <button @click="$emit('add')" class="btn-yellow text-sm py-2">
        + Tambah
      </button>
    </div>

    <div class="overflow-x-auto">
      <table class="w-full text-sm">
        <thead>
          <tr class="bg-gray-50 text-left">
            <th class="px-4 py-3 font-medium text-gray-600">Kode</th>
            <th class="px-4 py-3 font-medium text-gray-600">Nama</th>
            <th class="px-4 py-3 font-medium text-gray-600">Kuota</th>
            <th class="px-4 py-3 font-medium text-gray-600">Terisi</th>
            <th class="px-4 py-3 font-medium text-gray-600">Loket</th>
            <th class="px-4 py-3 font-medium text-gray-600">Status</th>
            <th class="px-4 py-3 font-medium text-gray-600">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-gray-50">
            <td class="px-4 py-3">
              <span class="inline-block px-2 py-1 rounded text-xs font-bold text-white" :style="{ backgroundColor: item.warna || '#eab308' }">
                {{ item.kode }}
              </span>
            </td>
            <td class="px-4 py-3 font-medium text-gray-800">{{ item.nama }}</td>
            <td class="px-4 py-3">{{ item.kuota }}</td>
            <td class="px-4 py-3">
              <span :class="item.terisi >= item.kuota ? 'text-red-600 font-medium' : ''">{{ item.terisi }}</span>
            </td>
            <td class="px-4 py-3">{{ item.loket }}</td>
            <td class="px-4 py-3">
              <span :class="item.is_active ? 'badge-green' : 'badge-red'">
                {{ item.is_active ? 'Aktif' : 'Nonaktif' }}
              </span>
            </td>
            <td class="px-4 py-3">
              <div class="flex gap-2">
                <button @click="$emit('edit', item)" class="text-yellow-600 hover:text-yellow-800 text-xs font-medium">Edit</button>
                <button @click="$emit('delete', item)" class="text-red-500 hover:text-red-700 text-xs font-medium">Hapus</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="!list || list.length === 0" class="text-center py-8 text-gray-400">
        Belum ada data kompetensi
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  list: { type: Array, default: () => [] },
})

defineEmits(['add', 'edit', 'delete'])
</script>
