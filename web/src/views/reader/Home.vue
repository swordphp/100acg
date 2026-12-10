<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '@/api'
import { useSiteStore } from '@/stores/site'
import { fmtDate } from '@/utils/format'
import WaveDivider from '@/components/WaveDivider.vue'
import GalleryFanCard from '@/components/GalleryFanCard.vue'

const route = useRoute()
const router = useRouter()
const site = useSiteStore()

const items = ref([])
const page = ref(1)
const hasMore = ref(false)
const loading = ref(false)

async function load(p) {
  loading.value = true
  try {
    page.value = p
    const data = await api.pubFeed(p)
    items.value = (data && data.items) || []
    hasMore.value = !!(data && data.hasMore)
  } catch (e) {
    items.value = []
    hasMore.value = false
  } finally {
    loading.value = false
  }
}

function goPage(p) {
  if (p < 1) return
  router.push({ name: 'home', query: { page: p } })
}

watch(() => route.query.page, (q) => load(Number(q) || 1))
onMounted(() => {
  site.load()
  load(Number(route.query.page) || 1)
})
</script>

<template>
  <section class="hero">
    <div class="hero-inner">
      <h1 class="hero-title">{{ site.sitename }}</h1>
      <p class="hero-sub">{{ site.sitedesc || $t('reader.home.sub') }}</p>
      <div class="hero-cta">
        <router-link to="/register" class="btn primary">{{ $t('reader.home.join') }}</router-link>
        <router-link to="/galleries" class="btn">{{ $t('reader.home.albums') }}</router-link>
        <router-link to="/about" class="btn ghost">{{ $t('reader.home.about') }}</router-link>
      </div>
    </div>
  </section>

  <WaveDivider compact />

  <section class="section">
    <div class="section-head">
      <h2>{{ $t('reader.home.latest') }}</h2>
      <router-link class="more" to="/galleries">{{ $t('reader.galleries.all') }}</router-link>
    </div>

    <div v-if="loading && !items.length" class="empty">{{ $t('common.loading') }}</div>
    <template v-else>
      <div class="post-grid feed-grid">
        <template v-for="it in items" :key="it.type + '-' + it.id">
          <router-link v-if="it.type === 'article'" class="post-card" :to="`/article/${it.id}`">
            <h2>{{ it.article.title }}</h2>
            <div class="post-meta">
              {{ it.article.authorInfo && it.article.authorInfo.nickName }} · {{ fmtDate(it.updateTime) }}
            </div>
            <div v-if="it.article.brief" class="post-brief">{{ it.article.brief }}</div>
          </router-link>
          <GalleryFanCard v-else :gallery="it.gallery" />
        </template>
      </div>
      <p v-if="!items.length" class="empty">{{ $t('reader.noArticles') }}</p>

      <nav v-if="page > 1 || hasMore" class="pager">
        <button class="btn" :disabled="page <= 1" @click="goPage(page - 1)">{{ $t('reader.prevPage') }}</button>
        <span class="muted">{{ $t('reader.pageN', { page }) }}</span>
        <button class="btn" :disabled="!hasMore" @click="goPage(page + 1)">{{ $t('reader.nextPage') }}</button>
      </nav>
    </template>
  </section>
</template>

<style scoped>
.feed-grid { align-items: start; }
.feed-grid .post-card { align-self: start; }
</style>
