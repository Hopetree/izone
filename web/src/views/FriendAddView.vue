<template>
  <div class="container">
    <div class="narrow-page">
      <header class="section-head">
        <div class="section-head__main">
          <h1>申请友链</h1>
        </div>
        <router-link class="btn" to="/friend/"><AppIcon name="angle-left" />返回友链</router-link>
      </header>

      <div v-if="notice.text" class="form-notice" :class="`form-notice--${notice.type}`" role="status">
        <AppIcon :name="notice.type === 'success' ? 'check' : 'warning'" />
        <span>{{ notice.text }}</span>
      </div>

      <div class="info-grid">
        <section class="panel">
          <h2 class="panel__title">本站信息</h2>
          <dl class="info-list">
            <div><dt>本站名称</dt><dd>{{ site.config.site_logo_name }}</dd></div>
            <div><dt>本站地址</dt><dd>{{ site.config.site_url }}</dd></div>
            <div><dt>本站描述</dt><dd>{{ site.config.site_description }}</dd></div>
            <div><dt>本站图标</dt><dd><code>{{ site.config.site_url }}/static/blog/img/brand-logo.png</code></dd></div>
          </dl>
        </section>
        <section class="panel">
          <h2 class="panel__title">申请要求</h2>
          <ul class="check-list">
            <li><AppIcon name="check" />贵站是独立博客，且已添加本站为友链</li>
            <li><AppIcon name="check" />贵站已经开通 HTTPS 安全认证</li>
            <li><AppIcon name="check" />贵站建站超过半年，且最少有 10 篇以上文章</li>
            <li><AppIcon name="check" />贵站是技术分享为主的博客，且不涉及敏感话题</li>
          </ul>
          <p class="muted" style="margin: 14px 0 0; font-size: 13px">提交后等待管理员审核，审核通过后会显示在友链页面。</p>
        </section>
      </div>

      <div class="apply-cta">
        <button type="button" class="btn btn--primary btn--lg" @click="openModal">
          <AppIcon name="paper-plane" />符合以上条件，提交友链
        </button>
      </div>
    </div>

    <div v-if="showModal" class="modal-overlay" @click.self="closeModal">
      <div class="modal-card" role="dialog" aria-modal="true" aria-label="提交友链">
        <div class="modal-card__head">
          <h3>提交友链</h3>
          <button type="button" class="modal-close" aria-label="关闭" @click="closeModal">&times;</button>
        </div>
        <form class="modal-card__body" @submit.prevent="submit">
          <div v-if="formError" class="form-feedback" role="alert">
            <AppIcon name="warning" />
            <span>{{ formError }}</span>
          </div>
          <label class="form-field">
            <span>网站名称（8 字内）</span>
            <input v-model="form.name" type="text" maxlength="8" placeholder="如：TendCode" />
          </label>
          <label class="form-field">
            <span>网站友链地址（https 开头）</span>
            <input v-model="form.link" type="text" maxlength="80" placeholder="如：https://example.com/friend/" />
            <small>请填写友情链接地址以便查看贵站信息，平台会自动提取主页地址作为外链。</small>
          </label>
          <label class="form-field">
            <span>网站描述（30 字内）</span>
            <input v-model="form.description" type="text" maxlength="30" placeholder="如：Go 自建博客，热爱编程" />
          </label>
          <div class="modal-card__foot">
            <button type="button" class="btn" @click="closeModal">取消</button>
            <button type="submit" class="btn btn--primary" :disabled="submitting">
              {{ submitting ? '提交中...' : '提交申请' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onBeforeUnmount } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { site, loadSite } from '../state'

const showModal = ref(false)
const submitting = ref(false)
const formError = ref('')
const notice = reactive({ type: '', text: '' })
const form = reactive({ name: '', description: '', link: '' })

function closeModal() {
  showModal.value = false
  formError.value = ''
}
function openModal() {
  formError.value = ''
  notice.type = ''
  notice.text = ''
  showModal.value = true
}

useMeta({
  title: '友情链接，申请友联',
  description: '申请友情链接',
  keywords: 'friend页面,友情链接,申请友联',
})

async function submit() {
  const name = form.name.trim()
  const link = form.link.trim()
  const description = form.description.trim()
  if (!name || !link || !description) {
    formError.value = '请填写完整的网站名称、友链地址和网站描述。'
    return
  }
  const regex = /^https:\/\/([\w.-]+)\.([a-z]{2,})(\/\S*)?$/i
  if (!regex.test(link)) {
    formError.value = '请填写以 https:// 开头的合法网站地址。'
    return
  }
  formError.value = ''
  submitting.value = true
  try {
    await api.post('/friend-links/apply', { name, link, description })
    closeModal()
    form.name = ''
    form.link = ''
    form.description = ''
    notice.type = 'success'
    notice.text = '申请已提交，管理员审核通过后会展示在友链页面，请勿重复提交。'
  } catch (e) {
    formError.value = '提交失败：' + (e.message || '请检查填写内容后重试')
  } finally {
    submitting.value = false
  }
}

function onKey(e) {
  if (e.key === 'Escape' && showModal.value) closeModal()
}
onMounted(() => {
  loadSite()
  document.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => document.removeEventListener('keydown', onKey))
</script>
