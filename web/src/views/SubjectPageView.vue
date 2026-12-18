<template>
  <div class="container">
    <div class="row">
      <div class="col-lg-8">
        <nav aria-label="breadcrumb">
          <ol class="breadcrumb bg-white border-0 rounded-6 mb-2 py-2 f-15">
            <li class="breadcrumb-item"><i class="fa fa-home mr-1"></i><router-link to="/">首页</router-link></li>
            <li class="breadcrumb-item"><router-link to="/subject/">专题</router-link></li>
            <li class="breadcrumb-item active" aria-current="page">{{ subject.name }}</li>
          </ol>
        </nav>
        <div class="card border-0 rounded-6 mb-3">
          <div class="card-body f-16 archive">
            <h1 class="card-title text-center font-weight-bold text-info">{{ subject.name }}</h1>
            <hr />
            <div class="text-center f-13">
              <span class="mx-2" :title="`最后编辑于${formatDate(subject.updated_at, 'ymd')}`">{{ formatDate(subject.created_at, 'ymd') }}</span>
              <span class="mx-2"><span>文章数量：</span><span>{{ subject.article_count }}</span></span>
            </div>
            <div class="alert alert-primary my-3 mx-1" role="alert">
              <h3>专题简介</h3>
              <hr class="mt-0" />
              <p class="mb-0">{{ subject.description }}</p>
            </div>
            <ul class="pl-4">
              <li v-for="topic in topics" :key="topic.id" class="subject-topic-li">
                <h2 class="text-info mb-0" :id="`topic-${topic.id}`" style="line-height: inherit;font-size: inherit">
                  <a :href="`#topic-${topic.id}`">{{ topic.name }}</a>
                </h2>
                <ul class="pl-2">
                  <li v-for="article in topic.articles" :key="article.id">
                    <router-link :to="articleLink(article)">{{ formatDate(article.created_at) }}&nbsp;&nbsp;{{ article.title }}</router-link>
                  </li>
                </ul>
              </li>
            </ul>
          </div>
        </div>
      </div>
      <div class="col-lg-4 d-none d-lg-block">
        <Sidebar />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import { useMeta } from '../meta'
import { formatDate, articleLink } from '../utils'
import Sidebar from '../components/Sidebar.vue'

const route = useRoute()
const subject = ref({ name: '', description: '', created_at: '', updated_at: '', article_count: 0 })
const topics = ref([])
const id = computed(() => route.params.id)

useMeta({
  title: () => `${subject.value.name}_专题`,
  description: () => subject.value.description,
  keywords: () => subject.value.name,
})

async function load() {
  try {
    const res = await api.get(`/subjects/${encodeURIComponent(id.value)}`)
    subject.value = res.subject
    topics.value = res.topics || []
  } catch (e) {
    console.error(e)
  }
}
watch(id, load, { immediate: true })
</script>
