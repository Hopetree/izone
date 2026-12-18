<template>
  <div class="container">
    <div class="row">
      <div class="col-lg-8">
        <div class="description bg-white px-3 pt-3 pb-1">
          <p class="float-right mb-0">共<span class="mx-2 text-info">{{ total }}</span>篇</p>
          <h1 class="f-17"><strong>文章分类：{{ category.name }}</strong></h1>
          <p class="f-16">{{ category.description }}</p>
        </div>
        <div class="text-secondary font-weight-bold py-3 f-15 choice">
          <router-link class="pb-2" :class="{ active: sort === 'time' }"
                       :to="{ path: route.path, query: {} }">
            <i class="fa fa-bars mr-1"></i>时间排序
          </router-link>
          <router-link class="pb-2 ml-4" :class="{ active: sort === 'views' }"
                       :to="{ path: route.path, query: { sort: 'views' } }">
            <i class="fa fa-fire mr-1"></i>热度排序
          </router-link>
        </div>
        <div v-if="loading" class="text-center py-3 text-muted">加载中...</div>
        <template v-else>
          <ArticleList :articles="articles" />
          <PageCut :page="page" :pages="pages" @change="goPage" />
        </template>
      </div>
      <div class="col-lg-4">
        <Sidebar />
      </div>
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
