<template>
  <div v-if="siteReady && !evolutionEnabled" class="container">
    <div class="state-page">
      <EmptyState icon="experiment" title="当前页面未开放">
        <router-link class="btn btn--primary" to="/"><AppIcon name="home" />返回首页</router-link>
      </EmptyState>
    </div>
  </div>
  <div v-else class="container evolution-page">
    <header class="section-head">
      <div class="section-head__main">
        <span class="eyebrow">MODEL EVOLUTION</span>
        <h1>模型进化史</h1>
        <p>记录不同时间、不同输出平台与不同模型生成并上传的单文件 HTML 作品，直观对比模型能力与同题表现。</p>
      </div>
      <span class="count-pill">{{ filteredWorks.length }} / {{ works.length }} 个作品</span>
    </header>

    <section v-if="works.length > 1" class="panel evolution-toolbar" aria-label="作品搜索、筛选与排序">
      <label class="evolution-toolbar__search">
        <AppIcon name="search" />
        <input
          v-model="keyword"
          type="search"
          placeholder="搜索作品、平台或模型"
          aria-label="搜索模型进化史作品"
          title="搜索作品标题、平台、模型、创作背景或事件"
          autocomplete="off"
          @keydown.esc="keyword = ''"
        />
        <button
          v-if="keyword"
          type="button"
          class="evolution-toolbar__clear"
          title="清空搜索"
          aria-label="清空搜索"
          @click="keyword = ''"
        >
          <AppIcon name="close" />
        </button>
      </label>

      <label
        v-if="platforms.length > 1"
        class="evolution-toolbar__select evolution-toolbar__select--platform"
        :class="{ 'is-active': selectedPlatform }"
        :title="selectedPlatform || '全部平台'"
      >
        <AppIcon name="desktop" class="evolution-toolbar__select-icon" />
        <select v-model="selectedPlatform" aria-label="按输出平台筛选">
          <option value="">全部平台</option>
          <option v-for="item in platforms" :key="item" :value="item">{{ item }}</option>
        </select>
        <AppIcon name="angle-down" class="evolution-toolbar__select-arrow" />
      </label>

      <label
        v-if="models.length > 1"
        class="evolution-toolbar__select evolution-toolbar__select--model"
        :class="{ 'is-active': selectedModel }"
        :title="selectedModel || '全部模型'"
      >
        <AppIcon name="robot" class="evolution-toolbar__select-icon" />
        <select v-model="selectedModel" aria-label="按输出模型筛选">
          <option value="">全部模型</option>
          <option v-for="item in models" :key="item" :value="item">{{ item }}</option>
        </select>
        <AppIcon name="angle-down" class="evolution-toolbar__select-arrow" />
      </label>

      <label
        class="evolution-toolbar__select evolution-toolbar__select--sort"
        :class="{ 'is-active': sortBy !== 'date-desc' }"
      >
        <AppIcon name="list" class="evolution-toolbar__select-icon" />
        <select v-model="sortBy" aria-label="作品排序方式">
          <option v-for="option in sortOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>
        <AppIcon name="angle-down" class="evolution-toolbar__select-arrow" />
      </label>
    </section>

    <div v-if="loading" class="loading-block">加载中...</div>

    <EmptyState
      v-else-if="loadError"
      compact
      icon="warning"
      title="作品加载失败"
      :description="loadError"
    >
      <button type="button" class="btn btn--primary" @click="load"><AppIcon name="reload" />重新加载</button>
    </EmptyState>

    <div v-else-if="filteredWorks.length" class="evolution-grid">
      <a
        v-for="work in filteredWorks"
        :key="work.id"
        class="evolution-work-card"
        :href="artifactUrl(work)"
        target="_blank"
        rel="noopener noreferrer"
        :aria-label="`打开作品 ${work.title}，${work.model}，${work.work_date}`"
      >
        <div class="evolution-work-cover">
          <img
            v-if="work.cover_image && !brokenCovers[work.id]"
            class="evolution-work-cover__img"
            :src="coverUrl(work.cover_image)"
            :alt="`${work.title} 首屏封面`"
            loading="lazy"
            decoding="async"
            @error="markCoverBroken(work.id)"
          />
          <span v-else class="evolution-work-cover__placeholder" :style="{ '--work-hue': hueFor(work) }">
            <AppIcon name="experiment" />
          </span>
        </div>
        <div class="evolution-work-card__body">
          <div class="evolution-work-card__top">
            <h2 class="evolution-work-card__title">{{ work.title }}</h2>
            <span class="evolution-work-date"><AppIcon name="calendar-o" />{{ work.work_date }}</span>
          </div>
          <div v-if="work.platform || work.model" class="evolution-meta">
            <span v-if="work.platform" :title="work.platform"><AppIcon name="desktop" />{{ work.platform }}</span>
            <span v-if="work.model" class="evolution-meta__model" :title="work.model"><AppIcon name="robot" />{{ work.model }}</span>
          </div>
          <div v-if="work.event_title" class="evolution-event">
            <div class="evolution-event__head">
              <span class="evolution-event__title"><AppIcon name="flag" />{{ work.event_title }}</span>
              <span class="evolution-event__date">{{ work.event_date }}</span>
            </div>
          </div>
          <p class="evolution-work-card__desc">{{ work.description }}</p>
        </div>
      </a>
    </div>

    <EmptyState
      v-else
      :icon="hasActiveFilters ? 'search' : 'experiment'"
      :title="hasActiveFilters ? '没有符合条件的作品' : '暂未上传模型进化史作品'"
      :description="hasActiveFilters ? '可以调整搜索关键词、输出平台或输出模型筛选。' : '后台创建并上传作品后会展示在这里。'"
    >
      <button v-if="hasActiveFilters" type="button" class="btn btn--primary" @click="clearFilters">
        清除筛选
      </button>
    </EmptyState>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import EmptyState from '../components/EmptyState.vue'
