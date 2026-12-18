import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import { ConfigProvider, App as AntdApp, theme as antdTheme } from 'antd'
import zhCN from 'antd/locale/zh_CN'

const STORAGE_KEY = 'izone_theme'
const VALID = ['light', 'dark', 'system']
const media = typeof window !== 'undefined' && window.matchMedia
  ? window.matchMedia('(prefers-color-scheme: dark)')
  : null

export const THEME_OPTIONS = [
  { value: 'light', label: '亮色' },
  { value: 'dark', label: '暗色' },
  { value: 'system', label: '随系统' },
]

function readStoredMode() {
  let saved = null
  try { saved = localStorage.getItem(STORAGE_KEY) } catch { /* ignore */ }
  if (!VALID.includes(saved)) {
    const m = document.cookie.match(/(?:^|; )toggleTheme=([^;]*)/)
    const old = m ? decodeURIComponent(m[1]) : ''
    saved = old === 'light' || old === 'dark' ? old : 'system'
  }
  return saved
}

const ThemeContext = createContext({ mode: 'system', isDark: false, setMode: () => {} })

export function AdminThemeProvider({ children }) {
  const [mode, setModeState] = useState(readStoredMode)
  const [systemDark, setSystemDark] = useState(media ? media.matches : false)

  useEffect(() => {
    const onMedia = (e) => setSystemDark(e.matches)
    if (media?.addEventListener) media.addEventListener('change', onMedia)
    else if (media?.addListener) media.addListener(onMedia)
    const onStorage = (e) => {
      if (e.key === STORAGE_KEY && VALID.includes(e.newValue)) setModeState(e.newValue)
    }
    window.addEventListener('storage', onStorage)
    return () => {
      if (media?.removeEventListener) media.removeEventListener('change', onMedia)
      else if (media?.removeListener) media.removeListener(onMedia)
      window.removeEventListener('storage', onStorage)
    }
  }, [])

  const isDark = mode === 'dark' || (mode === 'system' && systemDark)

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', isDark ? 'dark' : 'light')
    document.documentElement.setAttribute('data-theme-mode', mode)
  }, [isDark, mode])

  const setMode = (next) => {
    if (!VALID.includes(next)) next = 'system'
    try { localStorage.setItem(STORAGE_KEY, next) } catch { /* ignore */ }
    document.cookie = 'toggleTheme=; path=/; max-age=0'
    setModeState(next)
  }

  const themeConfig = useMemo(() => ({
    algorithm: isDark ? antdTheme.darkAlgorithm : antdTheme.defaultAlgorithm,
    token: {
      colorPrimary: isDark ? '#38bdf8' : '#0ea5e9',
      colorInfo: isDark ? '#38bdf8' : '#0ea5e9',
      colorLink: isDark ? '#38bdf8' : '#0ea5e9',
      colorSuccess: '#10b981',
      colorWarning: '#f59e0b',
      colorError: '#ef4444',
      colorBgBase: isDark ? '#0a1120' : '#f4f6fb',
      colorBgLayout: isDark ? '#0a1120' : '#f4f6fb',
      colorBgContainer: isDark ? '#111d31' : '#ffffff',
      colorBgElevated: isDark ? '#15233a' : '#ffffff',
      colorBorder: isDark ? '#1e2f49' : '#e5e9f2',
      colorBorderSecondary: isDark ? '#1e2f49' : '#e5e9f2',
      colorText: isDark ? '#e7eef8' : '#0f172a',
      colorTextSecondary: isDark ? '#a8b8cd' : '#475569',
      colorTextTertiary: isDark ? '#6d8099' : '#94a3b8',
      colorFillAlter: isDark ? '#15233a' : '#f8fafc',
      borderRadius: 8,
      fontFamily: '-apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif',
    },
    components: {
      Layout: {
        bodyBg: isDark ? '#0a1120' : '#f4f6fb',
        headerBg: isDark ? '#111d31' : '#ffffff',
        siderBg: isDark ? '#111d31' : '#ffffff',
      },
      Menu: {
        itemBg: 'transparent',
        subMenuItemBg: 'transparent',
        itemSelectedBg: isDark ? 'rgba(56, 189, 248, .14)' : '#e0f2fe',
        itemSelectedColor: isDark ? '#7dd3fc' : '#0284c7',
        itemHoverBg: isDark ? '#15233a' : '#f8fafc',
        itemHoverColor: isDark ? '#7dd3fc' : '#0284c7',
      },
      Table: {
        headerBg: isDark ? '#15233a' : '#f8fafc',
      },
    },
  }), [isDark])

  return (
    <ThemeContext.Provider value={{ mode, isDark, setMode }}>
      <ConfigProvider locale={zhCN} theme={themeConfig}>
        <AntdApp>{children}</AntdApp>
      </ConfigProvider>
    </ThemeContext.Provider>
  )
}

export function useAdminTheme() {
  return useContext(ThemeContext)
}
