<template>
  <section v-if="articles.length" class="hero-cards">
    <router-link v-for="a in cardArticles" :key="a.id" class="hero-card" :to="articleLink(a)">
      <div class="hero-card__cover">
        <img :src="mediaUrl(a.img_link)" :alt="a.title" loading="eager" @error="fallbackImage" />
        <span class="hero-card__cat">{{ a.category?.name || '文章' }}</span>
      </div>
      <div class="hero-card__body">
        <h3>{{ a.title }}</h3>
        <p>{{ sliceText(a.summary, 58) }}</p>
        <div class="hero-card__meta">
          <span><i class="fa fa-clock-o"></i>{{ naturalTime(a.created_at) }}</span>
          <span><i class="fa fa-eye"></i>{{ a.views }} 阅读</span>
        </div>
      </div>
    </router-link>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { mediaUrl, naturalTime, sliceText, articleLink, fallbackImage } from '../utils'

const props = defineProps({
  articles: { type: Array, default: () => [] },
})

const cardArticles = computed(() => props.articles.slice(0, 3))
</script>
