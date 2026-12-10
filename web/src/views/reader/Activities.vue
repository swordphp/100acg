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

// 时间轴左右两列:按顺序交替放进左/右列,右列整体下移形成拉链式错位
function splitColumns(items) {
  const left = []
  const right = []
  items.forEach((a, i) => (i % 2 ? right : left).push(a))
  return [left, right]
}
const upcomingCols = computed(() => splitColumns(upcoming.value))
const pastCols = computed(() => splitColumns(past.value))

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
    <h1 class="timeline-title">{{ $t('reader.activities.title') }}</h1>
    <p class="timeline-sub">{{ $t('reader.activities.sub') }}</p>
  </section>

  <WaveDivider />

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <template v-else>
    <section v-if="upcoming.length" class="timeline-group">
      <h2 class="timeline-group-title">{{ $t('reader.activities.upcoming') }}</h2>
      <div class="timeline">
        <div
          v-for="(col, ci) in upcomingCols"
          :key="ci"
          class="timeline-col"
          :class="{ right: ci === 1 }"
        >
          <article
            v-for="(a, i) in col"
            :key="a.id"
            class="timeline-item upcoming"
            :style="{ '--order': i * 2 + ci }"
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
              <router-link class="btn small ghost timeline-more" :to="`/activity/${a.id}`">
                {{ $t('reader.activities.more') }}
              </router-link>
            </div>
          </article>
        </div>
      </div>
    </section>

    <section v-if="past.length" class="timeline-group">
      <h2 class="timeline-group-title">{{ $t('reader.activities.past') }}</h2>
      <div class="timeline">
        <div
          v-for="(col, ci) in pastCols"
          :key="ci"
          class="timeline-col"
          :class="{ right: ci === 1 }"
        >
          <article
            v-for="(a, i) in col"
            :key="a.id"
            class="timeline-item"
            :style="{ '--order': i * 2 + ci }"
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
              <router-link class="btn small ghost timeline-more" :to="`/activity/${a.id}`">
                {{ $t('reader.activities.more') }}
              </router-link>
            </div>
          </article>
        </div>
      </div>
    </section>

    <p v-if="!upcoming.length && !past.length" class="empty">
      {{ $t('reader.activities.empty') }}
    </p>
  </template>
</template>

<style scoped>
.timeline-more { margin-top: 10px; }
</style>
