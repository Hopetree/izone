import { createRouter, createWebHistory } from 'vue-router'
import { ensureAdmin, admin } from './state'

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
  { path: '/project/', name: 'project', component: () => import('./views/ProjectView.vue') },

  { path: '/admin/login', name: 'admin_login', component: () => import('./views/admin/AdminLogin.vue') },
  {
    path: '/admin',
    component: () => import('./views/admin/AdminLayout.vue'),
    children: [
      { path: '', name: 'admin_home', component: () => import('./views/admin/AdminDashboard.vue') },
      { path: 'articles', name: 'admin_articles', component: () => import('./views/admin/AdminArticles.vue') },
      { path: 'articles/new', name: 'admin_article_new', component: () => import('./views/admin/AdminArticleEdit.vue') },
      { path: 'articles/:id/edit', name: 'admin_article_edit', component: () => import('./views/admin/AdminArticleEdit.vue') },
      { path: 'categories', name: 'admin_categories', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'categories' } },
      { path: 'tags', name: 'admin_tags', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'tags' } },
      { path: 'keywords', name: 'admin_keywords', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'keywords' } },
      { path: 'subjects', name: 'admin_subjects', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'subjects' } },
      { path: 'topics', name: 'admin_topics', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'topics' } },
      { path: 'notes', name: 'admin_notes', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'notes' } },
      { path: 'projects', name: 'admin_projects', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'projects' } },
      { path: 'carousels', name: 'admin_carousels', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'carousels' } },
      { path: 'friend-links', name: 'admin_friend_links', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'friend_links' } },
      { path: 'menu-links', name: 'admin_menu_links', component: () => import('./views/admin/AdminCrudPage.vue'), props: { configKey: 'menu_links' } },
      { path: 'about', name: 'admin_about', component: () => import('./views/admin/AdminAbout.vue') },
      { path: 'site-config', name: 'admin_site_config', component: () => import('./views/admin/AdminSiteConfig.vue') },
    ],
  },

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

router.beforeEach(async (to) => {
  if (to.path.startsWith('/admin') && to.path !== '/admin/login') {
    const user = await ensureAdmin()
    if (!user) {
      return { path: '/admin/login', query: { next: to.fullPath } }
    }
  }
  if (to.path === '/admin/login') {
    const user = await ensureAdmin()
    if (user) return { path: '/admin' }
  }
  return true
})

export default router
