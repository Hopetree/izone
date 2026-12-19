<template>
  <div class="container">
    <div class="narrow-page">
      <header class="section-head">
        <div class="section-head__main">
          <h1>友情链接</h1>
        </div>
        <router-link class="btn btn--primary" to="/friend/add/">
          <AppIcon name="plus" />申请友链
        </router-link>
      </header>

      <div v-if="items.length" class="friend-grid">
        <a v-for="friend in items" :key="friend.id" class="friend-card" :href="friend.home_url" target="_blank" rel="noopener">
          <span class="friend-card__logo">
            <AppIcon name="global" />
            <img v-if="mediaUrl(friend.logo)" :src="mediaUrl(friend.logo)" :alt="friend.name" loading="lazy" @error="fallbackImage" />
          </span>
          <div class="friend-card__info">
            <h3>{{ friend.name }}</h3>
            <p>{{ sliceText(friend.description, 42) }}</p>
          </div>
          <AppIcon name="external-link" class="friend-card__arrow" />
        </a>
      </div>
      <EmptyState v-else compact icon="link" title="暂无友链" description="还没有展示中的友情链接，欢迎提交申请。" />

      <template v-if="hidden.length">
        <header class="section-head section-head--sub">
          <div class="section-head__main">
            <h2>失联友链</h2>
          </div>
        </header>
        <div class="friend-grid friend-grid--muted">
          <div v-for="friend in hidden" :key="friend.id" class="friend-card" :data-href="friend.home_url">
            <span class="friend-card__logo">
            <AppIcon name="global" />
            <img v-if="mediaUrl(friend.logo)" :src="mediaUrl(friend.logo)" :alt="friend.name" loading="lazy" @error="fallbackImage" />
          </span>
            <div class="friend-card__info">
              <h3>{{ friend.name }}</h3>
              <p>{{ friend.not_show_reason || sliceText(friend.description, 42) }}</p>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { mediaUrl, sliceText, fallbackImage } from '../utils'
import EmptyState from '../components/EmptyState.vue'

const items = ref([])
const hidden = ref([])
useMeta({
  title: '友情链接，申请友联',
  description: '友情链接页面，欢迎交换友链',
  keywords: 'friend页面,友情链接,申请友联',
})

onMounted(async () => {
  try {
    const res = await api.get('/friend-links')
    items.value = res.items || []
    hidden.value = res.hidden || []
  } catch (e) {
    console.error(e)
  }
})
</script>
