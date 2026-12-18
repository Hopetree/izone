<template>
  <div v-if="pages > 1">
    <div class="d-none d-md-block">
      <div class="page-inner text-center">
        <a v-if="page > 1" href="#" @click.prevent="$emit('change', page - 1)"><span class="n">上一页</span></a>
        <template v-for="(item, idx) in rangeFor(10)" :key="idx">
          <span v-if="item === '...'" class="mx-0" style="background: none;width:1rem">{{ item }}</span>
          <span v-else-if="item === page" class="page-active">{{ item }}</span>
          <a v-else href="#" @click.prevent="$emit('change', item)"><span>{{ item }}</span></a>
        </template>
        <a v-if="page < pages" href="#" @click.prevent="$emit('change', page + 1)"><span class="n">下一页</span></a>
      </div>
    </div>
    <div class="d-md-none">
      <div class="page-inner text-center">
        <a v-if="page > 1" href="#" @click.prevent="$emit('change', page - 1)"><span class="n">上一页</span></a>
        <template v-for="(item, idx) in rangeFor(4)" :key="idx">
          <span v-if="item === page" class="page-active">{{ item }}</span>
          <a v-else href="#" @click.prevent="$emit('change', item)"><span>{{ item }}</span></a>
        </template>
        <a v-if="page < pages" href="#" @click.prevent="$emit('change', page + 1)"><span class="n">下一页</span></a>
      </div>
    </div>
  </div>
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
  let range = []
  if (pages <= maxLength) {
    for (let i = 1; i <= pages; i++) range.push(i)
  } else {
    let left = Math.max(page - Math.floor(maxLength / 2), 1)
    let right = Math.min(left + maxLength - 1, pages)
    if (right - left < maxLength - 1) left = right - maxLength + 1
    for (let i = left; i <= right; i++) range.push(i)
    if (maxLength >= 10) {
      if (range[range.length - 1] === pages - 1) {
        range.push(pages)
      } else if (range[range.length - 1] < pages - 1) {
        range[range.length - 1] = '...'
        range.push(pages)
      }
      if (range[0] === 2) range.unshift(1)
      else if (range[0] > 2) {
        range[0] = '...'
        range.unshift(1)
      }
    }
  }
  return range
}
</script>
