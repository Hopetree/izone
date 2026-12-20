<template>
  <span class="nav-site-icon" :class="{ 'nav-site-icon--sm': small }" :style="{ background: bgColor }" aria-hidden="true">
    <img v-if="src && !failed" :src="src" :alt="link.name || ''" loading="lazy" decoding="async" @error="failed = true" />
    <span v-else class="nav-site-icon__fallback">{{ initials }}</span>
  </span>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { mediaUrl } from '../utils'

const props = defineProps({
  link: { type: Object, required: true },
  small: { type: Boolean, default: false },
})

const failed = ref(false)
watch(() => props.link?.icon, () => { failed.value = false })
const src = computed(() => mediaUrl(props.link?.icon || ''))

const PALETTE = ['#0ea5e9', '#4f46e5', '#059669', '#d97706', '#e11d48', '#7c3aed', '#0d9488', '#ea580c', '#2563eb', '#475569', '#0891b2', '#be185d']

function singleMonogram(word) {
  const chars = Array.from(word)
  if (!chars.length) return '?'
  if (/^[A-Za-z0-9]/.test(chars[0])) {
    const uppers = chars.filter((ch) => /[A-Z]/.test(ch))
    if (uppers.length >= 2) return (uppers[0] + uppers[1]).toUpperCase()
    const letters = chars.filter((ch) => /[A-Za-z0-9]/.test(ch)).slice(0, 2).join('')
    return (letters || chars[0]).toUpperCase()
  }
  return chars.slice(0, 2).join('')
}

const initials = computed(() => {
  const name = String(props.link?.name || '').trim()
  if (!name) return '?'
  const words = name.split(/\s+/).filter(Boolean)
  if (words.length >= 2) {
    if (/^[A-Z0-9]{2,}$/.test(words[0])) return singleMonogram(words[0])
    const first = Array.from(words[0])[0]
    const second = Array.from(words[1])[0]
    if (/^[A-Za-z0-9]/.test(first) && /^[A-Za-z0-9]/.test(second)) {
      return (first + second).toUpperCase()
    }
    return singleMonogram(words[0])
  }
  return singleMonogram(words[0])
})

const bgColor = computed(() => {
  if (src.value && !failed.value) return '#ffffff'
  const s = String(props.link?.name || '')
  let hash = 0
  for (let i = 0; i < s.length; i += 1) hash = (hash * 31 + s.charCodeAt(i)) >>> 0
  return PALETTE[hash % PALETTE.length]
})
</script>
