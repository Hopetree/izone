<template>
  <div class="container">
    <div class="row">
      <div class="col-lg-8" style="line-height:2">
        <div class="card rounded-6 border-0 p-3 f-16" v-html="bodyHtml"></div>
      </div>
      <div class="col-lg-4">
        <Sidebar />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'

const bodyHtml = ref('')
useMeta({
  title: '关于网站，网站及博主介绍',
  description: '本网站是一个个人技术博客，本着学习和分享的精神，记录编程与运维实践。',
  keywords: '网站About页面,关于网站,关于博主,关于站长',
})

onMounted(async () => {
  try {
    const res = await api.get('/about')
    bodyHtml.value = res.body_html || ''
  } catch (e) {
    console.error(e)
  }
})
</script>
