export function toDisplay(dateStr) {
  if (!dateStr) return ''
  const parts = dateStr.split('-')
  if (parts.length === 3) return `${parts[2]}/${parts[1]}/${parts[0]}`
  return dateStr
}

export function toStorage(dateStr) {
  if (!dateStr) return ''
  const cleaned = dateStr.replace(/\D/g, '')
  if (cleaned.length === 8) {
    return `${cleaned.slice(4, 8)}-${cleaned.slice(2, 4)}-${cleaned.slice(0, 2)}`
  }
  return dateStr
}

export function maskDateInput(val) {
  const digits = val.replace(/\D/g, '').slice(0, 8)
  if (digits.length >= 5) return `${digits.slice(0, 2)}/${digits.slice(2, 4)}/${digits.slice(4, 8)}`
  if (digits.length >= 3) return `${digits.slice(0, 2)}/${digits.slice(2, 4)}`
  return digits
}
