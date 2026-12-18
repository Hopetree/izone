import { ref } from 'vue'

const STORAGE_KEY = 'izone_theme'
const VALID = ['light', 'dark', 'system']

export const themeMode = ref('system')
export const isDark = ref(false)

function detectInitialMode() {
  let saved = null
  try { saved = localStorage.getItem(STORAGE_KEY) } catch {}
  if (!VALID.includes(saved)) {
    // 兼容旧版 toggleTheme cookie
    const m = document.cookie.match(/(?:^|; )toggleTheme=([^;]*)/)
    const old = m ? decodeURIComponent(m[1]) : ''
    saved = old === 'dark' || old === 'light' ? old : 'system'
  }
  return saved
}

const media = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null

function resolveDark(mode) {
  if (mode === 'dark') return true
  if (mode === 'light') return false
  return media ? media.matches : false
}

export function applyTheme() {
  isDark.value = resolveDark(themeMode.value)
  document.documentElement.setAttribute('data-theme', isDark.value ? 'dark' : 'light')
  document.documentElement.setAttribute('data-theme-mode', themeMode.value)
}

export function setThemeMode(mode) {
  if (!VALID.includes(mode)) mode = 'system'
  themeMode.value = mode
  try { localStorage.setItem(STORAGE_KEY, mode) } catch {}
  document.cookie = `toggleTheme=${mode === 'system' ? '' : mode}; path=/; max-age=0`
  applyTheme()
}

export function initTheme() {
  themeMode.value = detectInitialMode()
  applyTheme()
  if (media) {
    const onChange = () => {
      if (themeMode.value === 'system') applyTheme()
    }
    if (media.addEventListener) media.addEventListener('change', onChange)
    else if (media.addListener) media.addListener(onChange)
  }
  // 与管理后台（独立 React 应用）共享 localStorage 主题设置
  window.addEventListener('storage', (e) => {
    if (e.key === STORAGE_KEY && VALID.includes(e.newValue)) {
      themeMode.value = e.newValue
      applyTheme()
    }
  })
}
