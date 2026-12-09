<script setup>
import { computed, onMounted } from 'vue'
import { marked } from 'marked'
import { useSiteStore } from '@/stores/site'

const site = useSiteStore()
onMounted(() => site.load())

const html = computed(() => marked.parse(site.about || ''))
</script>

<template>
  <router-link to="/" class="back-link">« 返回首页</router-link>
  <article class="article">
    <h1 class="article-title">关于 {{ site.sitename }}</h1>
    <p class="muted">{{ site.sitedesc }}</p>
    <hr />
    <div v-if="site.about" class="article-content" v-html="html"></div>
    <p v-else class="muted">管理员可以在后台「系统配置」里填写社团介绍。</p>
  </article>
</template>
