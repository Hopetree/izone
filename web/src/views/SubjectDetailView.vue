<template>
  <div class="subject-page">
    <div v-if="notFound" class="container">
      <div class="state-page">
        <EmptyState
          code="404"
          icon="file-text"
          title="文章不存在或已删除"
          description="这篇专题文章可能已被删除、移至草稿，或者链接中的地址有误。"
        >
          <router-link class="btn btn--primary" to="/"><AppIcon name="home" />返回首页</router-link>
          <router-link class="btn" to="/subject/"><AppIcon name="book" />查看全部专题</router-link>
        </EmptyState>
      </div>
    </div>
    <div v-else-if="article" class="subject-layout">
      <!-- 移动端：专题目录折叠面板 -->
      <details v-if="treeTopics.length" class="subject-mobile-tree print-none">
        <summary>
          <span><AppIcon name="book" /> {{ article.subject_name }} · 专题目录</span>
          <AppIcon name="angle-down" />
        </summary>
        <div class="subject-mobile-tree__body">
          <template v-for="topic in treeTopics" :key="topic.id">
            <div class="mobile-topic-title">{{ topic.name }}（{{ (topic.articles || []).length }}）</div>
            <ul>
              <li v-for="each in topic.articles || []" :key="each.id">
                <router-link :class="{ 'is-active': each.slug === article.slug }"
                             :to="`/subject/article/${encodeSlug(each.slug)}/`">
                  {{ each.topic_short_title || each.title }}
                </router-link>
              </li>
            </ul>
          </template>
        </div>
      </details>

      <!-- 左：专题目录树 -->
      <aside class="subject-tree print-none">
        <div class="side-card">
          <div class="side-card__title"><AppIcon name="book" /><span>{{ article.subject_name }}</span></div>
          <ul class="tree-list">
            <li v-for="topic in treeTopics" :key="topic.id">
              <button type="button" class="tree-topic"
                      :class="{ 'is-active': article.topic_id === topic.id }"
                      @click="toggleTopic(topic.id)">
                <span>{{ topic.name }}</span>
                <AppIcon :name="isExpanded(topic.id) ? 'angle-down' : 'angle-right'" />
              </button>
              <ul v-show="isExpanded(topic.id)" class="tree-articles">
                <li v-for="each in topic.articles || []" :key="each.id">
                  <router-link :class="{ 'is-active': each.slug === article.slug }"
                               :to="`/subject/article/${encodeSlug(each.slug)}/`">
                    {{ each.topic_short_title || each.title }}
                  </router-link>
                </li>
              </ul>
            </li>
          </ul>
        </div>
      </aside>

      <!-- 中：正文 -->
      <div class="subject-main">
        <article class="article-card">
          <header class="article-header">
            <router-link class="category-chip" :to="`/subject/${article.subject_id}/`">{{ article.subject_name }}</router-link>
            <h1>{{ article.title }}</h1>
            <div class="article-meta">
              <span><AppIcon name="calendar-o" />发表于 {{ formatDate(article.created_at, 'ymd') }}</span>
              <span><AppIcon name="eye" />阅读 {{ article.views }}</span>
              <span v-if="article.updated_at"><AppIcon name="pencil" />更新于 {{ formatDate(article.updated_at, 'ymd') }}</span>
            </div>
          </header>

          <div class="article-body prose" ref="bodyRef" v-html="article.body_html"></div>

          <footer class="article-footer">
            <div class="copyright-box print-none">
              <p><strong>版权声明</strong><span>如无特殊说明，文章均为本站原创，转载请注明出处</span></p>
              <p><strong>本文链接</strong><code>{{ site.config.site_url }}{{ article.url }}</code></p>
              <p><strong>许可协议</strong><a href="https://creativecommons.org/licenses/by-nc/4.0/" target="_blank" rel="noopener">署名-非商业性使用 4.0 国际许可协议</a></p>
            </div>
            <div v-if="(article.tags || []).length" class="tag-list print-none">
              <router-link v-for="tag in article.tags" :key="tag.id" class="tag-pill"
                           :to="`/tag/${encodeSlug(tag.slug)}/`">#{{ tag.name }}</router-link>
            </div>
          </footer>
        </article>

        <nav v-if="article.prev || article.next" class="post-pager print-none" aria-label="上一篇 / 下一篇">
          <router-link v-if="article.prev" class="pager-card" :to="article.prev.url" :title="article.prev.title">
            <small><AppIcon name="angle-left" /> 上一篇</small>
            <span class="pager-card__title">{{ article.prev.title }}</span>
          </router-link>
          <span v-else></span>
          <router-link v-if="article.next" class="pager-card pager-card--next" :to="article.next.url" :title="article.next.title">
            <small>下一篇 <AppIcon name="angle-right" /></small>
            <span class="pager-card__title">{{ article.next.title }}</span>
          </router-link>
        </nav>
      </div>

      <!-- 右：本文大纲 -->
      <aside class="toc-sidebar print-none">
        <div class="side-card toc-card">
          <div class="side-card__title">
            <span><AppIcon name="list-ul" />本文大纲</span>
            <button type="button" class="icon-btn" title="下载 Markdown 原文" aria-label="下载 Markdown 原文" @click="downloadMarkdown">
              <AppIcon name="download" />
            </button>
          </div>
          <div ref="tocRef" class="toc-body">
            <div v-if="article.toc" v-html="article.toc"></div>
            <p v-else class="toc-empty">本文暂无目录</p>
          </div>
        </div>
      </aside>
    </div>

    <div v-if="lightbox" class="lightbox" @click.self="lightbox = ''">
      <button type="button" class="lightbox__close" aria-label="关闭" @click="lightbox = ''">&times;</button>
      <img class="lightbox__img" :src="lightbox" alt="预览图片" />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { site } from '../state'
