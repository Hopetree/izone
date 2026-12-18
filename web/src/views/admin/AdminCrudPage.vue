<template>
  <div>
    <div class="admin-page-head">
      <h2>{{ config.title }}</h2>
      <button class="admin-btn primary" @click="openCreate">新增</button>
    </div>
    <div v-if="error && !showModal" class="admin-error">{{ error }}</div>
    <div v-if="message && !showModal" class="admin-success">{{ message }}</div>

    <div class="admin-card">
      <div style="overflow-x:auto">
        <table class="admin-table">
          <thead>
            <tr>
              <th v-for="col in config.columns" :key="col.key">{{ col.label }}</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in items" :key="row.id">
              <td v-for="col in config.columns" :key="col.key" style="max-width: 340px; overflow-wrap: anywhere">
                <template v-if="col.type === 'bool'">{{ row[col.key] ? '是' : '否' }}</template>
                <template v-else-if="col.type === 'image'">
                  <img v-if="row[col.key]" :src="mediaUrl(row[col.key])" alt="" style="height: 32px; border-radius: 4px" />
                </template>
                <template v-else>{{ row[col.key] ?? '-' }}</template>
              </td>
              <td>
                <div class="admin-actions">
                  <button class="admin-btn sm" @click="openEdit(row)">编辑</button>
                  <button class="admin-btn sm danger" @click="remove(row)">删除</button>
                </div>
              </td>
            </tr>
            <tr v-if="!items.length"><td :colspan="config.columns.length + 1" style="text-align:center;color:#6b7280">暂无数据</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <div v-if="showModal" class="admin-modal-mask" @click.self="showModal = false">
      <div class="admin-modal">
        <h3>{{ editingId ? '编辑' : '新增' }}{{ config.title }}</h3>
        <div v-if="error" class="admin-error">{{ error }}</div>
        <div class="admin-form-grid">
          <div v-for="field in config.fields" :key="field.key" class="admin-field"
               :class="{ full: field.type === 'textarea' || field.type === 'image' || field.type === 'checkbox' }">
            <label v-if="field.type !== 'checkbox'">{{ field.label }} <span v-if="field.required">*</span></label>
            <template v-if="field.type === 'textarea'">
              <textarea v-model="form[field.key]" :rows="field.rows || 4"></textarea>
            </template>
            <template v-else-if="field.type === 'checkbox'">
              <label style="display:flex;align-items:center;gap:8px;font-weight:400">
                <input v-model="form[field.key]" type="checkbox" />{{ field.label }}
              </label>
            </template>
            <template v-else-if="field.type === 'select'">
              <select v-model="form[field.key]">
                <option value="">请选择</option>
                <option v-for="opt in getOptions(field)" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
              </select>
            </template>
            <template v-else-if="field.type === 'image'">
              <div style="display:flex;gap:8px;align-items:center">
                <input v-model="form[field.key]" type="text" placeholder="图片地址或上传" style="flex:1" />
                <button class="admin-btn" type="button" @click="triggerUpload(field.key)">上传</button>
                <input :ref="(el) => setFileInput(field.key, el)" type="file" accept="image/*" style="display:none"
                       @change="onUpload($event, field.key)" />
              </div>
              <img v-if="form[field.key]" :src="mediaUrl(form[field.key])" alt="" style="max-height: 90px; margin-top: 8px; border-radius: 6px" />
            </template>
            <template v-else>
              <input v-model="form[field.key]" :type="field.type === 'number' ? 'number' : 'text'" />
            </template>
            <span v-if="field.hint" class="hint">{{ field.hint }}</span>
          </div>
        </div>
        <div class="admin-actions" style="justify-content:flex-end;margin-top:18px">
          <button class="admin-btn" type="button" @click="showModal = false">取消</button>
          <button class="admin-btn primary" type="button" :disabled="saving" @click="save">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, nextTick } from 'vue'
import { api } from '../../api'
import { mediaUrl } from '../../utils'
import { sidebar, loadSite } from '../../state'
import { crudConfigs } from './adminConfigs'

