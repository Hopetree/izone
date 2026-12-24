<template>
  <div class="site-shell" :class="{ 'site-shell--nav': isNav }">
    <Navbar />
    <main class="site-main" :class="{ 'site-main--nav': isNav }">
      <router-view />
    </main>
    <SiteFooter v-if="!hideFooter" />
    <nav class="mobile-tabbar" aria-label="快捷导航">
      <router-link class="mobile-tabbar__item" :class="{ 'is-active': isHome }" to="/">
        <AppIcon name="home" /><span>首页</span>
      </router-link>
      <router-link class="mobile-tabbar__item" :class="{ 'is-active': isSubject }" to="/subject/">
        <AppIcon name="book" /><span>专题</span>
      </router-link>
      <router-link class="mobile-tabbar__item" :class="{ 'is-active': isNote }" to="/note/">
        <AppIcon name="edit" /><span>便签</span>
      </router-link>
      <router-link v-if="evolutionTabEnabled" class="mobile-tabbar__item" :class="{ 'is-active': isEvolution }" to="/evolution/">
        <AppIcon name="experiment" /><span>模型</span>
      </router-link>
      <button
        type="button"
        class="mobile-tabbar__item"
        :class="{ 'is-active': mobileMoreActive }"
        :aria-expanded="ui.mobileNavOpen"
        aria-label="打开更多导航"
        @click="toggleMore"
      >
        <AppIcon :name="ui.mobileNavOpen ? 'close' : 'bars'" /><span>{{ ui.mobileNavOpen ? '收起' : '更多' }}</span>
      </button>
    </nav>
    <button
      class="float-btn float-btn--top"
      :class="{ 'is-visible': showFloat }"
      title="回到顶部"
      aria-label="回到顶部"
      @click="toTop"
    >
      <AppIcon name="arrow-up" />
    </button>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import Navbar from './components/Navbar.vue'
import SiteFooter from './components/SiteFooter.vue'
import { loadSite, site, siteNavEnabled, siteEvolutionEnabled, ui } from './state'

const route = useRoute()
const showFloat = ref(false)
const hideFooter = computed(() => route.path.startsWith('/subject/article/'))
const isHome = computed(() => route.path === '/')
const isSubject = computed(() => route.path === '/subject/' || route.path.startsWith('/subject/article/'))
const isNote = computed(() => route.path.startsWith('/note'))
const isEvolution = computed(() => route.path.startsWith('/evolution'))
const evolutionTabEnabled = computed(() => siteEvolutionEnabled(site.config))
const isNav = computed(() => route.path.startsWith('/nav') && siteNavEnabled(site.config))
const mobileMoreActive = computed(() => ui.mobileNavOpen || !(isHome.value || isSubject.value || isNote.value || (evolutionTabEnabled.value && isEvolution.value)))

function toggleMore() {
  ui.mobileNavOpen = !ui.mobileNavOpen
}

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
