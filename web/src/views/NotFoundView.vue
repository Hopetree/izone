<template>
  <div class="container text-center py-5">
    <img src="/static/blog/img/404.png" alt="404" style="max-width: 260px" />
    <h3 class="mt-3">页面不存在</h3>
    <p class="mt-2"><router-link to="/">返回首页</router-link></p>
  </div>
</template>

<script setup>
import { useMeta } from '../meta'
useMeta({ title: '404 - 页面不存在' })
</script>
