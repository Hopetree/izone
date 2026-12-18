import { watchEffect } from 'vue'
import { site } from './state'
import { setMeta } from './utils'

function resolve(v) {
  if (typeof v === 'function') return v()
  if (v && typeof v === 'object' && 'value' in v) return v.value
  return v
}

export function useMeta({ title, description, keywords }) {
  watchEffect(() => {
    const t = resolve(title)
    const end = site.config.site_end_title || ''
    document.title = t ? `${t}_${end}` : end || t || 'izone'
    const desc = resolve(description)
    const kw = resolve(keywords)
    setMeta('description', desc || site.config.site_description || '')
    setMeta('keywords', kw || site.config.site_keywords || '')
  })
}
