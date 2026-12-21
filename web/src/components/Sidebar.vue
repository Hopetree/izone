<template>
  <aside class="sidebar">
    <section class="widget">
      <h3 class="widget__title"><AppIcon name="flag" />博客空间</h3>
      <div class="quick-links">
        <a :href="site.config.site_github ? site.config.site_github + '/izone' : 'https://github.com/Hopetree/izone'"
           target="_blank" rel="noopener" title="查看博客源码">
          <span class="quick-links__icon"><AppIcon name="github" /></span>
          <span>博客源码</span>
        </a>
        <router-link to="/archive/" title="查看文章归档">
          <span class="quick-links__icon"><AppIcon name="history" /></span>
          <span>文章归档</span>
        </router-link>
        <a href="/feed/" target="_blank" title="订阅博客">
          <span class="quick-links__icon"><AppIcon name="wifi" /></span>
          <span>RSS 订阅</span>
        </a>
      </div>
      <div class="stats-grid">
        <div class="stat"><strong>{{ sidebar.stats.article }}</strong><span>文章</span></div>
        <div class="stat"><strong>{{ sidebar.stats.subject }}</strong><span>专题</span></div>
        <div class="stat"><strong>{{ sidebar.stats.category }}</strong><span>分类</span></div>
        <div class="stat"><strong>{{ sidebar.stats.tag }}</strong><span>标签</span></div>
      </div>
    </section>

    <section v-if="sidebar.hot.length >= 5" class="widget">
      <h3 class="widget__title"><AppIcon name="fire" />昨日热榜</h3>
      <ol class="hot-list">
        <li v-for="(a, idx) in sidebar.hot.slice(0, 10)" :key="a.id">
          <span class="hot-list__rank" :class="{ 'is-top': idx < 3 }">{{ idx + 1 }}</span>
          <router-link :to="articleLink(a)">{{ a.title }}</router-link>
        </li>
      </ol>
    </section>

    <section class="widget">
      <h3 class="widget__title"><AppIcon name="book" />文章分类</h3>
      <ul class="category-list">
        <li v-for="c in sidebar.categories" :key="c.id">
          <router-link :to="`/category/${encodeSlug(c.slug)}/`" :title="`查看【${c.name}】分类下所有文章`">
            <span>{{ c.name }}</span>
            <em>{{ c.total_num }}</em>
          </router-link>
        </li>
      </ul>
    </section>

    <section class="widget">
      <h3 class="widget__title"><AppIcon name="tags" />标签云</h3>
      <div class="tag-cloud">
        <router-link v-for="tag in sidebar.tags" :key="tag.id" :to="`/tag/${encodeSlug(tag.slug)}/`"
                     class="tag-pill" :title="`【${tag.name}】标签下有${tag.total_num}篇文章`">
          {{ tag.name }}
        </router-link>
        <router-link v-if="sidebar.tags.length" to="/tags/" class="tag-pill tag-pill--more">查看更多 →</router-link>
      </div>
    </section>
  </aside>
</template>

<script setup>
import { onMounted } from 'vue'
import { site, sidebar, loadSidebar } from '../state'
import { articleLink, encodeSlug } from '../utils'

onMounted(() => loadSidebar())
</script>
