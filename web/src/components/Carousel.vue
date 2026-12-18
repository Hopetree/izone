<template>
  <div v-if="items.length" id="carouselExampleIndicators" class="carousel slide">
    <ol class="carousel-indicators">
      <li v-for="(item, idx) in items" :key="item.id" :class="{ active: idx === current }"
          @click="go(idx)"></li>
    </ol>
    <div class="carousel-inner">
      <div v-for="(item, idx) in items" :key="item.id" class="carousel-item" :class="{ active: idx === current }">
        <a :href="item.url || '#'">
          <img class="w-100" :src="mediaUrl(item.img_url)" :alt="item.content"
               :loading="idx === 0 ? 'eager' : 'lazy'" decoding="async" />
          <div class="carousel-caption d-none d-md-block py-0">
            <h4 v-if="item.title">{{ item.title }}</h4>
            <h4 v-else>&nbsp;</h4>
            <p v-if="item.content" class="f-14">{{ item.content }}</p>
            <p v-else>&nbsp;</p>
          </div>
        </a>
      </div>
    </div>
    <a class="carousel-control-prev" href="#" role="button" @click.prevent="prev">
      <span class="carousel-control-prev-icon" aria-hidden="true"></span>
      <span class="sr-only">Previous</span>
    </a>
    <a class="carousel-control-next" href="#" role="button" @click.prevent="next">
      <span class="carousel-control-next-icon" aria-hidden="true"></span>
      <span class="sr-only">Next</span>
    </a>
  </div>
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
  if (props.items.length > 1) {
    timer = setInterval(() => next(), 5000)
  }
}
function stop() {
  if (timer) { clearInterval(timer); timer = null }
}
watch(() => props.items, () => { current.value = 0; start() }, { deep: true })
onMounted(start)
onBeforeUnmount(stop)
</script>
