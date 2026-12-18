<template>
  <div class="container">
    <div class="row">
      <div class="col-lg-8">
        <nav aria-label="breadcrumb" class="print-none">
          <ol class="breadcrumb bg-white border-0 rounded-6 mb-2 py-2 f-15">
            <li class="breadcrumb-item"><i class="fa fa-home mr-1"></i><router-link to="/">首页</router-link></li>
            <li class="breadcrumb-item">标签云</li>
          </ol>
        </nav>
        <div class="card rounded-6 border-0 p-3 f-16">
          <div class="tag-cloud my-1 print-none">
            <router-link v-for="tag in tags" :key="tag.id" class="tags f-16"
                         style="margin-bottom:.6rem" :to="`/tag/${encodeSlug(tag.slug)}/`">
              <i class="fa fa-tags mr-1"></i>{{ tag.name }}<sup class="mx-1"><strong>{{ tag.total_num }}</strong></sup>
            </router-link>
          </div>
        </div>
        <PageCut :page="page" :pages="pages" @change="goPage" />
      </div>
      <div class="col-lg-4">
        <Sidebar />
      </div>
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
