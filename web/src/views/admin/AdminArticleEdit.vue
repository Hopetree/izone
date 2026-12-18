<template>
  <div>
    <div class="admin-page-head">
      <h2>{{ isEdit ? '编辑文章' : '写新文章' }}</h2>
      <div class="admin-actions">
        <router-link class="admin-btn" to="/admin/articles">返回列表</router-link>
        <button class="admin-btn primary" :disabled="saving" @click="save">{{ saving ? '保存中...' : '保存文章' }}</button>
      </div>
    </div>
    <div v-if="error" class="admin-error">{{ error }}</div>

    <div class="admin-card">
      <div class="admin-form-grid">
        <div class="admin-field" style="grid-column: span 2">
          <label>标题 *</label>
          <input v-model="form.title" type="text" maxlength="150" placeholder="文章标题" />
        </div>
        <div class="admin-field">
          <label>Slug（URL 标识）</label>
          <input v-model="form.slug" type="text" maxlength="80" placeholder="留空自动生成" />
        </div>
        <div class="admin-field">
          <label>分类 *</label>
          <CustomSelect v-model="form.category_id" :options="categoryOptions" placeholder="请选择分类" />
        </div>
        <div class="admin-field full">
          <label>摘要（SEO description，建议 120 字内）</label>
          <input v-model="form.summary" type="text" maxlength="230" placeholder="留空会根据正文自动生成" />
        </div>
        <div class="admin-field">
          <label>封面图</label>
          <div style="display:flex;gap:8px;align-items:center">
            <input v-model="form.img_link" type="text" placeholder="图片地址或上传" style="flex:1" />
            <button class="admin-btn" type="button" @click="coverInput?.click()">上传</button>
            <input ref="coverInput" type="file" accept="image/*" style="display:none" @change="onCoverUpload" />
          </div>
          <img v-if="form.img_link" :src="mediaUrl(form.img_link)" alt="封面预览" style="max-height:90px;margin-top:8px;border-radius:6px" />
        </div>
        <div class="admin-field">
          <label>文章专题 / 主题</label>
          <CustomSelect v-model="form.topic_id" :options="topicOptions" placeholder="不属于专题" />
        </div>
        <div class="admin-field">
          <label>主题内排序（topic_order）</label>
          <input v-model="form.topic_order" type="number" placeholder="默认 99" />
        </div>
        <div class="admin-field">
          <label>主题短标题</label>
          <input v-model="form.topic_short_title" type="text" maxlength="50" placeholder="专题页目录中显示的短标题" />
        </div>
        <div class="admin-field checkbox">
          <input id="is_top" v-model="form.is_top" type="checkbox" />
          <label for="is_top" style="padding:0">置顶</label>
          <input id="is_publish" v-model="form.is_publish" type="checkbox" style="margin-left:16px" />
          <label for="is_publish" style="padding:0">发布</label>
        </div>
        <div class="admin-field full">
          <label>标签 <span class="hint" style="font-weight:400;margin-left:6px">点击左侧条目移入右侧，支持搜索</span></label>
          <TransferSelect v-model="form.tag_ids" :options="tagOptions" left-title="未选标签" right-title="已选标签"
                          left-placeholder="搜索标签..." right-placeholder="搜索已选标签..." />
        </div>
        <div class="admin-field full">
          <label>关键词（SEO keywords） <span class="hint" style="font-weight:400;margin-left:6px">点击左侧条目移入右侧，支持搜索</span></label>
          <TransferSelect v-model="form.keyword_ids" :options="keywordOptions" left-title="未选关键词" right-title="已选关键词"
                          left-placeholder="搜索关键词..." right-placeholder="搜索已选关键词..." />
        </div>
      </div>
    </div>

    <div class="admin-card" style="margin-top: 16px">
      <div class="admin-page-head" style="margin-bottom: 10px">
        <h3 style="font-size: 16px; margin: 0; font-weight: 600">正文（Markdown）*</h3>
        <div class="admin-actions">
          <button class="admin-btn" type="button" @click="bodyInput?.click()">插入图片</button>
          <input ref="bodyInput" type="file" accept="image/*" style="display:none" @change="onBodyUpload" />
          <button class="admin-btn" type="button" :disabled="previewing" @click="preview">{{ previewing ? '渲染中...' : '预览' }}</button>
        </div>
      </div>
      <div class="admin-article-editor">
        <div class="editor-pane">
          <textarea ref="bodyTextarea" v-model="form.body" placeholder="支持 Markdown 与博客扩展语法"></textarea>
        </div>
        <div class="admin-preview-pane">
          <div v-if="!previewHtml" style="color:#6b7280;font-size:13px">点击「预览」查看渲染效果</div>
          <div ref="previewRef" v-html="previewHtml"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import { mediaUrl } from '../../utils'
import { sidebar, loadSidebar } from '../../state'
import { enhanceArticle } from '../../articleEnhance'
import CustomSelect from '../../components/CustomSelect.vue'
import TransferSelect from '../../components/TransferSelect.vue'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)

