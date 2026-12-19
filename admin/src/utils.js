const LEGACY_DEFAULT_MEDIA = /^(?:\/?media\/)?(?:article|subject|friend)\/default\/default\.png$/i

export function mediaUrl(path) {
  if (!path) return ''
  const raw = String(path).trim()
  if (!raw || LEGACY_DEFAULT_MEDIA.test(raw)) return ''
  if (/^https?:\/\//i.test(raw) || raw.startsWith('/')) return raw
  return '/media/' + raw.replace(/^\/+/, '')
}

export function formatDateTime(str) {
  if (!str) return ''
  const d = new Date(String(str).replace(' ', 'T'))
  if (isNaN(d.getTime())) return str
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}
