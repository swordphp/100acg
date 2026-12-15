<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '@/api'
import { useSiteStore } from '@/stores/site'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import WaveDivider from '@/components/WaveDivider.vue'
import GalleryFanCard from '@/components/GalleryFanCard.vue'

const route = useRoute()
const router = useRouter()
const site = useSiteStore()
const auth = useAuthStore()

const items = ref([])
const page = ref(1)
const hasMore = ref(false)
const loading = ref(false)

function authorOf(w) {
  return w.authorName || (w.authorInfo && w.authorInfo.nickName) || ''
}

function imagesOf(w) {
  return (w.images || []).filter(Boolean)
}

function typeKey(t) {
  return { audio: 'work.typeAudio', video: 'work.typeVideo', images: 'work.typeImages' }[t] || 'work.typeImages'
}

// 作品介绍是 Markdown,首页只取一段纯文本摘要
function briefOf(w) {
  const raw = (w.description || '')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/[#>*_`~|-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  return raw.length > 90 ? raw.slice(0, 90) + '…' : raw
}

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
  if (!auth.checked) auth.fetchMe()
})
</script>

<template>
  <section class="hero">
    <div class="hero-inner">
      <h1 class="hero-title">{{ site.sitename }}</h1>
      <p class="hero-sub">{{ site.sitedesc || $t('reader.home.sub') }}</p>
      <div class="hero-cta">
        <router-link v-if="auth.isLoggedIn()" to="/member" class="btn primary">{{ $t('nav.mySpace') }}</router-link>
        <router-link v-else to="/register" class="btn primary">{{ $t('reader.home.join') }}</router-link>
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
          <template v-else-if="it.type === 'work'">
            <GalleryFanCard
              v-if="it.work.type === 'images' && imagesOf(it.work).length"
              class="feed-gallery"
              :gallery="{ id: it.work.id, title: it.work.title, images: imagesOf(it.work) }"
              :to="`/work/${it.work.id}`"
              :subtitle="authorOf(it.work)"
            />
            <router-link v-else class="post-card" :to="`/work/${it.work.id}`">
              <h2>{{ it.work.title }}</h2>
              <div class="post-meta">
                <span class="work-kind">{{ $t(typeKey(it.work.type)) }}</span>
                {{ authorOf(it.work) || $t('work.anonymous') }} · {{ fmtDate(it.work.createTime) }}
              </div>
              <div v-if="briefOf(it.work)" class="post-brief">{{ briefOf(it.work) }}</div>
            </router-link>
          </template>
          <GalleryFanCard v-else :gallery="it.gallery" class="feed-gallery" />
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
/* 混合流:文章卡占 1 行,相册卡跨 2 行(约两倍高);dense 回填,避免中间留空 */
.feed-grid {
  align-items: stretch;
  grid-auto-flow: row dense;
  grid-auto-rows: 154px;
}
.feed-grid .post-card {
  height: 100%;
  padding: 16px 18px;
}
.feed-grid .post-card h2 {
  font-size: 17px;
  margin-bottom: 6px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.feed-grid .post-card .post-meta {
  font-size: 12px;
  margin-bottom: 6px;
}
.feed-grid .post-card .post-brief {
  font-size: 14px;
  -webkit-line-clamp: 2;
}
.feed-grid .feed-gallery {
  grid-row: span 2;
  height: 100%;
  max-width: 100%;
  margin: 0;
}
@media (max-width: 720px) {
  .feed-grid { grid-auto-rows: auto; }
  .feed-grid .feed-gallery { grid-row: auto; height: 250px; }
}

/* 作品卡里的类型徽标:视频 / 音频 / 图片集 */
.work-kind {
  display: inline-block;
  margin-right: 6px;
  padding: 0 8px;
  border-radius: 999px;
  font-size: 11px;
  line-height: 18px;
  color: var(--accent);
  background: rgba(130, 130, 200, .16);
}
</style>
