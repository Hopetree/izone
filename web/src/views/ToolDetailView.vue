<template>
  <div class="container">
    <nav class="breadcrumb" aria-label="面包屑">
      <router-link to="/"><AppIcon name="home" />首页</router-link>
      <AppIcon name="angle-right" />
      <router-link to="/tool/">在线工具</router-link>
      <AppIcon name="angle-right" />
      <span class="is-current">{{ tool ? tool.name : '工具不存在' }}</span>
    </nav>

    <div v-if="tool" class="page-layout tool-page">
      <div class="page-main">
        <article class="panel tool-workspace">
          <header class="tool-head">
            <div class="tool-head__icon">
              <AppIcon :name="tool.icon" />
            </div>
            <div class="tool-head__main">
              <span class="category-chip">{{ categoryName }}</span>
              <h1>{{ tool.name }}</h1>
              <p>{{ tool.desc }}</p>
            </div>
          </header>

          <div v-if="tool.tips?.length" class="tool-notes">
            <h2 class="tool-section-title">使用说明</h2>
            <ul>
              <li v-for="(tip, idx) in tool.tips" :key="idx">
                <AppIcon name="info-circle" /><span>{{ tip }}</span>
              </li>
            </ul>
          </div>

          <component :is="toolComponent" :key="tool.slug" />
        </article>
      </div>

      <aside class="sidebar">
        <section class="widget">
          <h3 class="widget__title"><AppIcon name="tool" />工具列表</h3>
          <router-link class="tool-all-link" to="/tool/">
            <AppIcon name="arrow-left" /><span>全部工具</span>
          </router-link>
          <div v-for="category in TOOL_CATEGORIES" :key="category.key" class="tool-side-group">
            <span class="tool-side-group__title">{{ category.name }}</span>
            <router-link
              v-for="item in toolsByCategory(category.key)"
              :key="item.slug"
              class="tool-side-link"
              :class="{ 'is-active': item.slug === tool.slug }"
              :to="`/tool/${item.slug}/`"
            >
              <span class="tool-side-link__icon"><AppIcon :name="item.icon" /></span>
              <span class="tool-side-link__text">{{ item.name }}</span>
              <AppIcon v-if="item.slug === tool.slug" name="angle-right" class="tool-side-link__arrow" />
            </router-link>
          </div>
        </section>
      </aside>
    </div>

    <div v-else class="empty-state empty-state--large">
      <AppIcon name="tool" />
      <h2>工具不存在</h2>
      <p>请检查链接是否正确，或返回在线工具列表。</p>
      <router-link class="btn btn--primary" to="/tool/">返回在线工具</router-link>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useMeta } from '../meta'
import { TOOL_CATEGORIES, findTool, toolsByCategory } from '../tools'
import RegexTool from '../components/tools/RegexTool.vue'
import MarkdownTool from '../components/tools/MarkdownTool.vue'
import TaxTool from '../components/tools/TaxTool.vue'
import InterestRateTool from '../components/tools/InterestRateTool.vue'
import Base64Tool from '../components/tools/Base64Tool.vue'
import JsonYamlTool from '../components/tools/JsonYamlTool.vue'
import TimestampTool from '../components/tools/TimestampTool.vue'

const route = useRoute()

const componentMap = {
  regex: RegexTool,
  'markdown-editor': MarkdownTool,
  tax: TaxTool,
  'interest-rate': InterestRateTool,
  base64: Base64Tool,
  json2yaml: JsonYamlTool,
  timestamp: TimestampTool,
}

const tool = computed(() => findTool(String(route.params.slug || '')))
const toolComponent = computed(() => (tool.value ? componentMap[tool.value.slug] : null))
const categoryName = computed(() => {
  const cat = TOOL_CATEGORIES.find((c) => c.key === tool.value?.category)
  return cat ? cat.name : ''
})

useMeta({
  title: () => (tool.value ? tool.value.name : '在线工具'),
  description: () => tool.value?.metaDescription || '在线工具',
  keywords: () => tool.value?.keywords || '在线工具',
})
</script>