const categories = ref([])
const tags = ref([])
const keywords = ref([])
const topics = ref([])
const error = ref('')
const saving = ref(false)
const previewing = ref(false)
const previewHtml = ref('')
const previewRef = ref(null)
const coverInput = ref(null)
const bodyInput = ref(null)
const bodyTextarea = ref(null)

const categoryOptions = computed(() => categories.value.map((c) => ({ label: c.name, value: c.id })))
const tagOptions = computed(() => tags.value.map((t) => ({ label: t.name, value: t.id })))
const keywordOptions = computed(() => keywords.value.map((k) => ({ label: k.name, value: k.id })))
const topicOptions = computed(() => [
  { label: '不属于专题', value: '' },
  ...topics.value.map((t) => ({ label: `${t.subject_name} / ${t.name}`, value: t.id })),
])

const form = reactive({
  title: '',
  slug: '',
  summary: '',
  body: '',
  img_link: 'article/default/default.png',
  is_top: false,
  is_publish: true,
  category_id: '',
  topic_id: '',
  topic_order: '',
  topic_short_title: '',
  tag_ids: [],
  keyword_ids: [],
})

async function loadOptions() {
  try {
    const [cats, tgs, kws, tps] = await Promise.all([
      api.get('/admin/categories'),
      api.get('/admin/tags'),
      api.get('/admin/keywords'),
      api.get('/admin/topics'),
    ])
    categories.value = cats || []
    tags.value = tgs || []
    keywords.value = kws || []
    topics.value = tps || []
    if (!isEdit.value && categories.value.length && !form.category_id) {
      form.category_id = categories.value[0].id
    }
  } catch (e) {
    error.value = e.message
  }
}

async function loadArticle() {
  try {
    const data = await api.get(`/admin/articles/${route.params.id}`)
    Object.assign(form, {
      title: data.title || '',
      slug: data.slug || '',
      summary: data.summary || '',
      body: data.body || '',
      img_link: data.img_link || '',
      is_top: !!data.is_top,
      is_publish: !!data.is_publish,
      category_id: data.category_id || '',
      topic_id: data.topic_id ?? '',
      topic_order: data.topic_order ?? '',
      topic_short_title: data.topic_short_title || '',
      tag_ids: data.tag_ids || [],
      keyword_ids: data.keyword_ids || [],
    })
  } catch (e) {
    error.value = e.message
  }
}

function buildPayload() {
  return {
    title: form.title.trim(),
    slug: form.slug.trim(),
    summary: form.summary.trim(),
    body: form.body,
    img_link: form.img_link.trim(),
    is_top: !!form.is_top,
    is_publish: !!form.is_publish,
    category_id: Number(form.category_id) || 0,
    topic_id: form.topic_id === '' || form.topic_id == null ? null : Number(form.topic_id),
    topic_order: form.topic_order === '' || form.topic_order == null ? null : Number(form.topic_order),
    topic_short_title: form.topic_short_title.trim() || null,
    tag_ids: (form.tag_ids || []).map(Number),
    keyword_ids: (form.keyword_ids || []).map(Number),
  }
}

async function save() {
  error.value = ''
  if (!form.title.trim()) { error.value = '标题不能为空'; return }
  if (!form.body.trim()) { error.value = '正文不能为空'; return }
  if (!form.category_id) { error.value = '请选择分类'; return }
  saving.value = true
  try {
    if (isEdit.value) {
      await api.put(`/admin/articles/${route.params.id}`, buildPayload())
    } else {
      await api.post('/admin/articles', buildPayload())
    }
    sidebar.loaded = false
    loadSidebar(true)
    router.push('/admin/articles')
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

async function uploadFile(file) {
  const res = await api.upload(file)
  return res.url
}

async function onCoverUpload(e) {
  const file = e.target.files?.[0]
  if (!file) return
  try {
    form.img_link = await uploadFile(file)
  } catch (err) {
    error.value = err.message
  }
  e.target.value = ''
}

async function onBodyUpload(e) {
  const file = e.target.files?.[0]
  if (!file) return
  try {
    const url = await uploadFile(file)
    const ta = bodyTextarea.value
    const pos = ta ? (ta.selectionStart ?? form.body.length) : form.body.length
    const snippet = `\n![image](${url})\n`
    form.body = form.body.slice(0, pos) + snippet + form.body.slice(pos)
    await nextTick()
    if (ta) {
      ta.focus()
      ta.selectionStart = ta.selectionEnd = pos + snippet.length
    }
  } catch (err) {
    error.value = err.message
  }
  e.target.value = ''
}

async function preview() {
  previewing.value = true
  try {
    const res = await api.post('/admin/markdown/preview', { body: form.body })
    previewHtml.value = res.html || ''
    await nextTick()
    if (previewRef.value) enhanceArticle(previewRef.value, { hasMermaid: res.has_mermaid })
  } catch (err) {
    error.value = err.message
  } finally {
    previewing.value = false
  }
}

onMounted(async () => {
  await loadOptions()
  if (isEdit.value) await loadArticle()
})
</script>
