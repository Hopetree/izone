export function mediaUrl(path) {
  if (!path) return '/static/blog/img/blog.png'
  if (/^https?:\/\//i.test(path) || path.startsWith('/')) return path
  return '/media/' + path.replace(/^\/+/, '')
}

export function formatDateTime(str) {
  if (!str) return ''
  const d = new Date(String(str).replace(' ', 'T'))
  if (isNaN(d.getTime())) return str
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}
