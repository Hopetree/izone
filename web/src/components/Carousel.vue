<template>
  <section v-if="items.length" class="hero-carousel" @mouseenter="stop" @mouseleave="start">
    <div class="hero-carousel__slides">
      <a
        v-for="(item, idx) in items"
        :key="item.id"
        class="hero-slide"
        :class="{ 'is-active': idx === current }"
        :href="item.url || '#'"
      >
        <img :src="mediaUrl(item.img_url)" :alt="item.content" :loading="idx === 0 ? 'eager' : 'lazy'" decoding="async" />
        <span class="hero-slide__shade"></span>
        <div v-if="item.title || item.content" class="hero-slide__caption">
          <h2 v-if="item.title">{{ item.title }}</h2>
          <p v-if="item.content">{{ item.content }}</p>
        </div>
      </a>
    </div>
    <template v-if="items.length > 1">
      <button type="button" class="hero-arrow hero-arrow--prev" aria-label="上一张" @click.prevent="prev">
        <i class="fa fa-angle-left"></i>
      </button>
      <button type="button" class="hero-arrow hero-arrow--next" aria-label="下一张" @click.prevent="next">
        <i class="fa fa-angle-right"></i>
      </button>
      <div class="hero-dots">
        <button v-for="(item, idx) in items" :key="item.id" type="button" :class="{ 'is-active': idx === current }"
                :aria-label="`第 ${idx + 1} 张`" @click="go(idx)"></button>
      </div>
    </template>
  </section>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { mediaUrl } from '../utils'

const props = defineProps({ items: { type: Array, default: () => [] } })
const current = ref(0)
let timer = null

function go(i) {
  if (!props.items.length) return
  current.value = (i + props.items.length) % props.items.length
}
function prev() { go(current.value - 1) }
function next() { go(current.value + 1) }
function start() {
  stop()
  if (props.items.length > 1) timer = setInterval(() => next(), 5000)
}
function stop() {
  if (timer) { clearInterval(timer); timer = null }
}
watch(() => props.items, () => { current.value = 0; start() }, { deep: true })
onMounted(start)
onBeforeUnmount(stop)
</script>
