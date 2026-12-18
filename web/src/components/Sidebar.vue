<template>
  <!--个人空间-->
  <div class="card border-0 rounded-6 px-3 mb-2 mb-md-3 d-none d-lg-block" id="home-card">
    <div class="card-header bg-none px-0">
      <strong><i class="fa fa-flag mr-2 f-17"></i>博客空间</strong>
    </div>
    <div class="card-body px-0 pt-3 pb-1">
      <div class="row text-center">
        <div class="col">
          <a :href="site.config.site_github ? site.config.site_github + '/izone' : 'https://github.com/Hopetree/izone'" target="_blank"
             rel="noopener" title="查看博客源码">
            <img style="max-width:40px" alt="博客源代码" src="/static/blog/img/github.png" />
            <p class="mt-2">博客源码</p>
          </a>
        </div>
        <div class="col">
          <router-link to="/archive/" title="查看文章归档">
            <img style="max-width:40px" alt="文章归档" src="/static/blog/img/blog.png" />
            <p class="mt-2">文章归档</p>
          </router-link>
        </div>
        <div class="col">
          <a href="/feed/" target="_blank" title="订阅博客">
            <img style="max-width:40px" alt="订阅博客RSS" src="/static/blog/img/rss.png" />
            <p class="mt-2">RSS订阅</p>
          </a>
        </div>
      </div>
      <div class="row text-center blog-info-list">
        <div class="col">
          <div>
            <p class="mt-1 badge">{{ sidebar.stats.article }}</p>
            <p class="mt-1">文章</p>
          </div>
        </div>
        <div class="col">
          <div>
            <p class="mt-1 badge">{{ sidebar.stats.subject }}</p>
            <p class="mt-1">专题</p>
          </div>
        </div>
        <div class="col">
          <div>
            <p class="mt-1 badge">{{ sidebar.stats.tag }}</p>
            <p class="mt-1">标签</p>
          </div>
        </div>
        <div class="col">
          <div>
            <p class="mt-1 badge">{{ sidebar.stats.note }}</p>
            <p class="mt-1">便签</p>
          </div>
        </div>
      </div>
    </div>
  </div>

  <!--昨日热榜-->
  <div v-if="sidebar.hot.length >= 5" class="card border-0 rounded-6 px-3 mb-2 mb-md-3" id="article-view-card">
    <div class="card-header bg-none px-0">
      <strong><i class="fa fa-fire mr-2 f-17"></i>昨日热榜</strong>
    </div>
    <ul class="article-view-list list-group list-group-flush f-14">
      <li v-for="a in sidebar.hot.slice(0, 10)" :key="a.id" class="py-2">
        <router-link :to="articleLink(a)">{{ a.title }}</router-link>
      </li>
    </ul>
  </div>

  <!--文章分类-->
  <div class="card border-0 rounded-6 px-3 mb-2 mb-md-3" id="category-card">
    <div class="card-header bg-none px-0">
      <strong><i class="fa fa-book mr-2 f-17"></i>文章分类</strong>
    </div>
    <ul class="list-group list-group-flush f-16">
      <li v-for="c in sidebar.categories" :key="c.id"
          class="list-group-item d-flex justify-content-between align-items-center pr-2 py-2">
        <router-link class="category-item" :to="`/category/${encodeSlug(c.slug)}/`"
                     :title="`查看【${c.name}】分类下所有文章`">{{ c.name }}</router-link>
        <span class="badge text-center" :title="`当前分类下有${c.total_num}篇文章`">{{ c.total_num }}</span>
      </li>
    </ul>
  </div>

  <!--标签云-->
  <div class="card border-0 rounded-6 px-3 mb-2 mb-md-3" id="tag-card">
    <div class="card-header bg-none px-0">
      <strong><i class="fa fa-tags mr-2 f-17"></i>标&nbsp;签&nbsp;云</strong>
    </div>
    <div class="card-body px-0 py-3">
      <div class="tag-cloud">
        <router-link v-for="tag in sidebar.tags" :key="tag.id" :to="`/tag/${encodeSlug(tag.slug)}/`"
                     class="tags f-16" :title="`【${tag.name}】标签下有${tag.total_num}篇文章`">
          {{ tag.name }}
        </router-link>
        <router-link v-if="sidebar.tags.length" to="/tags/" class="tags f-16 py-1 mt-2"
                     style="width: 98%;border-radius:.4rem;">查看更多 ...</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { site, sidebar, loadSidebar } from '../state'
import { articleLink, encodeSlug } from '../utils'

onMounted(() => loadSidebar())
</script>
