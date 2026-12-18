import { reactive } from 'vue'
import { api } from './api'

export const site = reactive({
  loaded: false,
  config: {
    site_logo_name: 'TendCode',
    site_base_title: 'TendCode',
    site_end_title: 'TendCode_编程笔记',
    site_description: '',
    site_keywords: '',
    site_create_date_info: '',
    site_icp_number: '',
    this_year: new Date().getFullYear(),
    site_github: 'https://github.com/Hopetree',
  },
  menuLinks: [],
})

export const sidebar = reactive({
  loaded: false,
  loading: false,
  stats: { article: 0, subject: 0, tag: 0, note: 0 },
  categories: [],
  tags: [],
  hot: [],
})

export const admin = reactive({
  checked: false,
  user: null,
})

export async function loadSite(force = false) {
  if (site.loaded && !force) return site
  try {
    const [config, menuLinks] = await Promise.all([api.get('/site/config'), api.get('/menu-links')])
    Object.assign(site.config, config)
    site.menuLinks = menuLinks || []
    site.loaded = true
  } catch (e) {
    console.error('load site failed', e)
  }
  return site
}

export async function loadSidebar(force = false) {
  if (sidebar.loaded && !force) return sidebar
  if (sidebar.loading) return sidebar
  sidebar.loading = true
  try {
    const data = await api.get('/site/sidebar')
    sidebar.stats = data.stats || sidebar.stats
    sidebar.categories = data.categories || []
    sidebar.tags = data.tags || []
    sidebar.hot = data.hot || []
    sidebar.loaded = true
  } catch (e) {
    console.error('load sidebar failed', e)
  } finally {
    sidebar.loading = false
  }
  return sidebar
}

export async function ensureAdmin() {
  if (admin.checked) return admin.user
  try {
    admin.user = await api.get('/admin/me')
  } catch {
    admin.user = null
  }
  admin.checked = true
  return admin.user
}
