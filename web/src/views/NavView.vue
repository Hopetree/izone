<template>
  <div v-if="siteReady && !navEnabled" class="container">
    <div class="state-page">
      <EmptyState icon="compass" title="当前页面未开放">
        <router-link class="btn btn--primary" to="/"><AppIcon name="home" />返回首页</router-link>
      </EmptyState>
    </div>
  </div>
  <div v-else class="nav-page">
    <div class="container nav-page__inner">
      <div class="nav-hero">
        <div class="nav-hero__main">
          <h1>好收藏就是要分享！</h1>
        </div>
        <div v-if="!loading && !error && nav.total" class="nav-hero__meta">
          <strong>{{ nav.total }}</strong><span>个站点 · {{ categories.length }} 个分类</span>
        </div>
      </div>

      <div class="nav-launch">
        <label class="nav-search-box">
          <AppIcon name="search" />
          <input
            ref="searchInput"
            v-model="keyword"
            type="search"
            placeholder="搜索站点…"
            autocomplete="off"
            aria-label="搜索导航站点"
          />
          <span class="nav-keyhints" aria-hidden="true"><kbd>/</kbd><kbd>⌘ K</kbd></span>
        </label>
      </div>

      <div v-if="!siteReady || loading" class="nav-state">正在加载导航…</div>

      <div v-else-if="error" class="nav-state nav-state--error">
        <p>{{ error }}</p>
        <button type="button" class="nav-state-btn" @click="load"><AppIcon name="reload" />重新加载</button>
      </div>

      <div v-else-if="!nav.total" class="nav-state nav-state--empty">
        <AppIcon name="compass" />
        <h2>暂无导航站点</h2>
        <router-link class="nav-state-btn" to="/">返回首页</router-link>
      </div>

      <div v-else class="nav-layout">
        <aside class="nav-rail" aria-label="导航分类">
          <div class="nav-rail__title">分类</div>
          <button
            v-for="cat in railCategories"
            :key="cat.id"
            type="button"
            class="nav-cat-btn"
            :class="{ 'is-active': activeCategory === cat.id }"
            @click="activeCategory = cat.id"
          >
            <span class="nav-cat-dot" :style="{ background: cat.color }" />
            <span class="nav-cat-name">{{ cat.name }}</span>
            <span class="nav-cat-count">{{ cat.count }}</span>
          </button>
        </aside>

        <div class="nav-content">
          <template v-if="visibleCategories.length">
            <section v-if="showPinned" class="nav-section nav-section--pinned">
              <div class="nav-section-head">
                <h2>常用</h2>
                <span class="nav-section-rule" />
              </div>
              <div class="nav-pin-row">
                <a
                  v-for="link in filteredPinned"
                  :key="link.id"
                  class="nav-pin-card"
                  :href="link.url"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  <NavSiteIcon :link="link" small />
                  <span class="nav-pin-text">
                    <strong>{{ link.name }}</strong>
                    <small>{{ displayDomain(link.url) }}</small>
                  </span>
                </a>
              </div>
            </section>

            <section v-for="cat in visibleCategories" :key="cat.id" class="nav-section">
              <div class="nav-section-head">
                <h2>{{ cat.name }}</h2>
                <span class="nav-section-count">{{ padCount(cat.links.length) }}</span>
                <span class="nav-section-rule" />
              </div>
              <div class="nav-grid">
                <a
                  v-for="link in cat.links"
                  :key="link.id"
                  class="nav-tile"
                  :href="link.url"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  <NavSiteIcon :link="link" />
                  <span class="nav-tile__body">
                    <span class="nav-tile__name">{{ link.name }}</span>
                    <span class="nav-tile__domain">{{ displayDomain(link.url) }}</span>
                    <span class="nav-tile__desc">{{ link.description || '常用站点' }}</span>
                  </span>
                  <span v-if="link.is_pinned" class="nav-tile__star" title="常用推荐" aria-label="常用推荐">★</span>
                  <span v-else class="nav-tile__arrow" aria-hidden="true">↗</span>
                </a>
              </div>
            </section>
          </template>
          <div v-else class="nav-state nav-state--noresult">
            <p>没有找到匹配的站点</p>
            <button type="button" class="nav-state-btn" @click="clearSearch">清空搜索</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import NavSiteIcon from '../components/NavSiteIcon.vue'
import EmptyState from '../components/EmptyState.vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { site, loadSite, siteNavEnabled } from '../state'

const loading = ref(true)
const siteReady = ref(false)
const error = ref('')
const nav = ref({ categories: [], total: 0 })
const keyword = ref('')
const activeCategory = ref('all')
const searchInput = ref(null)

useMeta({
  title: '导航',
  description: '常用网站、工具与文档的统一入口',
  keywords: '导航,常用网站,工具导航,书签',
})

const navEnabled = computed(() => siteNavEnabled(site.config))
const categories = computed(() => nav.value.categories || [])
const allLinks = computed(() => categories.value.flatMap((cat) => cat.links || []))
const filteredPinned = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return allLinks.value.filter((link) => {
    if (!link.is_pinned) return false
    if (activeCategory.value !== 'all' && link.category_id !== activeCategory.value) return false
    if (!kw) return true
    return [link.name, displayDomain(link.url), link.description].some((v) => String(v || '').toLowerCase().includes(kw))
  })
})
const showPinned = computed(() => filteredPinned.value.length > 0 && activeCategory.value === 'all' && !keyword.value.trim())

const railCategories = computed(() => [
  { id: 'all', name: '全部', color: '#38bdf8', count: allLinks.value.length },
  ...categories.value.map((cat) => ({ id: cat.id, name: cat.name, color: cat.color || '#38bdf8', count: (cat.links || []).length })),
])

const visibleCategories = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return categories.value
    .filter((cat) => activeCategory.value === 'all' || cat.id === activeCategory.value)
    .map((cat) => ({
      ...cat,
      links: (cat.links || []).filter((link) => {
        if (!kw) return true
        return [link.name, displayDomain(link.url), link.description].some((v) => String(v || '').toLowerCase().includes(kw))
      }),
    }))
    .filter((cat) => cat.links.length > 0)
})

watch(categories, (list) => {
  if (activeCategory.value !== 'all' && !list.some((cat) => cat.id === activeCategory.value)) {
    activeCategory.value = 'all'
  }
})

function padCount(n) {
  return String(n).padStart(2, '0')
}

function displayDomain(url) {
  try {
    const u = new URL(url)
    return u.hostname.replace(/^www\./i, '')
  } catch {
    return String(url || '').replace(/^https?:\/\//i, '').replace(/\/.*$/, '')
  }
}

function clearSearch() {
  keyword.value = ''
  activeCategory.value = 'all'
  nextTick(() => searchInput.value?.focus())
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await api.get('/navigation')
    nav.value = {
      categories: Array.isArray(res?.categories) ? res.categories : [],
      total: Number(res?.total || 0),
    }
  } catch (e) {
    error.value = `导航加载失败：${e.message || e}`
  } finally {
    loading.value = false
  }
}

function onKeydown(e) {
  const el = e.target
  const typing = el && (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.isContentEditable)
  if ((e.key === '/' && !typing) || ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k')) {
    e.preventDefault()
    searchInput.value?.focus()
  } else if (e.key === 'Escape' && keyword.value) {
    keyword.value = ''
  }
}

onMounted(async () => {
  await loadSite()
  siteReady.value = true
  if (navEnabled.value) load()
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))
</script>
