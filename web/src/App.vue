<template>
  <div class="site-shell">
    <Navbar />
    <main class="site-main">
      <router-view />
    </main>
    <SiteFooter v-if="!hideFooter" />
    <button
      class="float-btn float-btn--theme"
      :class="{ 'is-visible': showFloat }"
      title="切换主题"
      aria-label="切换主题"
      @click="toggleTheme"
    >
      <i class="fa" :class="isDark ? 'fa-sun-o' : 'fa-moon-o'"></i>
    </button>
    <button
      class="float-btn float-btn--top"
      :class="{ 'is-visible': showFloat }"
      title="回到顶部"
      aria-label="回到顶部"
      @click="toTop"
    >
      <i class="fa fa-arrow-up"></i>
    </button>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import Navbar from './components/Navbar.vue'
import SiteFooter from './components/SiteFooter.vue'
import { isDark, toggleTheme } from './theme'
import { loadSite } from './state'

const route = useRoute()
const showFloat = ref(false)
const hideFooter = computed(() => route.path.startsWith('/subject/article/'))

function onScroll() {
  showFloat.value = window.scrollY >= 500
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
