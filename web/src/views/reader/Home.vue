<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '@/api'
import { useSiteStore } from '@/stores/site'
import { fmtDate } from '@/utils/format'
import NyanCat from '@/components/NyanCat.vue'
import WaveDivider from '@/components/WaveDivider.vue'

const route = useRoute()
const router = useRouter()
const site = useSiteStore()

const articles = ref([])
const page = ref(1)
const loading = ref(false)
const pageSize = 10

async function load(p) {
  loading.value = true
  try {
    page.value = p
    articles.value = (await api.pubArticleList(p)) || []
  } catch (e) {
    articles.value = []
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
    <NyanCat />
    <div class="hero-inner">
      <span class="hero-badge">ANIME CLUB · 动漫社团</span>
      <h1 class="hero-title">{{ site.sitename }}</h1>
      <p class="hero-sub">{{ site.sitedesc || '动漫社团的对外网站 · 作品、活动与成员社区' }}</p>
      <div class="hero-cta">
        <router-link to="/register" class="btn primary">加入我们</router-link>
        <router-link to="/activities" class="btn">活动时间轴</router-link>
        <router-link to="/albums" class="btn">浏览相册</router-link>
        <router-link to="/about" class="btn ghost">关于社团</router-link>
      </div>
    </div>
  </section>

  <WaveDivider />

  <section class="section">
    <div class="section-head">
      <h2>最新作品</h2>
      <span class="more">共 {{ articles.length }} 篇</span>
    </div>

    <div v-if="loading" class="empty">加载中…</div>
    <template v-else>
      <div class="post-grid">
        <router-link v-for="a in articles" :key="a.id" class="post-card" :to="`/article/${a.id}`">
          <h2>{{ a.title }}</h2>
          <div class="post-meta">{{ a.authorInfo && a.authorInfo.nickName }} · {{ fmtDate(a.updateTime) }}</div>
          <div v-if="a.brief" class="post-brief">{{ a.brief }}</div>
        </router-link>
      </div>
      <p v-if="!articles.length" class="empty">还没有已发布的作品。</p>

      <nav v-if="page > 1 || articles.length === pageSize" class="pager">
        <button class="btn" :disabled="page <= 1" @click="goPage(page - 1)">« 上一页</button>
        <span class="muted">第 {{ page }} 页</span>
        <button class="btn" :disabled="articles.length < pageSize" @click="goPage(page + 1)">下一页 »</button>
      </nav>
    </template>
  </section>
</template>
