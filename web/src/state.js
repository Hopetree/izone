import { reactive } from 'vue'
import { api } from './api'

export const ui = reactive({
  mobileNavOpen: false,
})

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

export function siteNavEnabled(config = site.config) {
  const v = config?.site_nav_enabled
  return !(v === false || v === 'false' || v === 0 || v === '0')
}

export function siteEvolutionEnabled(config = site.config) {
  const v = config?.site_evolution_enabled
  return !(v === false || v === 'false' || v === 0 || v === '0')
}

export const sidebar = reactive({
  loaded: false,
  loading: false,
  stats: { article: 0, subject: 0, category: 0, tag: 0 },
  categories: [],
  tags: [],
  hot: [],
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
