<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <nav class="breadcrumb" aria-label="面包屑">
          <router-link to="/">首页</router-link><span>/</span>
          <router-link to="/subject/">专题</router-link><span>/</span>
          <span class="is-current">{{ subject.name }}</span>
        </nav>
        <article class="panel subject-overview">
          <header class="section-head section-head--inner">
            <div class="section-head__main">
              <span class="eyebrow">SUBJECT</span>
              <h1>{{ subject.name }}</h1>
              <p>{{ subject.description }}</p>
            </div>
            <div class="subject-overview__meta">
              <span class="count-pill">{{ subject.article_count }} 篇文章</span>
              <span class="muted">创建于 {{ formatDate(subject.created_at, 'ymd') }}</span>
            </div>
          </header>
          <div class="topic-list">
            <section v-for="topic in topics" :key="topic.id" class="topic-group">
              <h2 :id="`topic-${topic.id}`">
                <span>{{ topic.name }}</span><em>{{ (topic.articles || []).length }} 篇</em>
              </h2>
              <ul>
                <li v-for="article in topic.articles" :key="article.id">
                  <router-link class="topic-article" :to="articleLink(article)">
                    <span class="topic-article__date">{{ formatDate(article.created_at) }}</span>
                    <span class="topic-article__title">{{ article.title }}</span>
                    <i class="fa fa-angle-right"></i>
                  </router-link>
                </li>
              </ul>
            </section>
          </div>
        </article>
      </div>
      <Sidebar />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import { useMeta } from '../meta'
import { formatDate, articleLink } from '../utils'
import Sidebar from '../components/Sidebar.vue'

const route = useRoute()
const subject = ref({ name: '', description: '', created_at: '', updated_at: '', article_count: 0 })
const topics = ref([])
const id = computed(() => route.params.id)

useMeta({
  title: () => `${subject.value.name}_专题`,
  description: () => subject.value.description,
  keywords: () => subject.value.name,
})

async function load() {
  try {
    const res = await api.get(`/subjects/${encodeURIComponent(id.value)}`)
    subject.value = res.subject
    topics.value = res.topics || []
  } catch (e) {
    console.error(e)
  }
}
watch(id, load, { immediate: true })
</script>
