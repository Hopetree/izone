<template>
  <div class="container">
    <header class="section-head">
      <div class="section-head__main">
        <h1>专题专栏</h1>
      </div>
      <span class="count-pill">{{ subjects.length }} 个专题</span>
    </header>
    <div v-if="subjects.length" class="subject-grid">
      <router-link v-for="subject in subjects" :key="subject.id" class="subject-card" :to="`/subject/${subject.id}/`">
        <div class="subject-card__cover">
          <span class="media-placeholder" aria-hidden="true"><AppIcon name="book" /></span>
          <img v-if="mediaUrl(subject.cover_image)" :src="mediaUrl(subject.cover_image)" :alt="subject.name" loading="lazy" @error="fallbackImage" />
        </div>
        <div class="subject-card__body">
          <h3>{{ subject.name }}</h3>
          <div class="subject-card__count">文章数量：{{ subject.article_count }} 篇</div>
          <p>{{ sliceText(subject.description, 42) }}</p>
        </div>
      </router-link>
    </div>
    <EmptyState v-else compact icon="book" title="暂无专题" description="还没有创建专题专栏，稍后再来看看。" />
    <PageCut :page="page" :pages="pages" @change="goPage" />
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { useMeta } from '../meta'
import { mediaUrl, sliceText, fallbackImage } from '../utils'
import PageCut from '../components/PageCut.vue'
import EmptyState from '../components/EmptyState.vue'

const route = useRoute()
const router = useRouter()
const subjects = ref([])
const pages = ref(0)
const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))

useMeta({ title: '专题', description: '专题文章列表', keywords: '专题,专栏,系列文章' })

async function load() {
  try {
    const res = await api.get(`/subjects?page=${page.value}&page_size=100`)
    subjects.value = res.items || []
    pages.value = res.pages
  } catch (e) {
    console.error(e)
  }
}
function goPage(p) {
  router.push({ path: '/subject/', query: { page: p } })
}
watch(page, load, { immediate: true })
</script>
