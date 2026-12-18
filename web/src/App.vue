<template>
  <div v-if="isAdminRoute" class="admin-root">
    <router-view />
  </div>
  <div v-else class="public-shell">
    <Navbar />
    <div class="text-center print-none" id="change-theme" title="切换主题"
         :style="{ display: showFloat ? 'block' : 'none' }" @click="toggleTheme">
      <i class="fa" :class="isDark ? 'fa-sun-o' : 'fa-moon-o'"></i>
    </div>
    <div class="text-center print-none" id="to-top" title="回到顶部"
         :style="{ display: showFloat ? 'block' : 'none' }" @click="toTop">
      <i class="fa fa-arrow-up"></i>
    </div>
    <main>
      <router-view />
    </main>
    <SiteFooter v-if="!hideFooter" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import Navbar from './components/Navbar.vue'
import SiteFooter from './components/SiteFooter.vue'
import { isDark, toggleTheme } from './theme'
import { loadSite, admin } from './state'

const route = useRoute()
const showFloat = ref(false)
const isAdminRoute = computed(() => route.path.startsWith('/admin'))
const hideFooter = computed(() => route.path.startsWith('/subject/article/'))

function onScroll() {
  showFloat.value = window.scrollY >= 600
}
function toTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

onMounted(() => {
  loadSite()
  window.addEventListener('scroll', onScroll, { passive: true })
})
onBeforeUnmount(() => window.removeEventListener('scroll', onScroll))
</script>
