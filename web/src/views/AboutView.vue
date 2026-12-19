<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <header class="section-head">
          <div class="section-head__main">
            <h1>关于本站</h1>
          </div>
          <span v-if="updatedAt" class="section-head__date">{{ formatDate(updatedAt, 'ymd') }}</span>
        </header>
        <article class="article-card">
          <div class="prose" v-html="bodyHtml"></div>
        </article>
      </div>
      <Sidebar />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { formatDate } from '../utils'
import Sidebar from '../components/Sidebar.vue'

const bodyHtml = ref('')
const updatedAt = ref('')
useMeta({
  title: '关于网站，网站及博主介绍',
  description: '本网站是一个个人技术博客，本着学习和分享的精神，记录编程与运维实践。',
  keywords: '网站About页面,关于网站,关于博主,关于站长',
})

onMounted(async () => {
  try {
    const res = await api.get('/about')
    bodyHtml.value = res.body_html || ''
    updatedAt.value = res.updated_at || ''
  } catch (e) {
    console.error(e)
  }
})
</script>
