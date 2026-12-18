<template>
  <div class="container">
    <h2 class="text-center mb-4">AI 项目展示</h2>
    <div class="row">
      <div v-for="project in projects" :key="project.id" class="col-12 col-md-6 col-lg-3 mb-4">
        <div class="card h-100">
          <img :src="mediaUrl(project.cover_image)" class="card-img-top" :alt="project.name" loading="lazy" />
          <div class="card-body">
            <h5 class="card-title">{{ project.name }}</h5>
            <p class="card-text">{{ project.description }}</p>
          </div>
          <div class="card-footer">
            <a :href="project.link" class="btn btn-primary" target="_blank" rel="noopener">了解更多</a>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { mediaUrl } from '../utils'

const projects = ref([])
useMeta({ title: 'AI 项目展示', description: 'AI 项目展示', keywords: 'AI,项目展示,个人项目,AI项目' })

onMounted(async () => {
  try {
    projects.value = await api.get('/projects')
  } catch (e) {
    console.error(e)
  }
})
</script>
