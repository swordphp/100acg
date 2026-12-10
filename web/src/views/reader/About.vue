<script setup>
import { computed, onMounted } from 'vue'
import { marked } from 'marked'
import { useSiteStore } from '@/stores/site'

const site = useSiteStore()
onMounted(() => site.load())

const html = computed(() => marked.parse(site.about || ''))
</script>

<template>
  <router-link to="/" class="back-link">{{ $t('reader.backHome') }}</router-link>
  <article class="article">
    <h1 class="article-title">{{ $t('reader.about.title', { site: site.sitename }) }}</h1>
    <p class="muted">{{ site.sitedesc }}</p>
    <hr />
    <div v-if="site.about" class="article-content" v-html="html"></div>
    <p v-else class="muted">{{ $t('reader.about.empty') }}</p>
  </article>
</template>
