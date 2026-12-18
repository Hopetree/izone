<template>
  <div>
    <div class="admin-page-head">
      <h2>关于页面</h2>
      <div class="admin-actions">
        <button class="admin-btn" @click="preview">预览</button>
        <button class="admin-btn primary" :disabled="saving" @click="save">{{ saving ? '保存中...' : '保存' }}</button>
      </div>
    </div>
    <div v-if="error" class="admin-error">{{ error }}</div>
    <div v-if="message" class="admin-success">{{ message }}</div>
    <div class="admin-article-editor">
      <div class="admin-card editor-pane">
        <div class="admin-field">
          <label>About 页面内容（Markdown）</label>
          <textarea v-model="body" style="width:100%;min-height:480px;border:1px solid #d1d5db;border-radius:7px;padding:10px;font-family:ui-monospace,Menlo,monospace"></textarea>
        </div>
      </div>
      <div class="admin-card admin-preview-pane" v-html="html"></div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../../api'

const body = ref('')
const html = ref('')
const error = ref('')
const message = ref('')
const saving = ref(false)

async function preview() {
  try {
    const res = await api.post('/admin/markdown/preview', { body: body.value })
    html.value = res.html || ''
  } catch (e) {
    error.value = e.message
  }
}
async function save() {
  error.value = ''
  message.value = ''
  saving.value = true
  try {
    await api.put('/admin/about', { body: body.value })
    message.value = '保存成功'
    preview()
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  try {
    const res = await api.get('/admin/about')
    body.value = res.body || ''
    preview()
  } catch (e) {
    error.value = e.message
  }
})
</script>
