<template>
  <nav v-if="pages > 1" class="pagination" aria-label="分页">
    <button type="button" class="page-btn page-btn--nav" aria-label="上一页" :disabled="page <= 1" @click="$emit('change', page - 1)">
      <AppIcon name="angle-left" /><span class="page-nav-label">上一页</span>
    </button>
    <template v-for="(item, idx) in visiblePages" :key="idx">
      <span v-if="item === '...'" class="page-ellipsis">…</span>
      <span v-else-if="item === page" class="page-btn is-active">{{ item }}</span>
      <button v-else type="button" class="page-btn" @click="$emit('change', item)">{{ item }}</button>
    </template>
    <button type="button" class="page-btn page-btn--nav" aria-label="下一页" :disabled="page >= pages" @click="$emit('change', page + 1)">
      <span class="page-nav-label">下一页</span><AppIcon name="angle-right" />
    </button>
  </nav>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

const props = defineProps({
  page: { type: Number, default: 1 },
  pages: { type: Number, default: 0 },
})
defineEmits(['change'])

const mobileQuery = typeof window !== 'undefined' ? window.matchMedia('(max-width: 600px)') : null
const isMobile = ref(mobileQuery ? mobileQuery.matches : false)
const visiblePages = computed(() => rangeFor(isMobile.value ? 5 : 7))

function syncMobile(event) {
  isMobile.value = event.matches
}

onMounted(() => {
  if (!mobileQuery) return
  isMobile.value = mobileQuery.matches
  mobileQuery.addEventListener('change', syncMobile)
})

onBeforeUnmount(() => {
  mobileQuery?.removeEventListener('change', syncMobile)
})

function rangeFor(maxLength) {
  const pages = props.pages
  const page = props.page
  if (!pages || pages <= 1) return []
  if (pages <= maxLength) return Array.from({ length: pages }, (_, i) => i + 1)
  const half = Math.floor((maxLength - 2) / 2)
  let start = Math.max(2, page - half)
  let end = Math.min(pages - 1, page + half)
  if (page - half <= 1) end = Math.min(pages - 1, maxLength - 1)
  if (page + half >= pages) start = Math.max(2, pages - maxLength + 2)
  const out = [1]
  if (start > 2) out.push('...')
  for (let i = start; i <= end; i++) out.push(i)
  if (end < pages - 1) out.push('...')
  out.push(pages)
  return out
}
</script>
