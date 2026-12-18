<template>
  <div v-if="articles && articles.length" class="summary-list">
    <div v-for="article in articles" :key="article.id" class="article-block">
      <div class="media mb-1 mb-sm-2 p-2 p-lg-3">
        <div class="align-self-center rounded-6 mr-2 mr-lg-3 w-25 modal-open">
          <router-link :to="articleLink(article)">
            <img class="w-100 article-img" :src="mediaUrl(article.img_link)" :alt="article.title"
                 loading="lazy" decoding="async" />
          </router-link>
        </div>
        <div class="media-body">
          <img v-if="article.is_top" class="float-right top-article-img" src="/static/blog/img/TOP.png" alt="置顶" />
          <div class="meta-container mb-2 f-12">
            <i class="fa fa-user-o mr-1"></i><span>{{ article.author_name || 'Hopetree' }}</span>
            <span class="media-date ml-2">{{ naturalTime(article.created_at) }}</span>
            <span class="media-tag-list">
              <template v-for="(tag, idx) in (article.tags || []).slice(0, 4)" :key="tag.id">
                <router-link class="media-tag" :to="`/tag/${encodeSlug(tag.slug)}/`">{{ tag.name }}</router-link>
                <span v-if="idx < Math.min(article.tags.length, 4) - 1" class="media-tag-i">&#8226;</span>
              </template>
            </span>
          </div>
          <h2 class="mt-0 font-weight-bold text-info f-17">
            <router-link :to="articleLink(article)">{{ article.title }}</router-link>
          </h2>
          <p class="d-none d-sm-block mb-2 f-15">{{ sliceText(article.summary, 130) }}</p>
          <p class="d-block d-sm-none mb-2 f-15">{{ sliceText(article.summary, 64) }}</p>
          <div class="meta-container mb-0 f-12">
            <router-link v-if="article.category" class="cate" :to="`/category/${encodeSlug(article.category.slug)}/`"
                         title="查看当前分类下更多文章">
              <i class="fa fa-book mr-1"></i>{{ article.category.name }}
            </router-link>
            <span><i class="fa fa-eye ml-2 mr-1"></i>{{ article.views }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
  <div v-else class="p-3 mt-3 bg-white"><p class="mb-0">暂时没有文章!</p></div>
</template>

<script setup>
import { mediaUrl, naturalTime, sliceText, encodeSlug, articleLink } from '../utils'

defineProps({
  articles: { type: Array, default: () => [] },
})
</script>
