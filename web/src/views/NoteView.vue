<template>
  <div class="container notes-page">
    <header class="notes-header">
      <h1>便签笔记</h1>
      <div class="notes-search">
        <AppIcon name="search" />
        <input v-model="keyword" type="search" placeholder="搜索标题或标签…" />
      </div>
    </header>

    <div class="notes-grid" ref="gridRef">
      <article v-for="note in filteredNotes" :key="note.id" class="note-card" @click="openViewer(note)">
        <div class="note-card__head">
          <h2 class="note-title">{{ note.title }}</h2>
          <span class="note-date"><AppIcon name="clock-o" />{{ formatDate(note.created_at, 'ymd') }}</span>
        </div>
        <div class="note-tags">
          <span v-for="tag in note.tags" :key="tag" class="tag-pill">{{ tag }}</span>
        </div>
        <div class="note-content prose" v-html="note.html"></div>
        <div class="note-card__foot"><span>查看全文</span><AppIcon name="arrow-right" /></div>
      </article>
    </div>
    <EmptyState
      v-if="!loading && !filteredNotes.length"
      compact
      icon="edit"
      title="暂时没有笔记"
      :description="keyword.trim() ? '没有匹配的便签笔记，试试其他关键词。' : '这里还没有便签内容，可以到管理后台添加。'"
    />
  </div>

  <div class="note-viewer" :class="{ active: !!activeNote }">
    <div class="note-viewer-backdrop" @click="closeViewer"></div>
    <div class="note-card note-viewer-card">
      <template v-if="activeNote">
        <div class="note-card__head">
          <h2 class="note-title">{{ activeNote.title }}</h2>
        </div>
        <div class="note-tags">
          <span v-for="tag in activeNote.tags" :key="tag" class="tag-pill">{{ tag }}</span>
          <span class="note-date"><AppIcon name="clock-o" />{{ formatDate(activeNote.created_at, 'ymd') }}</span>
        </div>
        <div class="note-content note-viewer-content prose" v-html="activeNote.html"></div>
      </template>
    </div>
    <button type="button" class="note-viewer-close" title="关闭 (Esc)" @click="closeViewer">&times;</button>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount, nextTick, watch } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { enhanceArticle } from '../articleEnhance'
import { formatDate } from '../utils'
import EmptyState from '../components/EmptyState.vue'

const notes = ref([])
const keyword = ref('')
const loading = ref(false)
const activeNote = ref(null)
const gridRef = ref(null)

useMeta({
  title: '我的笔记',
  description: '我的笔记，记录一些工作中或个人用到的技巧',
  keywords: '笔记,note,常用命令',
})

const filteredNotes = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q) return notes.value
  return notes.value.filter((n) =>
    n.title.toLowerCase().includes(q) || (n.tags || []).some((t) => t.toLowerCase().includes(q))
  )
})

function openViewer(note) {
  activeNote.value = note
  document.body.style.overflow = 'hidden'
}
function closeViewer() {
  activeNote.value = null
  document.body.style.overflow = ''
}
function onKey(e) {
  if (e.key === 'Escape' && activeNote.value) closeViewer()
}

async function enhance() {
  await nextTick()
  if (gridRef.value) enhanceArticle(gridRef.value)
  const viewerContent = document.querySelector('.note-viewer-card .note-content')
  if (viewerContent) enhanceArticle(viewerContent)
}

watch([filteredNotes, activeNote], enhance)

onMounted(async () => {
  document.addEventListener('keydown', onKey)
  loading.value = true
  try {
    notes.value = await api.get('/notes')
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKey)
  document.body.style.overflow = ''
})
</script>
