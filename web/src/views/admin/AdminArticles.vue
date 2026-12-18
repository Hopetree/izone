<template>
  <div>
    <div class="admin-page-head">
      <h2>文章管理</h2>
      <div class="admin-actions">
        <input v-model="q" class="admin-input" style="width: 220px" placeholder="搜索标题/slug" @keyup.enter="search" />
        <button class="admin-btn" @click="search">搜索</button>
        <router-link class="admin-btn primary" to="/admin/articles/new">写新文章</router-link>
      </div>
    </div>
    <div v-if="error" class="admin-error">{{ error }}</div>
    <div class="admin-card">
      <table class="admin-table">
        <thead>
          <tr>
            <th>ID</th><th>标题</th><th>分类</th><th>专题/主题</th><th>置顶</th><th>状态</th><th>阅读</th><th>更新时间</th><th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id">
            <td>{{ item.id }}</td>
            <td style="max-width: 320px">{{ item.title }}</td>
            <td>{{ item.category }}</td>
            <td>{{ item.topic_name || '-' }}</td>
            <td>{{ item.is_top ? '是' : '否' }}</td>
            <td>
              <span :style="{ color: item.is_publish ? '#059669' : '#d97706' }">{{ item.is_publish ? '已发布' : '草稿' }}</span>
            </td>
            <td>{{ item.views }}</td>
            <td style="white-space: nowrap">{{ item.updated_at }}</td>
            <td>
              <div class="admin-actions">
                <router-link class="admin-btn sm" :to="`/admin/articles/${item.id}/edit`">编辑</router-link>
                <button class="admin-btn sm" @click="togglePublish(item)">{{ item.is_publish ? '转草稿' : '发布' }}</button>
                <button class="admin-btn sm danger" @click="remove(item)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!items.length"><td colspan="9" style="text-align:center;color:#6b7280">暂无文章</td></tr>
        </tbody>
      </table>
      <div style="display:flex;justify-content:space-between;align-items:center;margin-top:12px;font-size:13px">
        <span>共 {{ total }} 篇</span>
        <div class="admin-actions">
          <button class="admin-btn sm" :disabled="page <= 1" @click="go(page - 1)">上一页</button>
          <span style="padding:4px 8px">第 {{ page }} / {{ pages || 1 }} 页</span>
          <button class="admin-btn sm" :disabled="page >= pages" @click="go(page + 1)">下一页</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../../api'
import { sidebar } from '../../state'

const items = ref([])
const total = ref(0)
const page = ref(1)
const pages = ref(0)
const q = ref('')
const error = ref('')

async function load() {
  error.value = ''
  try {
    const res = await api.get(`/admin/articles?page=${page.value}&page_size=20&q=${encodeURIComponent(q.value.trim())}`)
    items.value = res.items || []
    total.value = res.total
    pages.value = res.pages
  } catch (e) {
    error.value = e.message
  }
}
function search() {
  page.value = 1
  load()
}
function go(p) {
  if (p < 1 || (pages.value && p > pages.value)) return
  page.value = p
  load()
}
async function togglePublish(item) {
  try {
    const full = await api.get(`/admin/articles/${item.id}`)
    full.is_publish = !full.is_publish
    await api.put(`/admin/articles/${item.id}`, full)
    sidebar.loaded = false
    load()
  } catch (e) {
    error.value = e.message
  }
}
async function remove(item) {
  if (!window.confirm(`确定删除文章《${item.title}》吗？`)) return
  try {
    await api.del(`/admin/articles/${item.id}`)
    sidebar.loaded = false
    load()
  } catch (e) {
    error.value = e.message
  }
}
onMounted(load)
</script>
