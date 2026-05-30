<template>
  <div v-if="ticket" class="fixed inset-0 bg-black/60 flex items-center justify-center z-50 p-4" @click.self="$emit('close')">
    <div class="bg-white rounded-2xl shadow-2xl max-w-md w-full overflow-hidden animate-[scaleIn_0.3s_ease]">
      <div class="bg-yellow-400 p-6 text-center">
        <div class="w-16 h-16 mx-auto bg-white rounded-full flex items-center justify-center mb-3 shadow-md">
          <svg class="w-8 h-8 text-yellow-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        </div>
        <h2 class="text-xl font-bold text-gray-800">Antrian Berhasil!</h2>
        <p class="text-sm text-gray-700 mt-1">Simpan nomor antrian Anda</p>
      </div>

      <div class="p-6">
        <div class="bg-gray-50 rounded-xl p-5 text-center border-2 border-dashed border-gray-300 mb-4">
          <p class="text-xs text-gray-500 uppercase tracking-wider mb-1">Nomor Antrian</p>
          <p class="text-3xl font-extrabold text-gray-800 tracking-tight">{{ ticket.nomor_antrian }}</p>
          <div class="flex justify-center gap-3 mt-3 text-sm">
            <span class="badge-yellow">Loket {{ ticket.loket }}</span>
            <span class="badge-gray">Antrian ke-{{ ticket.antrian_ke }}</span>
          </div>
        </div>

        <div class="space-y-2 text-sm mb-5">
          <div class="flex justify-between">
            <span class="text-gray-500">Kompetensi</span>
            <span class="font-medium text-gray-700">{{ ticket.kompetensi }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">No. Antrian</span>
            <span class="font-medium text-gray-700">{{ ticket.nomor_antrian }}</span>
          </div>
        </div>

        <div class="bg-yellow-50 rounded-lg p-3 text-sm text-yellow-800 mb-5">
          <p class="font-medium mb-1">Penting!</p>
          <p>Simpan nomor antrian ini. Gunakan untuk mengecek status antrian Anda.</p>
        </div>

        <div class="flex flex-col gap-2">
          <button @click="handlePrint" class="btn-green w-full flex items-center justify-center gap-2">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 17h2a2 2 0 002-2v-4a2 2 0 00-2-2H5a2 2 0 00-2 2v4a2 2 0 002 2h2m2 4h6a2 2 0 002-2v-4a2 2 0 00-2-2H9a2 2 0 00-2 2v4a2 2 0 002 2zm8-12V5a2 2 0 00-2-2H9a2 2 0 00-2 2v4h10z" />
            </svg>
            Cetak Bukti Antrian
          </button>
          <button @click="$emit('cekStatus')" class="btn-yellow w-full">
            Cek Status Antrian
          </button>
          <button @click="$emit('close')" class="btn-gray w-full">
            Tutup
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import settingService from '@/services/settingService'

const props = defineProps({
  ticket: { type: Object, default: null },
})

defineEmits(['close', 'cekStatus'])

async function handlePrint() {
  let settings = {}
  try {
    const res = await settingService.getAll()
    settings = res.data.data
  } catch {
    settings = { school_name: 'Sistem Antrian', school_year: '', school_address: '' }
  }

  const now = new Date()
  const dateStr = now.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })
  const timeStr = now.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })

  const win = window.open('', '_blank', 'width=320,height=600')
  if (!win) return

  win.document.write(`
    <!DOCTYPE html>
    <html>
    <head><title>Bukti Antrian</title>
    <style>
      * { margin: 0; padding: 0; box-sizing: border-box; }
      body {
        font-family: 'Courier New', monospace;
        font-size: 12px;
        line-height: 1.5;
        width: 80mm;
        margin: 0 auto;
        padding: 4mm;
        color: #000;
        background: #fff;
      }
      .receipt { width: 100%; }
      .center { text-align: center; }
      .divider { border-top: 1px dashed #000; margin: 2mm 0; }
      .bold { font-weight: bold; }
      .big { font-size: 22px; font-weight: bold; }
      .huge { font-size: 32px; font-weight: bold; letter-spacing: 2px; }
      .mb { margin-bottom: 2mm; }
      .mt { margin-top: 2mm; }
      .row { display: flex; justify-content: space-between; }
      table { width: 100%; border-collapse: collapse; }
      td { padding: 1mm 0; }
      @media print {
        body { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
      }
    </style>
    </head>
    <body>
    <div class="receipt">
      <div class="center mb">
        <div class="bold" style="font-size:14px">${escapeHtml(settings.school_name || 'Sistem Antrian')}</div>
        <div style="font-size:10px">${escapeHtml(settings.school_address || '')}</div>
        <div class="bold mt" style="font-size:11px">${escapeHtml(settings.school_year || '')}</div>
      </div>
      <div class="divider"></div>
      <div class="center mt mb">
        <div style="font-size:10px">BUKTI ANTRIAN</div>
        <div class="huge mt">${escapeHtml(props.ticket.nomor_antrian)}</div>
      </div>
      <div class="divider"></div>
      <table class="mt mb">
        <tr><td>Kompetensi</td><td class="bold">${escapeHtml(props.ticket.kompetensi)}</td></tr>
        <tr><td>Loket</td><td class="bold">${escapeHtml(props.ticket.loket)}</td></tr>
        <tr><td>Antrian ke</td><td class="bold">${props.ticket.antrian_ke}</td></tr>
      </table>
      <div class="divider"></div>
      <div class="center mt mb">
        <div style="font-size:10px">${dateStr}</div>
        <div style="font-size:10px">${timeStr}</div>
      </div>
      <div class="divider"></div>
      <div class="center mt" style="font-size:10px">
        <p>Harap menunggu di depan loket</p>
        <p class="bold mt">${escapeHtml(props.ticket.loket)}</p>
        <p class="mt">Gunakan nomor ini untuk</p>
        <p>cek status antrian</p>
      </div>
      <div class="divider"></div>
      <div class="center mt" style="font-size:9px">
        <p>Terima kasih</p>
      </div>
    </div>
    <script>
      window.onload = function() { window.print(); setTimeout(function(){ window.close(); }, 500); };
    <\/script>
    </body>
    </html>
  `)
  win.document.close()
}

function escapeHtml(str) {
  const div = document.createElement('div')
  div.textContent = str
  return div.innerHTML
}
</script>

<style scoped>
@keyframes scaleIn {
  from { transform: scale(0.9); opacity: 0; }
  to { transform: scale(1); opacity: 1; }
}
</style>
