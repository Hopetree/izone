<template>
  <div>
    <div class="admin-page-head"><h2>管理总览</h2></div>
    <div v-if="error" class="admin-error">{{ error }}</div>
    <div class="admin-form-grid">
      <div v-for="(label, key) in labels" :key="key" class="admin-card">
        <div style="font-size: 13px; color: #6b7280">{{ label }}</div>
        <div style="font-size: 30px; font-weight: 700; margin-top: 6px">{{ counts[key] ?? 0 }}</div>
      </div>
    </div>
    <div class="admin-card" style="margin-top: 18px">
      <h3 style="font-size: 16px; font-weight: 600; margin-bottom: 10px">快捷入口</h3>
      <div class="admin-actions">
        <router-link class="admin-btn primary" to="/admin/articles/new">写新文章</router-link>
        <router-link class="admin-btn" to="/admin/articles">文章管理</router-link>
        <router-link class="admin-btn" to="/admin/friend-links">审核友链</router-link>
        <router-link class="admin-btn" to="/admin/site-config">站点配置</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../../api'

const counts = ref({})
const error = ref('')
const labels = {
  articles: '文章总数',
  drafts: '草稿数量',
  categories: '分类数量',
  tags: '标签数量',
  subjects: '专题数量',
  notes: '便签笔记',
  projects: '项目数量',
  friends: '友链数量',
}

onMounted(async () => {
  try {
    counts.value = await api.get('/admin/dashboard')
  } catch (e) {
    error.value = e.message
  }
})
</script>