const props = defineProps({ configKey: { type: String, required: true } })
const config = computed(() => crudConfigs[props.configKey])
const items = ref([])
const optionsMap = reactive({})
const showModal = ref(false)
const editingId = ref(null)
const form = reactive({})
const error = ref('')
const message = ref('')
const saving = ref(false)
const fileInputs = {}

function setFileInput(key, el) {
  if (el) fileInputs[key] = el
}

async function loadOptions() {
  const resources = new Set()
  for (const f of config.value.fields) {
    if (f.optionsFrom?.resource) resources.add(f.optionsFrom.resource)
  }
  for (const res of resources) {
    if (!optionsMap[res]) {
      try {
        optionsMap[res] = await api.get(`/admin/${res}`)
      } catch {
        optionsMap[res] = []
      }
    }
  }
}

function getOptions(field) {
  if (field.options) return field.options
  if (field.optionsFrom) {
    const list = optionsMap[field.optionsFrom.resource] || []
    return list.map((it) => ({ value: it[field.optionsFrom.value], label: it[field.optionsFrom.label] }))
  }
  return []
}

async function load() {
  error.value = ''
  try {
    items.value = await api.get(`/admin/${config.value.resource}`)
  } catch (e) {
    error.value = e.message
  }
}

function resetForm(row = null) {
  for (const k of Object.keys(form)) delete form[k]
  const defaults = JSON.parse(JSON.stringify(config.value.defaults || {}))
  if (row) {
    for (const f of config.value.fields) {
      form[f.key] = row[f.key] ?? defaults[f.key] ?? ''
    }
  } else {
    Object.assign(form, defaults)
    for (const f of config.value.fields) {
      if (!(f.key in form)) form[f.key] = f.type === 'checkbox' ? false : ''
    }
  }
}

async function openCreate() {
  error.value = ''
  message.value = ''
  editingId.value = null
  await loadOptions()
  resetForm()
  for (const f of config.value.fields) {
    if (f.type === 'select' && f.optionsFrom && (form[f.key] === '' || form[f.key] == null)) {
      const opts = getOptions(f)
      if (opts.length) form[f.key] = opts[0].value
    }
  }
  showModal.value = true
}

async function openEdit(row) {
  error.value = ''
  message.value = ''
  editingId.value = row.id
  await loadOptions()
  resetForm(row)
  showModal.value = true
}

function buildPayload() {
  const payload = {}
  for (const f of config.value.fields) {
    let v = form[f.key]
    if (f.type === 'number') {
      v = v === '' || v == null ? 0 : Number(v)
    } else if (f.type === 'checkbox') {
      v = !!v
    } else if (f.type === 'select' && f.valueType === 'number') {
      v = v === '' || v == null ? 0 : Number(v)
    }
    payload[f.key] = v
  }
  return payload
}

async function save() {
  error.value = ''
  saving.value = true
  try {
    if (editingId.value) {
      await api.put(`/admin/${config.value.resource}/${editingId.value}`, buildPayload())
    } else {
      await api.post(`/admin/${config.value.resource}`, buildPayload())
    }
    sidebar.loaded = false
    if (config.value.resource === 'menu-links') loadSite(true)
    showModal.value = false
    message.value = '保存成功'
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

async function remove(row) {
  if (!window.confirm(`确定删除这条${config.value.title}记录吗？`)) return
  error.value = ''
  try {
    await api.del(`/admin/${config.value.resource}/${row.id}`)
    sidebar.loaded = false
    if (config.value.resource === 'menu-links') loadSite(true)
    message.value = '删除成功'
    await load()
  } catch (e) {
    error.value = e.message
  }
}

function triggerUpload(key) {
  fileInputs[key]?.click()
}

async function onUpload(e, key) {
  const file = e.target.files?.[0]
  if (!file) return
  try {
    const res = await api.upload(file)
    form[key] = res.url
  } catch (err) {
    error.value = err.message
  }
  e.target.value = ''
}

watch(() => props.configKey, () => {
  showModal.value = false
  error.value = ''
  message.value = ''
  items.value = []
  load()
}, { immediate: true })
</script>
