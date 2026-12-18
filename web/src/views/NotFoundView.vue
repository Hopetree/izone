<template>
  <div class="container">
    <div class="empty-state empty-state--large">
      <img src="/static/blog/img/404.png" alt="404" />
      <h2>页面不存在</h2>
      <p>你访问的页面可能已被移除或地址有误</p>
      <router-link class="btn btn--primary" to="/">返回首页</router-link>
    </div>
  </div>
</template>

<script setup>
import { useMeta } from '../meta'
useMeta({ title: '404 - 页面不存在' })
</script>
