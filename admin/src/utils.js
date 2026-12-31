const LEGACY_DEFAULT_MEDIA = /^(?:\/?media\/)?(?:article|subject|friend)\/default\/default\.png$/i

export function mediaUrl(path) {
  if (!path) return ''
  const raw = String(path).trim()
  if (!raw || LEGACY_DEFAULT_MEDIA.test(raw)) return ''
  if (/^https?:\/\//i.test(raw) || raw.startsWith('/')) return raw
  return '/media/' + raw.replace(/^\/+/, '')
}

export function sanitizePreviewHtml(html) {
  const doc = new DOMParser().parseFromString(html || '', 'text/html')
  doc.querySelectorAll('script,style,iframe,object,embed,form,input,button,textarea,select,link,meta,base').forEach((el) => el.remove())
  doc.body.querySelectorAll('*').forEach((el) => {
    for (const attr of Array.from(el.attributes)) {
      const name = attr.name.toLowerCase()
      if (name.startsWith('on')) {
        el.removeAttribute(attr.name)
      } else if ((name === 'href' || name === 'src' || name === 'xlink:href') && /^\s*(javascript|vbscript|data:text\/html):/i.test(attr.value)) {
        el.removeAttribute(attr.name)
      }
    }
  })
  return doc.body.innerHTML
}

export function formatDateTime(str) {
  if (!str) return ''
  const d = new Date(String(str).replace(' ', 'T'))
  if (isNaN(d.getTime())) return str
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}
