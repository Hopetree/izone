<template>
  <footer class="container-fluid mt-4 py-0">
    <div class="card-body text-center px-0 f-14">
      <p class="mb-0">
        <a href="https://beian.miit.gov.cn/" target="_blank" rel="noopener">{{ site.config.site_icp_number }}</a>
        <span v-if="site.config.site_cnzz_protocol">&nbsp;|&nbsp;<span v-html="site.config.site_cnzz_protocol"></span></span>
        <span class="with-love"><i class="fa fa-heartbeat"></i></span>
        <span id="web-day" title="网站已续航">网站已续航&nbsp;{{ site.config.site_create_date_info }}</span>
      </p>
      <p class="card-text mb-1">
        Copyright&nbsp;&copy;&nbsp;<span id="year-info">{{ site.config.this_year }}</span>
        <a :href="site.config.site_github" target="_blank" rel="noopener" title="博客作者的Github">Hopetree</a>.
        &nbsp;Powered&nbsp;by&nbsp;Go&nbsp;+&nbsp;Vue.
        <a href="/sitemap.xml" target="_blank">Sitemap</a>
      </p>
    </div>
  </footer>
</template>

<script setup>
import { site } from '../state'
</script>
