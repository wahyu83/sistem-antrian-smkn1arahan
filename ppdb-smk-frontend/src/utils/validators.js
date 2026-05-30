export function validateNISN(nisn) {
  if (!nisn) return 'NISN wajib diisi'
  if (!/^\d{10}$/.test(nisn)) return 'NISN harus 10 digit angka'
  return null
}

export function validateNama(nama) {
  if (!nama) return 'Nama wajib diisi'
  if (nama.length < 3) return 'Nama minimal 3 karakter'
  return null
}

export function validateNoWA(no) {
  if (!no) return null
  if (!/^08\d{8,12}$/.test(no)) return 'Format nomor WA tidak valid (contoh: 08123456789)'
  return null
}
