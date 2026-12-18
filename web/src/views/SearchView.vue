<template>
  <div class="container">
    <div class="row">
      <div class="col-lg-8">
        <div class="description bg-white px-3 pt-3 pb-1 mb-1 mb-sm-2 mb-md-3">
          <p class="float-right mb-0">共<span class="mx-2 text-info">{{ total }}</span>篇</p>
          <h1 class="f-17"><strong>当前搜索：{{ query }}</strong></h1>
          <p class="f-16">网站全文搜索功能，将文章标题和内容进行索引，搜索返回标题或者内容中包含关键词的文章。</p>
        </div>
        <div v-if="loading" class="text-center py-3 text-muted">搜索中...</div>
        <div v-else-if="query" class="summary-list">
          <div v-for="item in items" :key="item.id" class="article-block">
            <div class="media mb-1 mb-sm-2 p-2 p-lg-3">
              <div class="align-self-center rounded-6 mr-2 mr-lg-3 w-25 modal-open">
                <router-link :to="articleLink(item)">
                  <img class="w-100 article-img" :src="mediaUrl(item.img_link)" :alt="item.title" loading="lazy" />
                </router-link>
              </div>
              <div class="media-body">
                <div class="text-muted mb-2 f-12">
                  <i class="fa fa-user-o mr-1"></i><span>{{ item.author_name || 'Hopetree' }}</span>
                  <span class="ml-2"><i class="fa fa-calendar-times-o ml-2 mr-1"></i>{{ naturalTime(item.created_at) }}</span>
                </div>
                <h2 class="mt-0 font-weight-bold text-info f-17">
                  <router-link :to="articleLink(item)" v-html="item.title_html"></router-link>
                </h2>
                <p class="d-none d-sm-block mb-2 f-15" v-html="item.snippet_html"></p>
                <p class="d-block d-sm-none mb-2 f-15" v-html="item.snippet_html"></p>
                <div class="text-muted mb-0 f-12">
                  <router-link v-if="item.category" class="cate" :to="`/category/${encodeSlug(item.category.slug)}/`">
                    <i class="fa fa-book mr-1"></i>{{ item.category.name }}
                  </router-link>
                  <span><i class="fa fa-eye ml-2 mr-1"></i>{{ item.views }}</span>
                </div>
              </div>
            </div>
          </div>
          <div v-if="!items.length" class="p-3 mt-3 article-block"><p class="mb-0">暂时没有文章!</p></div>
        </div>
        <PageCut :page="page" :pages="pages" @change="goPage" />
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
import { mediaUrl, naturalTime, articleLink, encodeSlug } from '../utils'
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
