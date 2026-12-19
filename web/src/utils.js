const LEGACY_DEFAULT_MEDIA = /^(?:\/?media\/)?(?:article|subject|friend)\/default\/default\.png$/i

export function mediaUrl(path) {
  if (!path) return ''
  const raw = String(path).trim()
  if (!raw || LEGACY_DEFAULT_MEDIA.test(raw)) return ''
  if (/^https?:\/\//i.test(raw) || raw.startsWith('/')) return raw
  return '/media/' + raw.replace(/^\/+/, '')
}

function parseDate(str) {
  if (!str) return null
  if (str instanceof Date) return str
  const s = String(str).replace('T', ' ').replace(/-/g, '/')
  const d = new Date(s)
  return isNaN(d.getTime()) ? null : d
}

export function formatDate(str, style = 'cn') {
  const d = parseDate(str)
  if (!d) return str || ''
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  if (style === 'ymd') return `${y}年${d.getMonth() + 1}月${d.getDate()}日`
  if (style === 'md') return `${m}-${day}`
  return `${y}-${m}-${day}`
}

export function formatDateTime(str) {
  const d = parseDate(str)
  if (!d) return str || ''
  const h = String(d.getHours()).padStart(2, '0')
  const mi = String(d.getMinutes()).padStart(2, '0')
  return `${formatDate(d)} ${h}:${mi}`
}

export function naturalTime(str) {
  const d = parseDate(str)
  if (!d) return str || ''
  const diff = Date.now() - d.getTime()
  const sec = Math.floor(diff / 1000)
  if (sec < 0) return formatDate(d)
  if (sec < 60) return '刚刚'
  const min = Math.floor(sec / 60)
  if (min < 60) return `${min} 分钟前`
  const hour = Math.floor(min / 60)
  if (hour < 24) return `${hour} 小时前`
  const day = Math.floor(hour / 24)
  if (day < 30) return `${day} 天前`
  const month = Math.floor(day / 30)
  if (month < 12) return `${month} 个月前`
  const year = Math.floor(day / 365)
  if (year < 3) return `${year} 年前`
  return formatDate(d)
}

export function sliceText(str, len) {
  if (!str) return ''
  const arr = Array.from(String(str))
  if (arr.length <= len) return arr.join('')
  return arr.slice(0, len).join('') + '...'
}

export function encodeSlug(slug) {
  return encodeURIComponent(slug || '')
}

export function articleLink(item) {
  return item?.url || (item?.topic_id ? `/subject/article/${encodeSlug(item.slug)}/` : `/article/${encodeSlug(item.slug)}/`)
}

export function setMeta(name, content) {
  let el = document.head.querySelector(`meta[name="${name}"]`)
  if (!el) {
    el = document.createElement('meta')
    el.setAttribute('name', name)
    document.head.appendChild(el)
  }
  el.setAttribute('content', content || '')
}

export function fallbackImage(event) {
  const img = event?.target
  if (!img || img.dataset.fallbackApplied) return
  img.dataset.fallbackApplied = '1'
  img.style.display = 'none'
  img.setAttribute('aria-hidden', 'true')
}

