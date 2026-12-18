import { ref } from 'vue'

export const isDark = ref(false)

function getCookie(name) {
  const m = document.cookie.match(new RegExp('(?:^|; )' + name + '=([^;]*)'))
  return m ? decodeURIComponent(m[1]) : null
}

function setCookie(name, value, days = 3) {
  const expires = new Date(Date.now() + days * 864e5).toUTCString()
  document.cookie = `${name}=${encodeURIComponent(value)}; expires=${expires}; path=/`
}

function applyTheme() {
  let link = document.getElementById('theme-css-dark')
  if (isDark.value) {
    if (!link) {
      link = document.createElement('link')
      link.type = 'text/css'
      link.id = 'theme-css-dark'
      link.rel = 'stylesheet'
      link.href = '/static/blog/css/night.css?v=20261213.01'
      document.head.appendChild(link)
    }
  } else if (link) {
    link.remove()
  }
}

export function initTheme() {
  const saved = getCookie('toggleTheme')
  if (saved === 'dark') {
    isDark.value = true
  } else if (saved === 'light') {
    isDark.value = false
  } else {
    const hour = new Date().getHours()
    isDark.value = hour < 6 || hour > 18
  }
  applyTheme()
}

export function toggleTheme() {
  if (isDark.value) {
    setCookie('toggleTheme', 'light')
    isDark.value = false
  } else {
    setCookie('toggleTheme', 'dark')
    isDark.value = true
  }
  applyTheme()
}
