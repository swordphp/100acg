<script setup>
import { ref, computed, onMounted } from 'vue'
import { marked } from 'marked'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WaveDivider from '@/components/WaveDivider.vue'

const list = ref([])
const loading = ref(true)
const now = Date.now()

const upcoming = computed(() =>
  list.value
    .filter((a) => new Date(a.startTime).getTime() > now)
    .sort((a, b) => new Date(a.startTime) - new Date(b.startTime))
)
const past = computed(() =>
  list.value
    .filter((a) => new Date(a.startTime).getTime() <= now)
    .sort((a, b) => new Date(b.startTime) - new Date(a.startTime))
)

function contentHtml(a) {
  if (!a.content) return ''
  // 活动正文按 Markdown 渲染(仅管理员可编辑)
  return marked.parse(a.content)
}

onMounted(async () => {
  try {
    list.value = (await api.pubActivities()) || []
  } catch (e) {
    list.value = []
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <section class="timeline-hero">
    <span class="hero-badge">CLUB EVENTS · 活动</span>
    <h1 class="timeline-title">活动时间轴</h1>
    <p class="timeline-sub">社团的过往精彩与近期预告,都在这条时间线上。</p>
  </section>

  <WaveDivider />

  <div v-if="loading" class="empty">加载中…</div>
  <template v-else>
    <section v-if="upcoming.length" class="timeline-group">
      <h2 class="timeline-group-title">近期预告</h2>
      <div class="timeline">
        <article
          v-for="(a, i) in upcoming"
          :key="a.id"
          class="timeline-item"
          :class="{ right: i % 2 === 1, upcoming: true }"
        >
          <div class="timeline-card tape">
            <div class="timeline-date">🕒 {{ fmtDate(a.startTime, true) }}</div>
            <div v-if="a.cover" class="polaroid timeline-cover">
              <img :src="a.cover" :alt="a.title" loading="lazy" />
            </div>
            <h3>{{ a.title }}</h3>
            <div v-if="a.location" class="timeline-meta">📍 {{ a.location }}</div>
            <p v-if="a.summary" class="timeline-summary">{{ a.summary }}</p>
            <div v-if="a.content" class="timeline-content" v-html="contentHtml(a)"></div>
          </div>
        </article>
      </div>
    </section>

    <section v-if="past.length" class="timeline-group">
      <h2 class="timeline-group-title">往期回顾</h2>
      <div class="timeline">
        <article
          v-for="(a, i) in past"
          :key="a.id"
          class="timeline-item"
          :class="{ right: i % 2 === 1 }"
        >
          <div class="timeline-card tape">
            <div class="timeline-date">🕒 {{ fmtDate(a.startTime, true) }}</div>
            <div v-if="a.cover" class="polaroid timeline-cover">
              <img :src="a.cover" :alt="a.title" loading="lazy" />
            </div>
            <h3>{{ a.title }}</h3>
            <div v-if="a.location" class="timeline-meta">📍 {{ a.location }}</div>
            <p v-if="a.summary" class="timeline-summary">{{ a.summary }}</p>
            <div v-if="a.content" class="timeline-content" v-html="contentHtml(a)"></div>
          </div>
        </article>
      </div>
    </section>

    <p v-if="!upcoming.length && !past.length" class="empty">
      还没有活动记录,敬请期待。
    </p>
  </template>
</template>