import { useMeta } from '../meta'
import { formatDate, encodeSlug } from '../utils'
import EmptyState from '../components/EmptyState.vue'
import { enhanceArticle } from '../articleEnhance'

const route = useRoute()
const router = useRouter()
const article = ref(null)
const notFound = ref(false)
const lightbox = ref('')
const bodyRef = ref(null)
const tocRef = ref(null)
const expanded = ref(new Set())
const slug = computed(() => route.params.slug)

const treeTopics = computed(() => (article.value?.subject_tree || []).filter((t) => (t.articles || []).length > 0))

useMeta({
  title: () => (article.value ? `${article.value.title}_${article.value.topic_name || ''}` : '文章'),
  description: () => article.value?.summary || site.config.site_description,
  keywords: () => (article.value?.tags || []).map((t) => t.name).join(','),
})

function isExpanded(id) {
  return expanded.value.has(id)
}
function toggleTopic(id) {
  const next = new Set(expanded.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expanded.value = next
}
async function downloadMarkdown() {
  const current = article.value
  if (!current) return
  try {
    const data = await api.get(`/articles/${encodeURIComponent(current.slug)}?raw=1`)
    const markdown = typeof data?.body === 'string' ? data.body : ''
    const blob = new Blob([markdown], { type: 'text/markdown;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${current.slug || 'article'}.md`
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(url), 0)
  } catch (e) {
    console.error(e)
  }
}
function openLightbox(src) {
  lightbox.value = src
}
function onKey(e) {
  if (e.key === 'Escape') lightbox.value = ''
}

let tocClickHandler = null
let tocScrollHandler = null

function cleanupToc() {
  if (tocClickHandler && tocRef.value) tocRef.value.removeEventListener('click', tocClickHandler)
  if (tocScrollHandler) window.removeEventListener('scroll', tocScrollHandler)
  tocClickHandler = null
  tocScrollHandler = null
}

function setupToc() {
  cleanupToc()
  nextTick(() => {
    const tocEl = tocRef.value
    if (!tocEl) return
    const links = Array.from(tocEl.querySelectorAll('.toc a'))
    if (!links.length) return
    if (!links.some((l) => l.classList.contains('active'))) links[0].classList.add('active')
    tocClickHandler = (e) => {
      const a = e.target.closest('a[href^="#"]')
      if (!a) return
      e.preventDefault()
      const id = decodeURIComponent(a.getAttribute('href').slice(1))
      const target = document.getElementById(id)
      if (!target) return
      const top = target.getBoundingClientRect().top + window.scrollY - 84
      window.scrollTo({ top, behavior: 'smooth' })
      history.replaceState(null, '', '#' + encodeURIComponent(id))
    }
    tocEl.addEventListener('click', tocClickHandler)
    tocScrollHandler = () => {
      const scrollPos = window.scrollY
      let current = null
      for (const a of links) {
        const id = decodeURIComponent(a.getAttribute('href').slice(1))
        const target = document.getElementById(id)
        if (target && target.getBoundingClientRect().top + window.scrollY <= scrollPos + 90) {
          current = a
        }
      }
      links.forEach((l) => l.classList.remove('active'))
      if (current) current.classList.add('active')
    }
    window.addEventListener('scroll', tocScrollHandler, { passive: true })
  })
}

function enhance() {
  nextTick(() => {
    if (bodyRef.value && article.value) {
      enhanceArticle(bodyRef.value, { hasMermaid: article.value.has_mermaid, onImageClick: openLightbox })
    }
    setupToc()
  })
}

async function load() {
  article.value = null
  notFound.value = false
  try {
    const data = await api.get(`/articles/${encodeURIComponent(slug.value)}?track=1`)
    if (!data.topic_id) {
      router.replace(`/article/${encodeURIComponent(data.slug)}/`)
      return
    }
    article.value = data
    const set = new Set()
    if (data.topic_id) set.add(data.topic_id)
    expanded.value = set
    enhance()
  } catch (e) {
    if (e.status === 404) notFound.value = true
    console.error(e)
  }
}

watch(slug, load, { immediate: true })
watch(() => article.value?.body_html, enhance)

onMounted(() => document.addEventListener('keydown', onKey))
onBeforeUnmount(() => {
  cleanupToc()
  document.removeEventListener('keydown', onKey)
})
</script>
