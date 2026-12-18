<template>
  <div class="container">
    <div class="row justify-content-center">
      <div class="col-lg-9">
        <div class="friend-block">
          <h2>先友后链</h2>
          <div class="friend-add">
            <p><strong>本站名称：</strong>{{ site.config.site_logo_name }}</p>
            <p><strong>本站地址：</strong>{{ site.config.site_url }}</p>
            <p><strong>本站描述：</strong>{{ site.config.site_description }}</p>
            <p><strong>本站图标：</strong>{{ site.config.site_url }}/static/blog/img/friend.png</p>
          </div>
          <h2>申请要求</h2>
          <div class="friend-add">
            <p>贵站是独立博客，且已添加本站为友链</p>
            <p>贵站已经开通 HTTPS 安全认证</p>
            <p>贵站建站超过半年，且最少有 10 篇以上文章</p>
            <p>贵站是技术分享为主的博客，且不涉及敏感话题</p>
          </div>
          <h2>提交友链</h2>
          <div class="friend-post">
            <p class="text-muted small">提交友链后等待管理员审核，审核通过后会显示在友链页面</p>
            <div class="friend-post-btn">
              <a class="my-2" href="#" @click.prevent="showModal = true">符合以上条件</a>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="showModal" class="modal fade show d-block" tabindex="-1" role="dialog" style="z-index: 1050">
      <div class="modal-dialog" role="document">
        <div class="modal-content izone-container">
          <div class="modal-header">
            <h5 class="modal-title">提交友链</h5>
            <button type="button" class="close" aria-label="Close" @click="showModal = false">
              <span aria-hidden="true">&times;</span>
            </button>
          </div>
          <div class="modal-body">
            <form @submit.prevent="submit">
              <div class="form-group">
                <label class="col-form-label" for="link-name">网站名称(8字内)</label>
                <input v-model="form.name" type="text" maxlength="8" class="form-control" placeholder="如：TendCode" id="link-name" />
              </div>
              <div class="form-group">
                <label class="col-form-label" for="link-link">网站友链地址(https开头)</label>
                <div class="small text-muted mb-2">注：请填写友情链接地址以便查看贵站信息，平台会自动提取主页地址作为外链</div>
                <input v-model="form.link" type="text" maxlength="50" placeholder="如：https://tendcode.com/friend/" class="form-control" id="link-link" />
              </div>
              <div class="form-group">
                <label class="col-form-label" for="link-description">网站描述(30字内)</label>
                <input v-model="form.description" type="text" maxlength="30" placeholder="如：Go 自建博客，热爱编程" class="form-control" id="link-description" />
              </div>
            </form>
          </div>
          <div class="modal-footer">
            <button type="button" class="btn btn-info" :disabled="submitting" @click="submit">
              {{ submitting ? '提交中...' : '提交' }}
            </button>
          </div>
        </div>
      </div>
    </div>
    <div v-if="showModal" class="modal-backdrop fade show"></div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onBeforeUnmount } from 'vue'
import { api } from '../api'
import { useMeta } from '../meta'
import { site, loadSite } from '../state'

const showModal = ref(false)
const submitting = ref(false)
const form = reactive({ name: '', description: '', link: '' })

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
    window.alert('🤔️有空值，不允许提交！！！')
    return
  }
  const regex = /^https:\/\/([\w.-]+)\.([a-z]{2,})(\/\S*)?$/i
  if (!regex.test(link)) {
    window.alert('🤔️非合法https地址，不允许提交！！！')
    return
  }
  submitting.value = true
  try {
    await api.post('/friend-links/apply', { name, link, description })
    showModal.value = false
    form.name = ''
    form.link = ''
    form.description = ''
    setTimeout(() => window.alert('😊提交成功，已通知管理员审核！\n请勿重复提交，谢谢合作🙏'), 200)
  } catch (e) {
    window.alert('😭提交失败：' + (e.message || '请检查格式重试'))
  } finally {
    submitting.value = false
  }
}

function onKey(e) {
  if (e.key === 'Escape') showModal.value = false
}
onMounted(() => {
  loadSite()
  document.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => document.removeEventListener('keydown', onKey))
</script>
