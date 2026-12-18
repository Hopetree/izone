<template>
  <div class="container notes-page">
    <header class="notes-header">
      <span class="eyebrow">NOTES</span>
      <h1>便签笔记</h1>
      <p>记录工作中的小技巧与零散思考</p>
      <div class="notes-search">
        <i class="fa fa-search"></i>
        <input v-model="keyword" type="search" placeholder="搜索标题或标签…" />
      </div>
    </header>

    <div class="notes-grid" ref="gridRef">
      <article v-for="note in filteredNotes" :key="note.id" class="note-card" @click="openViewer(note)">
        <h2 class="note-title">{{ note.title }}</h2>
        <div class="note-tags">
          <span v-for="tag in note.tags" :key="tag" class="tag-pill">{{ tag }}</span>
        </div>
        <div class="note-content prose" v-html="note.html"></div>
      </article>
    </div>
    <div v-if="!loading && !filteredNotes.length" class="empty-state">暂时没有笔记</div>
  </div>

  <div class="note-viewer" :class="{ active: !!activeNote }">
    <div class="note-viewer-backdrop" @click="closeViewer"></div>
    <div class="note-card note-viewer-card">
      <template v-if="activeNote">
        <h2 class="note-title">{{ activeNote.title }}</h2>
        <div class="note-tags">
          <span v-for="tag in activeNote.tags" :key="tag" class="tag-pill">{{ tag }}</span>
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