import { site, loadSite, siteEvolutionEnabled } from '../state'

const works = ref([])
const loading = ref(true)
const siteReady = ref(false)
const loadError = ref('')
const keyword = ref('')
const selectedPlatform = ref('')
const selectedModel = ref('')
const sortBy = ref('date-desc')
const brokenCovers = ref({})

const sortOptions = [
  { value: 'date-desc', label: '最新发布' },
  { value: 'date-asc', label: '最早发布' },
  { value: 'title', label: '按标题' },
  { value: 'platform', label: '按平台' },
  { value: 'model', label: '按模型' },
]

useMeta({
  title: '模型进化史',
  description: '记录不同时间、不同输出平台与不同模型生成的单文件 HTML 作品，支持在线打开对比模型能力与同题表现',
  keywords: '大模型,模型进化史,HTML,AI Demo,DeepSeek',
})

const evolutionEnabled = computed(() => siteEvolutionEnabled(site.config))
const platforms = computed(() =>
  [...new Set(works.value.map((w) => w.platform).filter(Boolean))].sort((a, b) => compareText(a, b))
)
const models = computed(() =>
  [...new Set(works.value.map((w) => w.model).filter(Boolean))].sort((a, b) => compareText(a, b))
)
const hasActiveFilters = computed(() =>
  Boolean(keyword.value.trim() || selectedPlatform.value || selectedModel.value)
)
const filteredWorks = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  const items = works.value.filter((work) => {
    if (selectedPlatform.value && work.platform !== selectedPlatform.value) return false
    if (selectedModel.value && work.model !== selectedModel.value) return false
    if (!q) return true
    return [
      work.title,
      work.platform,
      work.model,
      work.description,
      work.event_title,
      work.work_date,
      work.event_date,
    ].some((value) => String(value || '').toLowerCase().includes(q))
  })
  switch (sortBy.value) {
    case 'date-asc':
      return items.sort((a, b) => compareByDate(a, b, 'asc'))
    case 'title':
      return items.sort((a, b) => compareText(a.title, b.title) || compareByDate(a, b))
    case 'platform':
      return items.sort((a, b) => compareText(a.platform, b.platform) || compareByDate(a, b))
    case 'model':
      return items.sort((a, b) => compareText(a.model, b.model) || compareByDate(a, b))
    case 'date-desc':
    default:
      return items.sort((a, b) => compareByDate(a, b))
  }
})

function compareText(a, b) {
  return String(a || '').localeCompare(String(b || ''), 'zh-CN', { numeric: true, sensitivity: 'base' })
}

function compareByDate(a, b, direction = 'desc') {
  const order = direction === 'asc' ? 1 : -1
  const dateCompare = String(a.work_date || '').localeCompare(String(b.work_date || '')) * order
  if (dateCompare !== 0) return dateCompare
  return (Number(a.id || 0) - Number(b.id || 0)) * order
}

function artifactUrl(work) {
  return `/evolution/${encodeURIComponent(work.slug)}/`
}

function coverUrl(path) {
  if (!path) return ''
  if (/^https?:\/\//i.test(path) || path.startsWith('/')) return path
  return `/media/${path.replace(/^\/+/, '')}`
}

function markCoverBroken(id) {
  brokenCovers.value = { ...brokenCovers.value, [id]: true }
}

function hueFor(work) {
  return (Number(work.id || 1) * 53) % 360
}

function clearFilters() {
  keyword.value = ''
  selectedPlatform.value = ''
  selectedModel.value = ''
  sortBy.value = 'date-desc'
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api.get('/evolution-works')
    works.value = Array.isArray(res?.items) ? res.items : []
  } catch (err) {
    loadError.value = `模型进化史作品加载失败：${err.message || err}`
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await loadSite()
  siteReady.value = true
  if (evolutionEnabled.value) load()
})
</script>
