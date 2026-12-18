<template>
  <footer class="site-footer">
    <div class="container site-footer__inner">
      <p class="site-footer__line">
        <a href="https://beian.miit.gov.cn/" target="_blank" rel="noopener">{{ site.config.site_icp_number }}</a>
        <span v-if="site.config.site_cnzz_protocol" v-html="site.config.site_cnzz_protocol"></span>
        <span class="site-footer__dot">·</span>
        <span>网站已续航 {{ site.config.site_create_date_info }}</span>
      </p>
      <p class="site-footer__line site-footer__line--muted">
        Copyright © {{ site.config.this_year }}
        <a :href="site.config.site_github" target="_blank" rel="noopener" title="博客作者的 Github">Hopetree</a>
        · Powered by Go + Vue
        <a href="/sitemap.xml" target="_blank">Sitemap</a>
      </p>
    </div>
  </footer>
</template>

<script setup>
import { site } from '../state'
</script>
