<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <HomeHero :articles="heroArticles" />
        <div class="list-toolbar">
          <div class="sort-tabs">
            <router-link class="sort-tab" :class="{ 'is-active': sort === 'top' }" :to="{ path: '/', query: {} }">
              <AppIcon name="bars" />时间排序
            </router-link>
            <router-link class="sort-tab" :class="{ 'is-active': sort === 'views' }" :to="{ path: '/', query: { sort: 'views' } }">
              <AppIcon name="fire" />热度排序
            </router-link>
          </div>
          <span class="list-toolbar__count">共 {{ total }} 篇文章</span>
        </div>
        <div v-if="loading" class="loading-block">加载中...</div>
        <template v-else>
          <ArticleList :articles="articles" show-top-badge />
          <PageCut :page="page" :pages="pages" @change="goPage" />
        </template>
      </div>
      <Sidebar />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { site } from '../state'
import { useMeta } from '../meta'
import HomeHero from '../components/HomeHero.vue'
import ArticleList from '../components/ArticleList.vue'
import PageCut from '../components/PageCut.vue'
import Sidebar from '../components/Sidebar.vue'

const route = useRoute()
const router = useRouter()
const articles = ref([])
const heroArticles = ref([])
const loading = ref(false)
const total = ref(0)
const pages = ref(0)

const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))
const sort = computed(() => (route.query.sort === 'views' ? 'views' : 'top'))

useMeta({
  title: () => site.config.site_base_title,
  description: () => site.config.site_description,
  keywords: () => site.config.site_keywords,
})

async function load() {
  loading.value = true
  try {
    const [res, heroRes] = await Promise.all([
      api.get(`/articles?page=${page.value}&page_size=10&sort=${sort.value}`),
      api.get(`/articles?page=1&page_size=3&sort=${sort.value}`),
    ])
    heroArticles.value = heroRes.items || []
    const heroIds = new Set(heroArticles.value.map((a) => a.id))
    const items = res.items || []
    articles.value = page.value === 1 ? items.filter((a) => !heroIds.has(a.id)) : items
    total.value = res.total
    pages.value = res.pages
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function goPage(p) {
  if (p === '...') return
  router.push({ path: '/', query: { ...route.query, page: p } })
}

watch(() => [page.value, sort.value], load)

onMounted(load)
</script>
