<template>
  <div>
    <div class="admin-page-head">
      <h2>站点配置</h2>
      <button class="admin-btn primary" :disabled="saving" @click="save">{{ saving ? '保存中...' : '保存配置' }}</button>
    </div>
    <div v-if="error" class="admin-error">{{ error }}</div>
    <div v-if="message" class="admin-success">{{ message }}</div>
    <div class="admin-card">
      <div class="admin-form-grid">
        <div class="admin-field">
          <label>网站 LOGO 名称（site_logo_name）</label>
          <input v-model="model.site_logo_name" type="text" />
        </div>
        <div class="admin-field">
          <label>主页标题（site_base_title）</label>
          <input v-model="model.site_base_title" type="text" />
        </div>
        <div class="admin-field">
          <label>标题后缀（site_end_title）</label>
          <input v-model="model.site_end_title" type="text" />
        </div>
        <div class="admin-field">
          <label>建站日期（site_create_date，YYYY-MM-DD）</label>
          <input v-model="model.site_create_date" type="text" placeholder="2018-03-28" />
        </div>
        <div class="admin-field full">
          <label>网站描述（site_description）</label>
          <textarea v-model="model.site_description" rows="3"></textarea>
        </div>
        <div class="admin-field full">
          <label>网站关键词（site_keywords）</label>
          <input v-model="model.site_keywords" type="text" />
        </div>
        <div class="admin-field">
          <label>个人 Github（site_github）</label>
          <input v-model="model.site_github" type="text" />
        </div>
        <div class="admin-field">
          <label>ICP 备案号（site_icp_number）</label>
          <input v-model="model.site_icp_number" type="text" />
        </div>
        <div class="admin-field">
          <label>友盟统计脚本（site_cnzz_protocol）</label>
          <textarea v-model="model.site_cnzz_protocol" rows="3"></textarea>
        </div>
        <div class="admin-field">
          <label>51.la 统计脚本（site_la51_protocol）</label>
          <textarea v-model="model.site_la51_protocol" rows="3"></textarea>
        </div>
        <div class="admin-field full">
          <label>站长验证代码（site_verification，HTML）</label>
          <textarea v-model="model.site_verification" rows="3"></textarea>
        </div>
        <div class="admin-field">
          <label>站点协议（site_http_type）</label>
          <CustomSelect v-model="model.site_http_type" :options="httpTypeOptions" placeholder="请选择协议" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { api } from '../../api'
import { loadSite } from '../../state'
import CustomSelect from '../../components/CustomSelect.vue'

const httpTypeOptions = [
  { label: 'http', value: 'http' },
  { label: 'https', value: 'https' },
]
const model = reactive({})
const error = ref('')
const message = ref('')
const saving = ref(false)

async function load() {
  try {
    const data = await api.get('/admin/site-config')
    for (const k of Object.keys(model)) delete model[k]
    Object.assign(model, data)
  } catch (e) {
    error.value = e.message
  }
}

async function save() {
  error.value = ''
  message.value = ''
  saving.value = true
  try {
    await api.put('/admin/site-config', { ...model })
    await loadSite(true)
    message.value = '保存成功'
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}
onMounted(load)
</script>
