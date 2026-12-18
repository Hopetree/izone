<template>
  <div class="admin-layout">
    <aside class="admin-sidebar">
      <router-link class="brand" to="/admin">izone 管理台</router-link>
      <router-link class="nav-link-admin" :class="{ active: route.path === '/admin' || route.path === '/admin/' }" to="/admin">总览</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/articles">文章管理</router-link>
      <div class="group-title">分类与标签</div>
      <router-link class="nav-link-admin" active-class="active" to="/admin/categories">分类管理</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/tags">标签管理</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/keywords">关键词管理</router-link>
      <div class="group-title">专题</div>
      <router-link class="nav-link-admin" active-class="active" to="/admin/subjects">专题管理</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/topics">主题管理</router-link>
      <div class="group-title">其他内容</div>
      <router-link class="nav-link-admin" active-class="active" to="/admin/notes">便签笔记</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/projects">项目展示</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/carousels">首页轮播</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/friend-links">友链管理</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/menu-links">个人外链</router-link>
      <div class="group-title">站点设置</div>
      <router-link class="nav-link-admin" active-class="active" to="/admin/about">关于页面</router-link>
      <router-link class="nav-link-admin" active-class="active" to="/admin/site-config">站点配置</router-link>
    </aside>
    <div class="admin-main">
      <div class="admin-topbar">
        <div class="text-muted" style="font-size: 13px">当前管理员：{{ admin.user?.username }}</div>
        <div class="admin-actions">
          <router-link class="admin-btn" to="/" target="_blank">查看博客</router-link>
          <button class="admin-btn" @click="logout">退出登录</button>
        </div>
      </div>
      <div class="admin-content">
        <router-view />
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import { admin, loadSite } from '../../state'

const route = useRoute()
const router = useRouter()

async function logout() {
  try { await api.post('/admin/logout') } catch {}
  admin.user = null
  admin.checked = true
  router.replace('/admin/login')
}

onMounted(() => {
  loadSite(true)
  window.scrollTo(0, 0)
})
</script>
