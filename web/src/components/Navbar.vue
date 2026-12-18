<template>
  <header class="site-header" :class="{ 'is-hidden': hidden }">
    <div class="container site-header__inner">
      <router-link class="site-brand" to="/">{{ site.config.site_logo_name }}</router-link>
      <button class="nav-toggle" type="button" aria-label="打开导航" @click="mobileOpen = !mobileOpen">
        <i class="fa" :class="mobileOpen ? 'fa-times' : 'fa-bars'"></i>
      </button>
      <nav class="site-nav" :class="{ 'is-open': mobileOpen }">
        <div class="site-nav__links">
          <router-link class="nav-link" :class="{ active: isActive('/', true) }" to="/">首页</router-link>
          <router-link class="nav-link" :class="{ active: isActive('/subject') }" to="/subject/">专题</router-link>
          <router-link class="nav-link" :class="{ active: isActive('/archive') }" to="/archive/">归档</router-link>
          <router-link class="nav-link" :class="{ active: isActive('/note') }" to="/note/">便签笔记</router-link>
          <div
            v-if="site.menuLinks.length"
            class="nav-dropdown"
            :class="{ 'is-open': menuOpen }"
            @mouseenter="menuOpen = true"
            @mouseleave="menuOpen = false"
          >
            <button type="button" class="nav-link nav-dropdown__toggle" @click="menuOpen = !menuOpen">
              个人外链 <i class="fa fa-angle-down"></i>
            </button>
            <div class="nav-dropdown__menu">
              <a
                v-for="link in site.menuLinks"
                :key="link.id"
                class="nav-dropdown__item"
                :href="link.link"
                target="_blank"
                rel="noopener"
                :title="link.title"
              >
                <i class="fa fa-fw mr-2" :class="link.icon || 'fa-link'"></i>{{ link.name }}
              </a>
            </div>
          </div>
          <router-link class="nav-link" :class="{ active: isActive('/friend') }" to="/friend/">友情链接</router-link>
          <router-link class="nav-link" :class="{ active: isActive('/about') }" to="/about/">关于</router-link>
        </div>
        <div class="site-nav__actions">
          <form class="nav-search" role="search" @submit.prevent="submitSearch">
            <i class="fa fa-search"></i>
            <input v-model="keyword" type="search" name="q" placeholder="搜索文章..." autocomplete="off" required />
          </form>
          <div class="nav-dropdown nav-theme" :class="{ 'is-open': themeOpen }"
               @mouseenter="themeOpen = true" @mouseleave="themeOpen = false">
            <button type="button" class="nav-icon-btn" :title="`主题：${themeMeta.label}`" aria-label="切换主题"
                    @click="themeOpen = !themeOpen">
              <i class="fa" :class="themeMeta.icon"></i>
            </button>
            <div class="nav-dropdown__menu nav-dropdown__menu--right">
              <button v-for="opt in themeOptions" :key="opt.value" type="button"
                      class="nav-theme-item" :class="{ 'is-active': themeMode === opt.value }"
                      @click="selectTheme(opt.value)">
                <i class="fa fa-fw" :class="opt.icon"></i>
                <span>{{ opt.label }}</span>
                <i v-if="themeMode === opt.value" class="fa fa-check nav-theme-item__check"></i>
              </button>
            </div>
          </div>
          <a class="nav-admin" href="/admin/" title="管理后台">
            <i class="fa fa-user-o"></i><span>管理</span>
          </a>
        </div>
      </nav>
    </div>
  </header>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { site, loadSite } from '../state'
import { themeMode, setThemeMode } from '../theme'

const route = useRoute()
const router = useRouter()
const mobileOpen = ref(false)
const menuOpen = ref(false)
const themeOpen = ref(false)
const keyword = ref('')
const hidden = ref(false)
let lastY = 0

const themeOptions = [
  { value: 'light', label: '亮色', icon: 'fa-sun-o' },
  { value: 'dark', label: '暗色', icon: 'fa-moon-o' },
  { value: 'system', label: '随系统', icon: 'fa-desktop' },
]
const themeMeta = computed(() => themeOptions.find((o) => o.value === themeMode.value) || themeOptions[2])
function selectTheme(mode) {
  setThemeMode(mode)
  themeOpen.value = false
}

function isActive(prefix, exact = false) {
  if (exact) return route.path === prefix
  return route.path === prefix || route.path.startsWith(prefix.endsWith('/') ? prefix : prefix + '/')
}

function submitSearch() {
  const q = keyword.value.trim()
  if (!q) return
  mobileOpen.value = false
  router.push({ path: '/search/', query: { q } })
}

function onScroll() {
  const y = window.scrollY
  const isSubjectArticle = route.path.startsWith('/subject/article/')
  if (isSubjectArticle) {
    hidden.value = false
  } else {
    hidden.value = y > lastY && y > 160
  }
  lastY = y
}

watch(() => route.fullPath, () => {
  mobileOpen.value = false
  menuOpen.value = false
  themeOpen.value = false
})

watch(() => route.query.q, (q) => {
  if (route.path === '/search/') keyword.value = q || ''
})

onMounted(() => {
  loadSite()
  window.addEventListener('scroll', onScroll, { passive: true })
})
onBeforeUnmount(() => window.removeEventListener('scroll', onScroll))
</script>
