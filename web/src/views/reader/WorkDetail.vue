<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { marked } from 'marked'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WorkMedia from '@/components/WorkMedia.vue'

const props = defineProps({ id: { type: [String, Number], required: true } })

const work = ref(null)
const loading = ref(true)
const notFound = ref(false)

const descriptionHtml = computed(() => {
  if (!work.value || !work.value.description) return ''
  return marked.parse(work.value.description)
})

const typeLabel = computed(() => {
  const t = work.value && work.value.type
  return { audio: 'work.typeAudio', video: 'work.typeVideo', images: 'work.typeImages' }[t] || 'work.typeImages'
})

async function load(id) {
  loading.value = true
  notFound.value = false
  try {
    const data = await api.pubWork(id)
    work.value = data
    if (data && data.title) document.title = data.title
  } catch (e) {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.id, (id) => load(id))
onMounted(() => load(props.id))
</script>

<template>
  <router-link to="/works" class="back-link">{{ $t('work.back') }}</router-link>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <div v-else-if="notFound || !work" class="empty">{{ $t('work.notFound') }}</div>

  <article v-else class="work-detail">
    <div class="work-head">
      <span class="type-pill">{{ $t(typeLabel) }}</span>
      <h1>{{ work.title }}</h1>
      <div class="post-meta">
        {{ work.authorName || (work.authorInfo && work.authorInfo.nickName) || $t('work.anonymous') }} · {{ fmtDate(work.createTime, true) }}
      </div>
    </div>

    <WorkMedia :work="work" />

    <div v-if="descriptionHtml" class="work-description article-content" v-html="descriptionHtml"></div>
  </article>
</template>

<style scoped>
.work-detail {
  background: var(--card); border: 1px solid var(--border); border-radius: var(--radius);
  padding: 28px 30px; box-shadow: var(--shadow);
}
.work-head { margin-bottom: 20px; }
.work-head h1 { margin: 8px 0 8px; font-size: clamp(24px, 3.4vw, 32px); line-height: 1.3; color: var(--fg); }
.type-pill {
  display: inline-block; padding: 1px 10px; border-radius: 999px; font-size: 12px;
  color: var(--accent); background: rgba(130, 130, 200, .16);
}
.work-description { margin-top: 24px; }
@media (max-width: 640px) {
  .work-detail { padding: 20px 16px; }
}
</style>
