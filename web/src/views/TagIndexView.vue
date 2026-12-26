<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <header class="section-head">
          <div class="section-head__main">
            <h1>标签云</h1>
            <p>按使用热度浏览全部文章标签，支持按标签名称或描述搜索。</p>
          </div>
          <span class="count-pill">共 {{ total }} 个标签</span>
        </header>

        <section class="panel tag-index-panel">
          <div class="tag-index-toolbar">
            <label class="tag-search">
              <AppIcon name="search" />
              <input
                v-model="keyword"
                type="search"
                placeholder="搜索标签名称或描述…"
                aria-label="搜索标签"
                @keydown.esc="keyword = ''"
              />
              <button
                v-if="keyword"
                type="button"
                class="tag-search__clear"
                title="清空搜索"
                aria-label="清空搜索"
                @click="keyword = ''"
              >
                <AppIcon name="close" />
              </button>
            </label>
            <span v-if="keyword.trim()" class="tag-index-toolbar__meta">匹配 {{ filteredTags.length }} 个标签</span>
          </div>

          <div v-if="loading" class="loading-block">加载中...</div>
          <div v-else-if="filteredTags.length" class="tag-cloud tag-cloud--large">
            <router-link
              v-for="tag in filteredTags"
              :key="tag.id"
              class="tag-pill tag-pill--cloud"
              :to="`/tag/${encodeSlug(tag.slug)}/`"
            >
              #{{ tag.name }}<span>{{ tag.total_num }}</span>
            </router-link>
          </div>
          <EmptyState
            v-else
            compact
            icon="tags"
            :title="keyword.trim() ? '没有找到匹配的标签' : '暂无标签'"
            :description="keyword.trim() ? '换个关键词试试，或清空搜索查看全部标签。' : '还没有已发布的文章标签，稍后再来看看。'"
          >
            <button v-if="keyword.trim()" class="btn" type="button" @click="keyword = ''">
              <AppIcon name="close" />清空搜索
            </button>
          </EmptyState>
        </section>
      </div>
      <Sidebar />
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { encodeSlug } from '../utils'
import Sidebar from '../components/Sidebar.vue'
import EmptyState from '../components/EmptyState.vue'

const tags = ref([])
const total = ref(0)
const loading = ref(true)
const keyword = ref('')

useMeta({
  title: '标签云',
  description: '按使用热度浏览全部文章标签，支持按标签名称或描述搜索',
  keywords: '标签云,文章标签,tags',
})

const filteredTags = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q) return tags.value
  return tags.value.filter((tag) => {
    const name = String(tag.name || '').toLowerCase()
    const desc = String(tag.description || '').toLowerCase()
    const slug = String(tag.slug || '').toLowerCase()
    return name.includes(q) || desc.includes(q) || slug.includes(q)
  })
})

async function load() {
  loading.value = true
  try {
    const all = []
    let page = 1
    let pages = 1
    do {
      const res = await api.get(`/tags?page=${page}&page_size=500`)
      all.push(...(res.items || []))
      total.value = res.total || all.length
      pages = res.pages || 1
      page += 1
    } while (page <= pages)
    tags.value = all
  } catch (e) {
    console.error(e)
    tags.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
