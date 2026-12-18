<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <div class="hero-switch">
          <span class="hero-switch__label"><i class="fa fa-sliders"></i>首页推荐位方案预览</span>
          <div class="hero-switch__tabs">
            <button v-for="opt in heroOptions" :key="opt.id" type="button"
                    class="hero-switch__tab" :class="{ 'is-active': heroVariant === opt.id }"
                    @click="setHero(opt.id)">{{ opt.label }}</button>
          </div>
        </div>
        <HomeHero :articles="heroArticles" :variant="heroVariant" />
        <div class="hero-caption">
          <span class="hero-caption__line"></span>
          <span>{{ heroCurrent.desc }}</span>
          <span class="hero-caption__line"></span>
        </div>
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

const heroOptions = [
  { id: 1, label: '方案一 · 编辑精选', desc: '大图头条 + 右侧精选文章列表，兼顾视觉冲击与信息量' },
  { id: 2, label: '方案二 · 图文卡片', desc: '三列图文卡片，结构均衡，更适合多篇文章并列展示' },
  { id: 3, label: '方案三 · 热门榜单', desc: '极简文字榜单，突出标题与阅读数据，内容优先' },
]
const heroVariant = computed(() => {
  const n = parseInt(route.query.hero || '1', 10)
  return [1, 2, 3].includes(n) ? n : 1
})
const heroCurrent = computed(() => heroOptions.find((o) => o.id === heroVariant.value) || heroOptions[0])
const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))
const sort = computed(() => (route.query.sort === 'views' ? 'views' : 'top'))

useMeta({
  title: () => site.config.site_base_title,
  description: () => site.config.site_description,
  keywords: () => site.config.site_keywords,
})

function setHero(id) {
  router.replace({ path: '/', query: { ...route.query, hero: id } })
}

async function load() {
  loading.value = true
  try {
    const [res, heroRes] = await Promise.all([
      api.get(`/articles?page=${page.value}&page_size=10&sort=${sort.value}`),
      api.get(`/articles?page=1&page_size=4&sort=${sort.value}`),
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
