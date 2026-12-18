<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <header class="section-head">
          <div class="section-head__main">
            <span class="eyebrow">SEARCH</span>
            <h1>{{ query ? `搜索：${query}` : '站内搜索' }}</h1>
            <p>搜索文章标题与正文内容</p>
          </div>
          <span v-if="query" class="count-pill">共 {{ total }} 篇</span>
        </header>
        <div v-if="loading" class="loading-block">搜索中...</div>
        <div v-else-if="query" class="post-list">
          <article v-for="item in items" :key="item.id" class="post-card">
            <router-link class="post-card__cover" :to="articleLink(item)">
              <img class="article-img" :src="mediaUrl(item.img_link)" :alt="item.title" loading="lazy" @error="fallbackImage" />
            </router-link>
            <div class="post-card__body">
              <div class="post-card__meta">
                <span><i class="fa fa-user-o"></i>{{ item.author_name || 'Hopetree' }}</span>
                <span><i class="fa fa-clock-o"></i>{{ naturalTime(item.created_at) }}</span>
              </div>
              <h2 class="post-card__title">
                <router-link :to="articleLink(item)" v-html="item.title_html"></router-link>
              </h2>
              <p class="post-card__summary" v-html="item.snippet_html"></p>
              <div class="post-card__footer">
                <router-link v-if="item.category" class="category-chip"
                             :to="`/category/${encodeSlug(item.category.slug)}/`">{{ item.category.name }}</router-link>
                <span class="meta-item"><i class="fa fa-eye"></i>{{ item.views }} 阅读</span>
              </div>
            </div>
          </article>
          <div v-if="!items.length" class="empty-state">没有找到相关文章</div>
        </div>
        <PageCut :page="page" :pages="pages" @change="goPage" />
      </div>
      <Sidebar />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { useMeta } from '../meta'
import { mediaUrl, naturalTime, articleLink, encodeSlug, fallbackImage } from '../utils'
import PageCut from '../components/PageCut.vue'
import Sidebar from '../components/Sidebar.vue'

const route = useRoute()
const router = useRouter()
const items = ref([])
const total = ref(0)
const pages = ref(0)
const loading = ref(false)
const query = computed(() => (route.query.q || '').toString().trim())
const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))

useMeta({
  title: () => (query.value ? `文章搜索：${query.value}` : '文章搜索'),
  description: () => `文章搜索：${query.value}，网站全文搜索功能`,
  keywords: () => `${query.value},全文搜索`,
})

async function load() {
  if (!query.value) {
    items.value = []
    total.value = 0
    pages.value = 0
    return
  }
  loading.value = true
  try {
    const res = await api.get(`/search?q=${encodeURIComponent(query.value)}&page=${page.value}&page_size=10`)
    items.value = res.items || []
    total.value = res.total
    pages.value = res.pages
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}
function goPage(p) {
  router.push({ path: '/search/', query: { ...route.query, page: p } })
}
watch(() => [query.value, page.value], load, { immediate: true })
</script>
