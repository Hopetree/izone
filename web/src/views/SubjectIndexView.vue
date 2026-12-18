<template>
  <div class="container">
    <div class="row subject-card-list justify-content-center">
      <div v-for="subject in subjects" :key="subject.id" class="col-6 col-sm-4 col-lg-3 col-xl-2 px-lg-2 mb-3">
        <div class="card subject-card">
          <router-link :to="`/subject/${subject.id}/`">
            <img :src="mediaUrl(subject.cover_image)" class="card-img-top" :alt="subject.name" loading="lazy" />
            <div class="card-body" style="height: 7.2rem;">
              <div class="subject-card-title text-center">
                <h5 class="card-title">{{ subject.name }}</h5>
                <small class="subject-article-count">
                  <span class="text-secondary">文章数量：{{ subject.article_count }} 篇</span>
                </small>
              </div>
              <p class="card-text subject-desc">{{ sliceText(subject.description, 24) }}</p>
            </div>
          </router-link>
        </div>
      </div>
    </div>
    <PageCut :page="page" :pages="pages" @change="goPage" />
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { useMeta } from '../meta'
import { mediaUrl, sliceText } from '../utils'
import PageCut from '../components/PageCut.vue'

const route = useRoute()
const router = useRouter()
const subjects = ref([])
const pages = ref(0)
const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))

useMeta({
  title: '专题',
  description: '专题文章列表',
  keywords: '专题,专栏,系列文章',
})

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
