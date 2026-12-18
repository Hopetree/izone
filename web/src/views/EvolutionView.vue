<template>
  <div class="container evolution-page">
    <header class="section-head">
      <div class="section-head__main">
        <span class="eyebrow">MODEL EVOLUTION</span>
        <h1>模型进化史</h1>
        <p>记录不同时间、不同大模型生成的单文件 HTML 作品，直观对比模型能力变迁与同题表现。</p>
      </div>
      <span class="count-pill">{{ filteredItems.length }} / {{ items.length }} 个作品</span>
    </header>

    <section class="panel evolution-filter-card">
      <div class="evolution-filter-row">
        <span class="evolution-filter-label">模型</span>
        <div class="evolution-filter-options">
          <button
            type="button"
            class="evolution-chip"
            :class="{ 'is-active': !selectedModel }"
            @click="setFilter('model', '')"
          >全部</button>
          <button
            v-for="model in models"
            :key="model"
            type="button"
            class="evolution-chip"
            :class="{ 'is-active': selectedModel === model }"
            @click="setFilter('model', model)"
          >{{ model }}</button>
        </div>
      </div>
      <div v-if="seriesKeys.length" class="evolution-filter-row">
        <span class="evolution-filter-label">系列</span>
        <div class="evolution-filter-options">
          <button
            type="button"
            class="evolution-chip"
            :class="{ 'is-active': !selectedSeries }"
            @click="setFilter('series', '')"
          >全部</button>
          <button
            v-for="series in seriesKeys"
            :key="series"
            type="button"
            class="evolution-chip"
            :class="{ 'is-active': selectedSeries === series }"
            @click="setFilter('series', series)"
          >{{ seriesLabel(series) }}</button>
        </div>
      </div>
    </section>

    <div v-if="loading" class="loading-block">加载中...</div>

    <div v-else-if="loadError" class="empty-state">
      <p>{{ loadError }}</p>
      <button type="button" class="btn btn--primary" style="margin-top: 14px" @click="load">重新加载</button>
    </div>

    <div v-else-if="filteredItems.length" class="evolution-grid">
      <a
        v-for="item in filteredItems"
        :key="item.slug"
        class="evolution-card"
        :href="artifactUrl(item)"
        target="_blank"
        rel="noopener noreferrer"
        :aria-label="`打开作品 ${item.title}，${item.model}，${item.date}`"
      >
        <div class="evolution-card__cover">
          <span class="evolution-cover-placeholder"><AppIcon name="experiment" /></span>
          <img
            v-if="item.cover"
            :src="coverUrl(item.cover)"
            :alt="`${item.title} 预览图`"
            loading="lazy"
            @error="onCoverError"
          />
          <span class="evolution-card__open"><AppIcon name="external-link" />打开作品</span>
        </div>
        <div class="evolution-card__body">
          <div class="evolution-card__top">
            <span class="evolution-model" :title="item.model">{{ item.model || '未知模型' }}</span>
            <span class="evolution-date"><AppIcon name="calendar-o" />{{ item.date }}</span>
          </div>
          <h2 class="evolution-card__title">{{ item.title }}</h2>
          <p v-if="item.summary" class="evolution-card__summary">{{ item.summary }}</p>
          <div v-if="item.platform || item.skill || seriesLabel(item.series)" class="evolution-meta">
            <span v-if="item.platform"><AppIcon name="desktop" />{{ item.platform }}</span>
            <span v-if="item.skill"><AppIcon name="tool" />{{ item.skill }}</span>
            <span v-if="seriesLabel(item.series)"><AppIcon name="folder" />{{ seriesLabel(item.series) }}</span>
          </div>
          <div v-if="item.tags?.length" class="evolution-tags">
            <span v-for="tag in item.tags" :key="tag" class="tag-pill">{{ tag }}</span>
          </div>
          <div v-if="item.event" class="evolution-event">
            <div class="evolution-event__head">
              <span class="evolution-event__title"><AppIcon name="flag" />{{ item.event.title }}</span>
              <span class="evolution-event__date">{{ item.event.date }}</span>
            </div>
            <p>{{ item.event.description }}</p>
          </div>
          <div class="evolution-card__foot">
            <span>{{ item.note || '单文件 HTML 作品' }}</span>
            <AppIcon name="arrow-right" />
          </div>
        </div>
      </a>
    </div>

    <div v-else class="empty-state empty-state--large">
      <AppIcon name="experiment" />
      <p>没有符合条件的记录</p>
      <button v-if="selectedModel || selectedSeries" type="button" class="btn btn--primary" @click="clearFilters">
        清除筛选
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMeta } from '../meta'

const route = useRoute()
const router = useRouter()
const items = ref([])
const seriesMap = ref({})
const loading = ref(false)
const loadError = ref('')

useMeta({
  title: '模型进化史',
  description: '记录不同时间、不同大模型生成的单文件 HTML Demo，见证模型能力变迁',
  keywords: '大模型,模型进化史,HTML,AI Demo,DeepSeek',
})

const models = computed(() => {
  const values = new Set()
  for (const item of items.value) {
    if (item.model) values.add(item.model)
  }
  return [...values].sort((a, b) => a.localeCompare(b))
})

const seriesKeys = computed(() => {
  const values = new Set()
  for (const item of items.value) {
    if (item.series) values.add(item.series)
  }
  return [...values].sort((a, b) => seriesLabel(a).localeCompare(seriesLabel(b), 'zh'))
})

const selectedModel = computed(() => {
  const value = String(route.query.model || '')
  return models.value.includes(value) ? value : ''
})

const selectedSeries = computed(() => {
  const value = String(route.query.series || '')
  return seriesKeys.value.includes(value) ? value : ''
})

const filteredItems = computed(() =>
  items.value.filter(
    (item) =>
      (!selectedModel.value || item.model === selectedModel.value) &&
      (!selectedSeries.value || item.series === selectedSeries.value)
  )
)

function seriesLabel(key) {
  if (!key) return ''
  return seriesMap.value[key] || key
}

function assetUrl(p) {
  if (!p) return ''
  if (/^https?:\/\//i.test(p) || p.startsWith('/')) return p
  return `/static/${p.replace(/^\/+/, '')}`
}

function coverUrl(path) {
  return assetUrl(path)
}

function artifactUrl(item) {
  return `/evolution/${encodeURIComponent(item.slug)}/`
}

function onCoverError(event) {
  event.target.style.display = 'none'
}

function setFilter(key, value) {
  const query = { ...route.query }
  if (value) query[key] = value
  else delete query[key]
  router.replace({ path: '/evolution/', query })
}

function clearFilters() {
  router.replace({ path: '/evolution/' })
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await fetch('/static/evolution/catalog.json', { cache: 'no-cache' })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    seriesMap.value = data.series || {}
    const list = Array.isArray(data.items) ? data.items.slice() : []
    list.sort((a, b) => {
      const byDate = String(b.date || '').localeCompare(String(a.date || ''))
      return byDate !== 0 ? byDate : String(b.slug || '').localeCompare(String(a.slug || ''))
    })
    items.value = list
  } catch (err) {
    loadError.value = `模型进化史作品清单加载失败：${err.message || err}`
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
