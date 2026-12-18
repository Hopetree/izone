<template>
  <div v-if="articles.length" class="home-hero">
    <!-- 方案一：编辑精选 · 大图头条 + 侧栏文章列表 -->
    <section v-if="variant === 1" class="hero-featured">
      <router-link v-if="feature" class="hero-featured__main" :to="articleLink(feature)">
        <div class="hero-featured__media">
          <img class="hero-featured__img" :src="mediaUrl(feature.img_link)" :alt="feature.title" loading="eager" @error="fallbackImage" />
        </div>
        <div class="hero-featured__content">
          <span class="category-chip">{{ feature.category?.name || '推荐' }}</span>
          <h2>{{ feature.title }}</h2>
          <p>{{ sliceText(feature.summary, 86) }}</p>
          <div class="hero-featured__meta">
            <span><i class="fa fa-clock-o"></i>{{ naturalTime(feature.created_at) }}</span>
            <span><i class="fa fa-eye"></i>{{ feature.views }} 阅读</span>
          </div>
        </div>
      </router-link>
      <div v-if="sideArticles.length" class="hero-featured__side">
        <router-link v-for="a in sideArticles" :key="a.id" class="hero-side-item" :to="articleLink(a)">
          <div class="hero-side-item__thumb">
            <img :src="mediaUrl(a.img_link)" :alt="a.title" loading="lazy" @error="fallbackImage" />
          </div>
          <div class="hero-side-item__body">
            <span class="hero-side-item__cat">{{ a.category?.name || '文章' }}</span>
            <h3>{{ a.title }}</h3>
            <div class="hero-side-item__meta">
              <span>{{ naturalTime(a.created_at) }}</span>
              <span><i class="fa fa-eye"></i>{{ a.views }}</span>
            </div>
          </div>
        </router-link>
      </div>
    </section>

    <!-- 方案二：三列图文卡片 -->
    <section v-else-if="variant === 2" class="hero-cards">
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

    <!-- 方案三：极简热门榜单 -->
    <section v-else class="hero-ranking">
      <div class="hero-ranking__head">
        <div>
          <span class="eyebrow">TRENDING</span>
          <h2>热门阅读</h2>
        </div>
        <span class="hero-ranking__hint">精选文章 · 点击阅读</span>
      </div>
      <div class="hero-ranking__grid">
        <router-link v-for="(a, idx) in rankArticles" :key="a.id" class="hero-rank-item" :to="articleLink(a)">
          <span class="hero-rank-item__num">{{ String(idx + 1).padStart(2, '0') }}</span>
          <div class="hero-rank-item__body">
            <h3>{{ a.title }}</h3>
            <div class="hero-rank-item__meta">
              <span class="hero-rank-item__cat">{{ a.category?.name || '文章' }}</span>
              <span><i class="fa fa-clock-o"></i>{{ naturalTime(a.created_at) }}</span>
              <span><i class="fa fa-eye"></i>{{ a.views }} 阅读</span>
            </div>
          </div>
          <i class="fa fa-angle-right hero-rank-item__arrow"></i>
        </router-link>
      </div>
    </section>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { mediaUrl, naturalTime, sliceText, articleLink, fallbackImage } from '../utils'

const props = defineProps({
  articles: { type: Array, default: () => [] },
  variant: { type: Number, default: 1 },
})

const feature = computed(() => props.articles[0])
const sideArticles = computed(() => props.articles.slice(1, 4))
const cardArticles = computed(() => props.articles.slice(0, 3))
const rankArticles = computed(() => props.articles.slice(0, 4))
</script>
