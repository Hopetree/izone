<template>
  <div v-if="articles && articles.length" class="post-list">
    <article v-for="article in articles" :key="article.id" class="post-card">
      <router-link class="post-card__cover" :to="articleLink(article)">
        <span class="media-placeholder" aria-hidden="true"><AppIcon name="book" /></span>
        <img v-if="mediaUrl(article.img_link)" class="article-img" :src="mediaUrl(article.img_link)" :alt="article.title" loading="lazy" decoding="async" @error="fallbackImage" />
        <span v-if="showTopBadge && article.is_top" class="post-badge"><AppIcon name="thumb-tack" />置顶</span>
      </router-link>
      <div class="post-card__body">
        <div class="post-card__meta">
          <span><AppIcon name="user-o" />{{ article.author_name || 'Hopetree' }}</span>
          <span><AppIcon name="clock-o" />{{ naturalTime(article.created_at) }}</span>
          <span class="post-card__tags">
            <router-link v-for="tag in (article.tags || []).slice(0, 3)" :key="tag.id"
                         :to="`/tag/${encodeSlug(tag.slug)}/`">#{{ tag.name }}</router-link>
          </span>
        </div>
        <h2 class="post-card__title">
          <router-link :to="articleLink(article)">{{ article.title }}</router-link>
        </h2>
        <p class="post-card__summary">{{ sliceText(article.summary, 120) }}</p>
        <div class="post-card__footer">
          <router-link v-if="article.category" class="category-chip"
                       :to="`/category/${encodeSlug(article.category.slug)}/`">
            {{ article.category.name }}
          </router-link>
          <span class="meta-item"><AppIcon name="eye" />{{ article.views }} 阅读</span>
        </div>
      </div>
    </article>
  </div>
  <EmptyState v-else compact icon="file-text" title="暂时没有文章" description="这里还没有发布内容，稍后再来看看。" />
</template>

<script setup>
import EmptyState from './EmptyState.vue'
import { mediaUrl, naturalTime, sliceText, encodeSlug, articleLink, fallbackImage } from '../utils'

defineProps({
  articles: { type: Array, default: () => [] },
  showTopBadge: { type: Boolean, default: false },
})
</script>
