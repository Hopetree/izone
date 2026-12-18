<template>
  <div class="container">
    <div v-if="notFound" class="text-center py-5">
      <img src="/static/blog/img/404.png" alt="404" style="max-width: 240px" />
      <p class="mt-3">文章不存在或已删除</p>
    </div>
    <div v-else-if="article" class="row justify-content-center">
      <div class="col-lg-9">
        <nav aria-label="breadcrumb">
          <ol class="breadcrumb bg-white border-0 rounded-6 mb-2 py-2 f-15">
            <li class="breadcrumb-item"><i class="fa fa-home mr-1"></i><router-link to="/">首页</router-link></li>
            <li class="breadcrumb-item">
              <router-link :to="`/category/${encodeSlug(article.category.slug)}/`">{{ article.category.name }}</router-link>
            </li>
            <li class="breadcrumb-item active d-none d-md-block" aria-current="page">{{ sliceText(article.title, 50) }}</li>
            <li class="breadcrumb-item active d-md-none" aria-current="page">当前文章</li>
          </ol>
        </nav>
        <div class="card rounded-6 border-0" id="article">
          <div class="card-body px-2 px-md-3 pb-0">
            <h1 class="card-title text-center font-weight-bold text-info">{{ article.title }}</h1>
            <hr />
            <div class="text-center f-13">
              <span class="mx-2" :title="`最后编辑于${formatDate(article.updated_at, 'ymd')}`">发表于 {{ formatDate(article.created_at, 'ymd') }}</span>
              <span class="mx-2">阅读 {{ article.views }}</span>
            </div>
            <div class="article-body mt-4 f-17" style="line-height:1.8" ref="bodyRef" v-html="article.body_html"></div>
            <blockquote class="p-1 f-14" style="border-left: 4px solid #dc3545;">
              <p class="m-1"><strong>版权声明：</strong>如无特殊说明，文章均为本站原创，转载请注明出处</p>
              <p class="m-1"><strong>本文链接：</strong>{{ site.config.site_url }}{{ article.url }}</p>
              <p class="m-1"><strong>许可协议：</strong><a href="https://creativecommons.org/licenses/by-nc/4.0/" target="_blank" rel="noopener">署名-非商业性使用 4.0 国际许可协议</a></p>
            </blockquote>
            <div class="tag-cloud my-4">
              <router-link v-for="tag in article.tags || []" :key="tag.id" class="tags f-16"
                           :to="`/tag/${encodeSlug(tag.slug)}/`">
                <i class="fa fa-tags mr-1"></i>{{ tag.name }}
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>

    <template v-if="article && !notFound">
      <div v-if="article.prev" class="more-blog" id="icon-pre-blog">
        <router-link :to="article.prev.url" :title="`上一篇：${article.prev.title}`">
          <i class="fa fa-angle-left fa-3x"></i>
        </router-link>
      </div>
      <div v-if="article.next" class="more-blog" id="icon-next-blog">
        <router-link :to="article.next.url" :title="`下一篇：${article.next.title}`">
          <i class="fa fa-angle-right fa-3x"></i>
        </router-link>
      </div>
    </template>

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
const slug = computed(() => route.params.slug)

useMeta({
  title: () => (article.value ? `${article.value.title}_${article.value.category?.name || ''}` : '文章'),
  description: () => article.value?.summary || site.config.site_description,
  keywords: () => (article.value?.keywords || []).map((k) => k.name).join(','),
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
  addStylesheet('css-blog-detail', '/static/blog/css/detail.css?v=20261016.01')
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

onMounted(() => {
  document.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  removeStylesheet('css-blog-detail')
  document.removeEventListener('keydown', onKey)
})
</script>
