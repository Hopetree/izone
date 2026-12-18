import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', name: 'home', component: () => import('./views/HomeView.vue') },
  { path: '/article/:slug/', name: 'article', component: () => import('./views/ArticleDetailView.vue') },
  { path: '/subject/article/:slug/', name: 'subject_article', component: () => import('./views/SubjectDetailView.vue') },
  { path: '/subject/', name: 'subjects', component: () => import('./views/SubjectIndexView.vue') },
  { path: '/subject/:id/', name: 'subject', component: () => import('./views/SubjectPageView.vue') },
  { path: '/category/:slug/', name: 'category', component: () => import('./views/CategoryView.vue') },
  { path: '/tags/', name: 'tags', component: () => import('./views/TagIndexView.vue') },
  { path: '/tag/:slug/', name: 'tag', component: () => import('./views/TagView.vue') },
  { path: '/archive/', name: 'archive', component: () => import('./views/ArchiveView.vue') },
  { path: '/search/', name: 'search', component: () => import('./views/SearchView.vue') },
  { path: '/friend/', name: 'friend', component: () => import('./views/FriendView.vue') },
  { path: '/friend/add/', name: 'friend_add', component: () => import('./views/FriendAddView.vue') },
  { path: '/about/', name: 'about', component: () => import('./views/AboutView.vue') },
  { path: '/note/', name: 'note', component: () => import('./views/NoteView.vue') },
  { path: '/tool/', name: 'tools', component: () => import('./views/ToolIndexView.vue') },
  { path: '/tool/:slug/', name: 'tool', component: () => import('./views/ToolDetailView.vue') },
  { path: '/evolution/', name: 'evolution', component: () => import('./views/EvolutionView.vue') },

  { path: '/:pathMatch(.*)*', name: 'not_found', component: () => import('./views/NotFoundView.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return savedPosition
    if (to.hash) {
      return { el: to.hash, top: 60 }
    }
    return { top: 0 }
  },
})

// 匿名页面访问统计：文章页由详情接口独立统计，其余页面在路由切换时上报
router.afterEach((to) => {
  if (to.path.startsWith('/article/') || to.path.startsWith('/subject/article/')) return
  try {
    fetch('/api/v1/stats/pageview', {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path: to.path }),
      keepalive: true,
    }).catch(() => {})
  } catch { /* ignore */ }
})

export default router
