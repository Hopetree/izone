<template>
  <div class="container-fluid">
    <div v-if="notFound" class="text-center py-5">
      <img src="/static/blog/img/404.png" alt="404" style="max-width: 240px" />
      <p class="mt-3">文章不存在或已删除</p>
    </div>
    <div v-else-if="article" class="row justify-content-center">
      <div class="col-lg-2 d-none d-lg-block subject-col-2 subject-block print-none">
        <div class="subject-list f-14 rounded-6">
          <div class="toc-title f-15"><strong>{{ article.subject_name }}</strong></div>
          <div class="subject-article-list">
            <ul>
              <li v-for="topic in treeTopics" :key="topic.id">
                <div class="subject-subcategory collapsible"
                     :class="{ collapsed: !isExpanded(topic.id), 'active-subject': article.topic_id === topic.id }"
                     @click="toggleTopic(topic.id)">
                  <div class="subcategory-title">{{ topic.name }}</div>
                  <div class="caret">
                    <svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false"
                         viewBox="0 0 24 24" class="caret-icon">
                      <path d="M9,19c-0.3,0-0.5-0.1-0.7-0.3c-0.4-0.4-0.4-1,0-1.4l5.3-5.3L8.3,6.7c-0.4-0.4-0.4-1,0-1.4s1-0.4,1.4,0l6,6c0.4,0.4,0.4,1,0,1.4l-6,6C9.5,18.9,9.3,19,9,19z"></path>
                    </svg>
                  </div>
                </div>
                <ul :class="{ collapse: !isExpanded(topic.id) }">
                  <li v-for="each in topic.articles || []" :key="each.id">
                    <router-link :class="{ active: each.slug === article.slug }"
                                 :to="`/subject/article/${encodeSlug(each.slug)}/`">
                      {{ each.topic_short_title || each.title }}
                    </router-link>
                  </li>
                </ul>
              </li>
            </ul>
          </div>
        </div>
      </div>

      <div class="col-lg-7 subject-col-7">
        <nav aria-label="breadcrumb" class="print-none">
          <ol class="breadcrumb bg-white border-0 rounded-6 mb-2 py-2 f-15">
            <li class="breadcrumb-item"><i class="fa fa-home mr-1"></i><router-link to="/">首页</router-link></li>
            <li class="breadcrumb-item">
              <router-link :to="`/subject/${article.subject_id}/`">{{ article.subject_name }}</router-link>
            </li>
            <li class="breadcrumb-item active d-none d-md-block" aria-current="page">{{ sliceText(article.title, 50) }}</li>
            <li class="breadcrumb-item active d-md-none" aria-current="page">当前文章</li>
          </ol>
        </nav>
        <div class="card rounded-6 border-0" id="article">
          <div class="card-body px-2 px-md-3 pb-0">
            <h1 class="card-title text-center font-weight-bold text-info">{{ article.title }}</h1>
            <hr />
            <div class="text-center f-13 print-none">
              <span class="mx-2" :title="`最后编辑于${formatDate(article.updated_at, 'ymd')}`">发表于 {{ formatDate(article.created_at, 'ymd') }}</span>
              <span class="mx-2">阅读 {{ article.views }}</span>
            </div>
            <div class="article-body mt-4 f-17" style="line-height:1.8" ref="bodyRef" v-html="article.body_html"></div>
            <blockquote class="p-1 f-14 print-none" style="border-left: 4px solid #dc3545;">
              <p class="m-1"><strong>版权声明：</strong>如无特殊说明，文章均为本站原创，转载请注明出处</p>
              <p class="m-1"><strong>本文链接：</strong>{{ site.config.site_url }}{{ article.url }}</p>
              <p class="m-1"><strong>许可协议：</strong><a href="https://creativecommons.org/licenses/by-nc/4.0/" target="_blank" rel="noopener">署名-非商业性使用 4.0 国际许可协议</a></p>
            </blockquote>
            <div class="tag-cloud my-4 print-none">
              <router-link v-for="tag in article.tags || []" :key="tag.id" class="tags f-16"
                           :to="`/tag/${encodeSlug(tag.slug)}/`">
                <i class="fa fa-tags mr-1"></i>{{ tag.name }}
              </router-link>
            </div>
          </div>
        </div>
        <div class="more-page-card my-4 print-none">
          <nav class="more-page f-16">
            <ul class="pagination justify-content-between">
              <li class="page-item">
                <router-link v-if="article.prev" :to="article.prev.url" :title="article.prev.title">上一篇</router-link>
              </li>
              <li class="page-item">
                <router-link v-if="article.next" :to="article.next.url" :title="article.next.title">下一篇</router-link>
              </li>
            </ul>
          </nav>
        </div>
      </div>

      <div class="col-lg-2 d-none d-lg-block subject-col-2 toc-block print-none">
        <div class="article-toc f-14 rounded-6">
          <div class="toc-title f-15">
            <strong>大纲</strong>
            <i class="fa fa-print float-right" title="保存为PDF" id="article-print" @click="printPage"></i>
          </div>
          <div ref="tocRef" v-html="article.toc"></div>
        </div>
      </div>
    </div>

    <div v-if="lightbox" class="modal fade show d-block" id="img-to-big" tabindex="-1" role="dialog"
         aria-hidden="true" @click.self="lightbox = ''">
      <div class="modal-dialog modal-dialog-centered" role="document" style="max-width: 90%">
        <img class="rounded mx-auto d-block" :src="lightbox" alt="image" style="max-width: 100%" />
      </div>
    </div>
    <div v-if="lightbox" class="modal-backdrop fade show" @click="lightbox = ''"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { site } from '../state'
import { useMeta } from '../meta'
import { formatDate, sliceText, encodeSlug, addStylesheet, removeStylesheet } from '../utils'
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

const treeTopics = computed(() => {
  const tree = article.value?.subject_tree || []
  return tree.filter((t) => (t.articles || []).length > 0)
})

useMeta({
  title: () => (article.value ? `${article.value.title}_${article.value.topic_name || ''}` : '文章'),
  description: () => article.value?.summary || site.config.site_description,
  keywords: () => (article.value?.keywords || []).map((k) => k.name).join(','),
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
function printPage() {
  window.print()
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
    if (links.length && !links.some((l) => l.classList.contains('active'))) {
      links[0].classList.add('active')
    }
    tocClickHandler = (e) => {
      const a = e.target.closest('a[href^="#"]')
      if (!a) return
      e.preventDefault()
      const id = decodeURIComponent(a.getAttribute('href').slice(1))
      const target = document.getElementById(id)
      if (!target) return
      const top = target.getBoundingClientRect().top + window.scrollY - 55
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
        if (target && target.getBoundingClientRect().top + window.scrollY <= scrollPos + 56) {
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
  addStylesheet('css-blog-detail', '/static/blog/css/detail.css?v=20261016.01')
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

onMounted(() => {
  document.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  cleanupToc()
  removeStylesheet('css-blog-detail')
  document.removeEventListener('keydown', onKey)
})
</script>
