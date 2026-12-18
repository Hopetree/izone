<template>
  <div class="container">
    <div class="row">
      <div class="col-lg-8">
        <div class="card border-0 rounded-6 mb-3">
          <div class="card-body f-16 archive">
            <ul v-if="groups.length" class="pl-4">
              <li v-for="yg in groups" :key="yg.year">
                {{ yg.year }} 年 (共 {{ yg.count }} 篇)
                <ul class="pl-2">
                  <li v-for="mg in yg.months" :key="mg.month">
                    {{ mg.month }} 月
                    <ul class="pl-4">
                      <li v-for="item in mg.items" :key="item.id">
                        <router-link :to="articleLink(item)">{{ formatDate(item.created_at, 'md') }}&nbsp;&nbsp;{{ item.title }}</router-link>
                      </li>
                    </ul>
                  </li>
                </ul>
              </li>
            </ul>
            <p v-else-if="!loading" class="mb-0">暂时没有文章!</p>
          </div>
        </div>
        <PageCut :page="page" :pages="pages" @change="goPage" />
      </div>
      <div class="col-lg-4 d-none d-lg-block">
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
import { articleLink, formatDate } from '../utils'
import PageCut from '../components/PageCut.vue'
import Sidebar from '../components/Sidebar.vue'

const route = useRoute()
const router = useRouter()
const articles = ref([])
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
