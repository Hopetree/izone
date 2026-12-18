<template>
  <div class="container">
    <div class="row justify-content-center">
      <div class="col-lg-10">
        <div class="friend-block">
          <h2 class="text-info"><router-link to="/friend/add/">申请友链</router-link></h2>
          <div class="friend-list">
            <a v-for="friend in items" :key="friend.id" :href="friend.home_url" target="_blank" rel="noopener">
              <div class="friend-container" :style="{ backgroundImage: `url(${mediaUrl(friend.logo)})` }">
                <div class="friend-img">
                  <img :src="mediaUrl(friend.logo)" :alt="friend.description" loading="lazy" />
                  <div class="friend-description">{{ sliceText(friend.description, 23) }}</div>
                </div>
                <div class="friend-title"><span>{{ friend.name }}</span></div>
              </div>
            </a>
          </div>
          <template v-if="hidden.length">
            <h2>失联友链</h2>
            <div class="friend-list not-show-friend">
              <a v-for="friend in hidden" :key="friend.id" :data-href="friend.home_url">
                <div class="friend-container" :style="{ backgroundImage: `url(${mediaUrl(friend.logo)})` }">
                  <div class="friend-img">
                    <img :src="mediaUrl(friend.logo)" :alt="friend.description" loading="lazy" />
                    <div class="friend-description">{{ friend.not_show_reason }}</div>
                  </div>
                  <div class="friend-title"><span>{{ friend.name }}</span></div>
                </div>
              </a>
            </div>
            <div class="text-center small" style="color: var(--izone-font-3);">失联友链为之前检测标记的异常友链</div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { mediaUrl, sliceText } from '../utils'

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
