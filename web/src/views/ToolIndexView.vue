<template>
  <div class="container tool-index">
    <header class="section-head">
      <div class="section-head__main">
        <span class="eyebrow">TOOLBOX</span>
        <h1>在线工具</h1>
        <p>轻量纯前端工具集，所有数据处理均在浏览器本地完成，打开即可使用。</p>
      </div>
      <span class="count-pill">{{ TOOLS.length }} 个工具</span>
    </header>

    <div class="tool-groups">
      <section v-for="category in TOOL_CATEGORIES" :key="category.key" class="tool-group">
        <div class="tool-group__head">
          <div>
            <h2>{{ category.name }}</h2>
            <p>{{ category.desc }}</p>
          </div>
          <span class="count-pill">{{ toolsByCategory(category.key).length }} 个</span>
        </div>
        <div class="tool-grid">
          <router-link
            v-for="tool in toolsByCategory(category.key)"
            :key="tool.slug"
            class="tool-card"
            :to="`/tool/${tool.slug}/`"
          >
            <div class="tool-card__icon">
              <AppIcon :name="tool.icon" />
            </div>
            <div class="tool-card__body">
              <div class="tool-card__head">
                <h3>{{ tool.name }}</h3>
                <span class="category-chip">{{ category.name }}</span>
              </div>
              <p>{{ tool.desc }}</p>
            </div>
            <AppIcon name="arrow-right" class="tool-card__arrow" />
          </router-link>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { useMeta } from '../meta'
import { TOOLS, TOOL_CATEGORIES, toolsByCategory } from '../tools'

useMeta({
  title: '在线工具',
  description: '轻量纯前端在线工具集合：正则表达式测试、Markdown 编辑器、个税与利率计算器、Base64 编解码、JSON/YAML 互转、时间戳转换。',
  keywords: '在线工具,正则表达式,Markdown编辑器,个税计算器,利率计算器,Base64,JSON,YAML,时间戳转换',
})
</script>
