<template>
  <div class="container">
    <div class="page-layout">
      <div class="page-main">
        <nav class="breadcrumb" aria-label="面包屑">
          <router-link to="/">首页</router-link><span>/</span><span class="is-current">标签云</span>
        </nav>
        <section class="panel">
          <div class="panel__head">
            <div>
              <span class="eyebrow">TAGS</span>
              <h1>全部标签</h1>
            </div>
            <span class="count-pill">{{ tags.length }} 个标签</span>
          </div>
          <div class="tag-cloud tag-cloud--large">
            <router-link v-for="tag in tags" :key="tag.id" class="tag-pill tag-pill--cloud"
                         :to="`/tag/${encodeSlug(tag.slug)}/`">
              #{{ tag.name }}<span>{{ tag.total_num }}</span>
            </router-link>
          </div>
        </section>
        <PageCut :page="page" :pages="pages" @change="goPage" />
      </div>
      <Sidebar />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { useMeta } from '../meta'
import { encodeSlug } from '../utils'
import PageCut from '../components/PageCut.vue'
import Sidebar from '../components/Sidebar.vue'

const route = useRoute()
const router = useRouter()
const tags = ref([])
const pages = ref(0)
const page = computed(() => Math.max(1, parseInt(route.query.page || '1', 10) || 1))

useMeta({ title: '标签云清单', description: '标签云清单', keywords: 'tags,标签云' })

async function load() {
  try {
    const res = await api.get(`/tags?page=${page.value}&page_size=100`)
    tags.value = res.items || []
    pages.value = res.pages
  } catch (e) {
    console.error(e)
  }
}
function goPage(p) {
  router.push({ path: '/tags/', query: { page: p } })
}
watch(page, load, { immediate: true })
</script>
