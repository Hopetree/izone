import { useEffect, useState } from 'react'
import { api } from './api'

let cachedConfig = null
let pending = null

export function loadSiteConfig() {
  if (cachedConfig) return Promise.resolve(cachedConfig)
  if (!pending) {
    pending = api.get('/site/config')
      .then((data) => {
        cachedConfig = data || {}
        return cachedConfig
      })
      .catch(() => {
        cachedConfig = {}
        return cachedConfig
      })
      .finally(() => { pending = null })
  }
  return pending
}

export function useSiteConfig() {
  const [config, setConfig] = useState(cachedConfig || {})
  useEffect(() => {
    let alive = true
    loadSiteConfig().then((data) => {
      if (alive) setConfig(data || {})
    })
    return () => { alive = false }
  }, [])
  useEffect(() => {
    if (config.site_logo_name) {
      document.title = `${config.site_logo_name} 管理后台`
    }
  }, [config.site_logo_name])
  return config
}
