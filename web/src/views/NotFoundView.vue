<template>
  <div class="container">
    <div class="state-page">
      <EmptyState
        eyebrow="PAGE NOT FOUND"
        code="404"
        icon="compass"
        title="页面不存在"
        description="你访问的页面可能已被移除、重命名，或者链接地址有误。可以返回首页继续浏览，也可以使用顶部搜索查找需要的内容。"
      >
        <router-link class="btn btn--primary" to="/"><AppIcon name="home" />返回首页</router-link>
        <button class="btn" type="button" @click="goBack"><AppIcon name="angle-left" />返回上一页</button>
      </EmptyState>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useMeta } from '../meta'
import EmptyState from '../components/EmptyState.vue'

useMeta({ title: '404 - 页面不存在', description: '你访问的页面不存在或已被移除' })

const router = useRouter()
function goBack() {
  if (window.history.length > 1) router.back()
  else router.push('/')
}
</script>
