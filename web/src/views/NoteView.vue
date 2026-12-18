<template>
  <div class="app-container container">
    <header class="header">
      <div class="search-box">
        <input id="search-input" v-model="keyword" type="text" placeholder="搜索标题或标签…" />
      </div>
    </header>

    <div id="notes-grid" class="notes-grid" ref="gridRef">
      <div v-for="note in filteredNotes" :key="note.id" class="note-card" @click="openViewer(note)">
        <h2 class="note-title">{{ note.title }}</h2>
        <div class="note-tags">
          <span v-for="tag in note.tags" :key="tag" class="tag">{{ tag }}</span>
        </div>
        <div class="note-content" v-html="note.html"></div>
      </div>
    </div>
    <div v-if="!loading && !filteredNotes.length" class="text-center py-4">暂时没有笔记</div>
  </div>

  <div class="note-viewer" :class="{ active: !!activeNote }">
    <div class="note-viewer-backdrop" @click="closeViewer"></div>
    <div class="note-card note-viewer-card">
      <template v-if="activeNote">
        <h2 class="note-title">{{ activeNote.title }}</h2>
        <div class="note-tags">
          <span v-for="tag in activeNote.tags" :key="tag" class="tag">{{ tag }}</span>
        </div>
        <div class="note-content note-viewer-content" v-html="activeNote.html"></div>
      </template>
    </div>
    <button class="note-viewer-close" title="关闭 (Esc)" @click="closeViewer">&times;</button>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount, nextTick, watch } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { addStylesheet, removeStylesheet } from '../utils'
import { enhanceNoteContent } from '../articleEnhance'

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
  if (gridRef.value) enhanceNoteContent(gridRef.value)
  const viewerContent = document.querySelector('.note-viewer-card .note-content')
  if (viewerContent) enhanceNoteContent(viewerContent)
}

watch([filteredNotes, activeNote], enhance)

onMounted(async () => {
  addStylesheet('css-note-page', '/static/blog/css/note.css?v=20261213.1')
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
  removeStylesheet('css-note-page')
  document.removeEventListener('keydown', onKey)
  document.body.style.overflow = ''
})
</script>
