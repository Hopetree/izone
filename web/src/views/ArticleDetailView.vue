<template>
  <div class="container">
    <div v-if="notFound" class="empty-state empty-state--large">
      <img src="/static/blog/img/404.png" alt="404" />
      <h2>文章不存在或已删除</h2>
      <router-link class="btn btn--primary" to="/">返回首页</router-link>
    </div>
    <article v-else-if="article" class="article-page">
      <nav class="breadcrumb" aria-label="面包屑">
        <router-link to="/">首页</router-link><span>/</span>
        <router-link :to="`/category/${encodeSlug(article.category.slug)}/`">{{ article.category.name }}</router-link>
        <span>/</span><span class="is-current">{{ sliceText(article.title, 36) }}</span>
      </nav>

      <div class="article-card">
        <header class="article-header">
          <router-link class="category-chip" :to="`/category/${encodeSlug(article.category.slug)}/`">{{ article.category.name }}</router-link>
          <h1>{{ article.title }}</h1>
          <div class="article-meta">
            <span><i class="fa fa-calendar-o"></i>发表于 {{ formatDate(article.created_at, 'ymd') }}</span>
            <span><i class="fa fa-eye"></i>阅读 {{ article.views }}</span>
            <span v-if="article.updated_at"><i class="fa fa-pencil"></i>更新于 {{ formatDate(article.updated_at, 'ymd') }}</span>
          </div>
        </header>

        <div class="article-body prose" ref="bodyRef" v-html="article.body_html"></div>

        <footer class="article-footer">
          <div class="copyright-box">
            <p><strong>版权声明</strong><span>如无特殊说明，文章均为本站原创，转载请注明出处</span></p>
            <p><strong>本文链接</strong><code>{{ site.config.site_url }}{{ article.url }}</code></p>
            <p><strong>许可协议</strong><a href="https://creativecommons.org/licenses/by-nc/4.0/" target="_blank" rel="noopener">署名-非商业性使用 4.0 国际许可协议</a></p>
          </div>
          <div v-if="(article.tags || []).length" class="tag-list">
            <router-link v-for="tag in article.tags" :key="tag.id" class="tag-pill"
                         :to="`/tag/${encodeSlug(tag.slug)}/`">#{{ tag.name }}</router-link>
          </div>
        </footer>
      </div>

      <router-link v-if="article.prev" class="article-nav-btn article-nav-btn--prev" :to="article.prev.url"
                   :title="`上一篇：${article.prev.title}`"><i class="fa fa-angle-left"></i></router-link>
      <router-link v-if="article.next" class="article-nav-btn article-nav-btn--next" :to="article.next.url"
                   :title="`下一篇：${article.next.title}`"><i class="fa fa-angle-right"></i></router-link>
    </article>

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
import { formatDate, sliceText, encodeSlug } from '../utils'
import { enhanceArticle } from '../articleEnhance'

const route = useRoute()
const router = useRouter()
const article = ref(null)
const notFound = ref(false)
const lightbox = ref('')
const bodyRef = ref(null)
const slug = computed(() => route.params.slug)

useMeta({
  title: () => (article.value ? `${article.value.title}_${article.value.category?.name || ''}` : '文章'),
  description: () => article.value?.summary || site.config.site_description,
  keywords: () => (article.value?.tags || []).map((t) => t.name).join(','),
})

function openLightbox(src) {
  lightbox.value = src
}
function onKey(e) {
  if (e.key === 'Escape') lightbox.value = ''
}

function enhance() {
  nextTick(() => {
    if (bodyRef.value && article.value) {
      enhanceArticle(bodyRef.value, { hasMermaid: article.value.has_mermaid, onImageClick: openLightbox })
    }
  })
}

async function load() {
  article.value = null
  notFound.value = false
  try {
    const data = await api.get(`/articles/${encodeURIComponent(slug.value)}?track=1`)
    if (data.topic_id) {
      router.replace(`/subject/article/${encodeURIComponent(data.slug)}/`)
      return
    }
    article.value = data
    enhance()
  } catch (e) {
    if (e.status === 404) notFound.value = true
    console.error(e)
  }
}

watch(slug, load, { immediate: true })
watch(() => article.value?.body_html, enhance)

onMounted(() => document.addEventListener('keydown', onKey))
onBeforeUnmount(() => document.removeEventListener('keydown', onKey))
</script>
