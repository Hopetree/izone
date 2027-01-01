<template>
  <nav v-if="pages > 1" class="pagination" aria-label="分页">
    <button type="button" class="page-btn page-btn--nav page-btn--prev" aria-label="上一页" :disabled="page <= 1" @click="$emit('change', page - 1)">
      <AppIcon name="angle-left" /><span>上一页</span>
    </button>
    <span class="pagination__mobile-status" aria-current="page">
      第 <strong>{{ page }}</strong> / {{ pages }} 页
    </span>
    <template v-for="(item, idx) in rangeFor(7)" :key="idx">
      <span v-if="item === '...'" class="page-ellipsis">…</span>
      <span v-else-if="item === page" class="page-btn is-active">{{ item }}</span>
      <button v-else type="button" class="page-btn" @click="$emit('change', item)">{{ item }}</button>
    </template>
    <button type="button" class="page-btn page-btn--nav page-btn--next" aria-label="下一页" :disabled="page >= pages" @click="$emit('change', page + 1)">
      <span>下一页</span><AppIcon name="angle-right" />
    </button>
  </nav>
</template>

<script setup>
const props = defineProps({
  page: { type: Number, default: 1 },
  pages: { type: Number, default: 0 },
})
defineEmits(['change'])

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
