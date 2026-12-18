<template>
  <div class="admin-login-page">
    <form class="admin-login-card" @submit.prevent="submit">
      <h1>izone 管理后台</h1>
      <div class="admin-field" style="margin-bottom: 12px">
        <label>用户名</label>
        <input v-model="username" type="text" autocomplete="username" required autofocus />
      </div>
      <div class="admin-field" style="margin-bottom: 16px">
        <label>密码</label>
        <input v-model="password" type="password" autocomplete="current-password" required />
      </div>
      <div v-if="error" class="admin-error">{{ error }}</div>
      <button class="admin-btn primary" style="width: 100%; justify-content: center" :disabled="loading">
        {{ loading ? '登录中...' : '登录' }}
      </button>
      <div style="text-align: center; margin-top: 14px; font-size: 13px">
        <router-link to="/">返回博客首页</router-link>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import { admin } from '../../state'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    const user = await api.post('/admin/login', { username: username.value, password: password.value })
    admin.user = user
    admin.checked = true
    router.replace(route.query.next || '/admin')
  } catch (e) {
    error.value = e.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>
