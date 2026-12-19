<template>
  <div class="container">
    <div v-if="notFound" class="state-page">
      <EmptyState
        code="404"
        icon="folder"
        title="分类不存在"
        description="这个文章分类可能已被删除，或者链接地址有误。"
      >
        <router-link class="btn btn--primary" to="/"><AppIcon name="home" />返回首页</router-link>
      </EmptyState>
    </div>
    <div v-else class="page-layout">
      <div class="page-main">
        <header class="section-head">
          <div class="section-head__main">
            <h1>{{ category.name || '文章分类' }}</h1>
            <p v-if="category.description">{{ category.description }}</p>
          </div>
          <span class="count-pill">共 {{ total }} 篇</span>
        </header>
        <div class="list-toolbar">
          <div class="sort-tabs">
            <router-link class="sort-tab" :class="{ 'is-active': sort === 'time' }" :to="{ path: route.path, query: {} }">
              <AppIcon name="bars" />时间排序
            </router-link>
            <router-link class="sort-tab" :class="{ 'is-active': sort === 'views' }" :to="{ path: route.path, query: { sort: 'views' } }">
              <AppIcon name="fire" />热度排序
            </router-link>
          </div>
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
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { useMeta } from '../meta'
import { encodeSlug } from '../utils'
import ArticleList from '../components/ArticleList.vue'
import PageCut from '../components/PageCut.vue'
import Sidebar from '../components/Sidebar.vue'
import EmptyState from '../components/EmptyState.vue'

const route = useRoute()
const router = useRouter()
const category = ref({ name: '', description: '', slug: '' })
const articles = ref([])
const loading = ref(false)
const total = ref(0)
const pages = ref(0)
const notFound = ref(false)

const slug = computed(() => route.params.slug)
const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))
const sort = computed(() => (route.query.sort === 'views' ? 'views' : 'time'))

useMeta({
  title: () => `${category.value.name}_文章分类`,
  description: () => category.value.description,
  keywords: () => category.value.name,
})

async function load() {
  loading.value = true
  try {
    const res = await api.get(`/categories/${encodeURIComponent(slug.value)}?page=${page.value}&page_size=10&sort=${sort.value}`)
    category.value = res.category
    articles.value = res.articles.items || []
    total.value = res.articles.total
    pages.value = res.articles.pages
    notFound.value = false
  } catch (e) {
    if (e.status === 404) notFound.value = true
    articles.value = []
    console.error(e)
  } finally {
    loading.value = false
  }
}

function goPage(p) {
  router.push({ path: route.path, query: { ...route.query, page: p } })
}

watch(() => [slug.value, page.value, sort.value], load, { immediate: true })
</script>
