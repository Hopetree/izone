<template>
  <nav class="navbar navbar-expand-md bg-white fixed-top blog-navbar headroom py-md-0" :class="{ 'headroom--unpinned': hidden }">
    <router-link class="navbar-brand d-md-none d-lg-block" id="site-logo-name" to="/">
      <strong class="px-2">{{ site.config.site_logo_name }}</strong>
    </router-link>
    <button class="navbar-toggler" type="button" aria-label="Toggle navigation" @click="mobileOpen = !mobileOpen">
      <span class="navbar-toggler-icon"></span>
    </button>
    <div class="navbar-collapse collapse" :class="{ show: mobileOpen }">
      <ul class="navbar-nav ml-auto">
        <li class="nav-item">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/', true) }" to="/">首页</router-link>
        </li>
        <li class="nav-item">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/subject') }" to="/subject/">专题</router-link>
        </li>
        <li class="nav-item">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/archive') }" to="/archive/">归档</router-link>
        </li>
        <li class="nav-item">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/note') }" to="/note/">便签笔记</router-link>
        </li>
        <li v-if="site.menuLinks.length" class="nav-item dropdown d-xs-block d-sm-none d-lg-block"
            @mouseenter="menuOpen = true" @mouseleave="menuOpen = false">
          <a class="nav-link dropdown-toggle py-md-3" href="#" role="button" @click.prevent="menuOpen = !menuOpen">个人外链</a>
          <div class="dropdown-menu dropdown-menu-left mt-0 border-0" :class="{ show: menuOpen }">
            <a v-for="link in site.menuLinks" :key="link.id" class="dropdown-item pl-3" :href="link.link"
               target="_blank" rel="noopener" :title="link.title">
              <i class="fa fa-fw mr-2 text-info" :class="link.icon || 'fa-link'"></i>{{ link.name }}
            </a>
          </div>
        </li>
        <li class="nav-item">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/friend') }" to="/friend/">友情链接</router-link>
        </li>
        <li class="nav-item mr-2">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/about') }" to="/about/">关于</router-link>
        </li>
        <li class="nav-item">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/project') }" to="/project/">项目</router-link>
        </li>
        <li class="nav-item navbar-form py-md-2 mr-2">
          <form role="search" class="input-group" @submit.prevent="submitSearch">
            <input v-model="keyword" type="search" name="q" class="form-control" placeholder="站内搜索"
                   autocomplete="off" required />
            <div class="input-group-append">
              <button class="btn btn-info" type="submit" aria-label="文章搜索">
                <i class="fa fa-search"></i>
              </button>
            </div>
          </form>
        </li>
      </ul>
      <ul class="navbar-nav">
        <li class="nav-item mr-2">
          <router-link class="nav-link py-md-3" :class="{ active: isActive('/admin') }" to="/admin/">
            <i class="fa fa-user-o mr-1"></i>{{ adminUser ? '管理' : '管理' }}
          </router-link>
        </li>
      </ul>
    </div>
  </nav>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { site, loadSite, admin } from '../state'

const route = useRoute()
const router = useRouter()
const mobileOpen = ref(false)
const menuOpen = ref(false)
const keyword = ref('')
const hidden = ref(false)
const adminUser = ref(null)
let lastY = 0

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
    hidden.value = y > lastY && y > 120
  }
  lastY = y
}

watch(() => route.fullPath, () => {
  mobileOpen.value = false
  menuOpen.value = false
})

watch(() => route.query.q, (q) => {
  if (route.path === '/search/') keyword.value = q || ''
})

onMounted(() => {
  loadSite()
  adminUser.value = admin.user
  window.addEventListener('scroll', onScroll, { passive: true })
})
onBeforeUnmount(() => window.removeEventListener('scroll', onScroll))
</script>
