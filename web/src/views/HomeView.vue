<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <Carousel :items="carousels" />
        <div class="list-toolbar">
          <div class="sort-tabs">
            <router-link class="sort-tab" :class="{ 'is-active': sort === 'top' }" :to="{ path: '/', query: {} }">
              <i class="fa fa-bars"></i>时间排序
            </router-link>
            <router-link class="sort-tab" :class="{ 'is-active': sort === 'views' }" :to="{ path: '/', query: { sort: 'views' } }">
              <i class="fa fa-fire"></i>热度排序
            </router-link>
          </div>
          <span class="list-toolbar__count">共 {{ total }} 篇文章</span>
        </div>
        <div v-if="loading" class="loading-block">加载中...</div>
        <template v-else>
          <ArticleList :articles="articles" />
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
import Carousel from '../components/Carousel.vue'
import ArticleList from '../components/ArticleList.vue'
import PageCut from '../components/PageCut.vue'
import Sidebar from '../components/Sidebar.vue'

const route = useRoute()
const router = useRouter()
const articles = ref([])
const carousels = ref([])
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
    const res = await api.get(`/articles?page=${page.value}&page_size=10&sort=${sort.value}`)
    articles.value = res.items || []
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

onMounted(async () => {
  load()
  try {
    carousels.value = await api.get('/carousels')
  } catch (e) {
    console.error(e)
  }
})
</script>
