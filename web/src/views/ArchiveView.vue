<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <header class="section-head">
          <div class="section-head__main">
            <h1>文章归档</h1>
          </div>
          <span class="count-pill">共 {{ total }} 篇</span>
        </header>

        <div v-if="groups.length" class="archive">
          <section v-for="yg in groups" :key="yg.year" class="archive-year">
            <header class="archive-year__head">
              <h2>{{ yg.year }}<span>年</span></h2>
              <span class="archive-year__count">{{ yg.count }} 篇</span>
            </header>
            <div class="archive-year__body">
              <div v-for="mg in yg.months" :key="mg.month" class="archive-month">
                <div class="archive-month__label">{{ mg.month }} 月</div>
                <ul class="archive-month__list">
                  <li v-for="item in mg.items" :key="item.id">
                    <router-link class="archive-item" :to="articleLink(item)">
                      <span class="archive-item__date">{{ formatDate(item.created_at, 'md') }}</span>
                      <span class="archive-item__title">{{ item.title }}</span>
                      <AppIcon name="angle-right" />
                    </router-link>
                  </li>
                </ul>
              </div>
            </div>
          </section>
        </div>
        <EmptyState v-else-if="!loading" compact icon="history" title="暂时没有文章" description="归档中还没有已发布的文章。" />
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
import { articleLink, formatDate } from '../utils'
import PageCut from '../components/PageCut.vue'
import Sidebar from '../components/Sidebar.vue'
import EmptyState from '../components/EmptyState.vue'

const route = useRoute()
const router = useRouter()
const articles = ref([])
const total = ref(0)
const pages = ref(0)
const loading = ref(false)
const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))

useMeta({ title: '博客归档，浏览网站所有文章', description: '博客归档，按照年份、月份对整站文章进行归档排序', keywords: '博客归档' })

const groups = computed(() => {
  const years = []
  const yearMap = new Map()
  for (const a of articles.value) {
    const y = (a.created_at || '').slice(0, 4)
    const m = (a.created_at || '').slice(5, 7)
    let yg = yearMap.get(y)
    if (!yg) {
      yg = { year: y, count: 0, months: [], monthMap: new Map() }
      yearMap.set(y, yg)
      years.push(yg)
    }
    let mg = yg.monthMap.get(m)
    if (!mg) {
      mg = { month: parseInt(m, 10), items: [] }
      yg.monthMap.set(m, mg)
      yg.months.push(mg)
    }
    mg.items.push(a)
    yg.count++
  }
  return years
})

async function load() {
  loading.value = true
  try {
    const res = await api.get(`/archive?page=${page.value}&page_size=50`)
    articles.value = res.items || []
    total.value = res.total || 0
    pages.value = res.pages
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}
function goPage(p) {
  router.push({ path: '/archive/', query: { page: p } })
}
watch(page, load, { immediate: true })
</script>
