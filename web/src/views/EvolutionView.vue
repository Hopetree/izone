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

    <section v-if="platforms.length > 1 || models.length > 1" class="panel evolution-filter-card">
      <div v-if="platforms.length > 1" class="evolution-filter-row">
        <span class="evolution-filter-label">输出平台</span>
        <div class="evolution-filter-options">
          <button type="button" class="evolution-chip" :class="{ 'is-active': !selectedPlatform }" @click="selectedPlatform = ''">全部</button>
          <button
            v-for="item in platforms"
            :key="item"
            type="button"
            class="evolution-chip"
            :class="{ 'is-active': selectedPlatform === item }"
            @click="selectedPlatform = item"
          >{{ item }}</button>
        </div>
      </div>
      <div v-if="models.length > 1" class="evolution-filter-row">
        <span class="evolution-filter-label">输出模型</span>
        <div class="evolution-filter-options">
          <button type="button" class="evolution-chip" :class="{ 'is-active': !selectedModel }" @click="selectedModel = ''">全部</button>
          <button
            v-for="item in models"
            :key="item"
            type="button"
            class="evolution-chip"
            :class="{ 'is-active': selectedModel === item }"
            @click="selectedModel = item"
          >{{ item }}</button>
        </div>
      </div>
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
      :icon="selectedPlatform || selectedModel ? 'search' : 'experiment'"
      :title="selectedPlatform || selectedModel ? '没有符合条件的作品' : '暂未上传模型进化史作品'"
      :description="selectedPlatform || selectedModel ? '可以切换输出平台或输出模型查看其它作品。' : '后台创建并上传作品后会展示在这里。'"
    >
      <button v-if="selectedPlatform || selectedModel" type="button" class="btn btn--primary" @click="clearFilters">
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
const selectedPlatform = ref('')
const selectedModel = ref('')
const brokenCovers = ref({})

useMeta({
  title: '模型进化史',
  description: '记录不同时间、不同输出平台与不同模型生成的单文件 HTML 作品，支持在线打开对比模型能力与同题表现',
  keywords: '大模型,模型进化史,HTML,AI Demo,DeepSeek',
})

const evolutionEnabled = computed(() => siteEvolutionEnabled(site.config))
const platforms = computed(() => [...new Set(works.value.map((w) => w.platform).filter(Boolean))].sort())
const models = computed(() => [...new Set(works.value.map((w) => w.model).filter(Boolean))].sort())
const filteredWorks = computed(() =>
  works.value.filter(
    (w) =>
      (!selectedPlatform.value || w.platform === selectedPlatform.value) &&
      (!selectedModel.value || w.model === selectedModel.value)
  )
)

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
  selectedPlatform.value = ''
  selectedModel.value = ''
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
