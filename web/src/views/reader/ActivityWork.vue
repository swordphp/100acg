<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { fmtDate } from '@/utils/format'

const props = defineProps({ id: { type: [String, Number], required: true } })
const route = useRoute()
const { t } = useI18n()

const detail = ref(null)
const loading = ref(true)
const notFound = ref(false)

const work = computed(() => (detail.value && detail.value.work) || null)
const activity = computed(() => (detail.value && detail.value.activity) || null)
const backTo = computed(() => (activity.value ? `/activity/${activity.value.id}` : '/activities'))

async function load(id) {
  loading.value = true
  notFound.value = false
  try {
    detail.value = await api.pubActivityWork(id)
    if (work.value && work.value.title) document.title = work.value.title
  } catch (e) {
    detail.value = null
    notFound.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.id, (id) => load(id))
onMounted(() => load(route.params.id || props.id))
</script>

<template>
  <router-link :to="backTo" class="back-link">{{ $t('reader.activityWork.back') }}</router-link>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <div v-else-if="notFound" class="empty">{{ $t('reader.activityWork.notFound') }}</div>

  <article v-else class="article work-article">
    <div class="work-head">
      <span v-if="detail.isWinner" class="winner-pill">🏆 {{ $t('reader.activityWork.winner') }}</span>
      <router-link :to="backTo" class="activity-link">{{ activity.title }}</router-link>
      <span class="muted">{{ fmtDate(activity.startTime, true) }}</span>
    </div>

    <h1 class="article-title">{{ work.title }}</h1>

    <div class="work-meta">
      <span class="work-author">
        <img v-if="work.author.headImageUri" :src="work.author.headImageUri" alt="" class="work-avatar" />
        <span v-else class="work-avatar fallback">{{ (work.author.nickName || '?').slice(0, 1) }}</span>
        {{ work.author.nickName || $t('reader.members.unnamed') }}
      </span>
      <span>{{ fmtDate(work.createTime, true) }}</span>
      <span class="votes">{{ $t('reader.activity.voteCount', { n: work.votes }) }}</span>
    </div>

    <div v-if="work.cover" class="work-cover">
      <img :src="work.cover" :alt="work.title" />
    </div>

    <div v-if="work.link" class="work-link-row">
      <a :href="work.link" target="_blank" rel="noopener" class="btn small">{{ $t('reader.activityWork.openExternal') }}</a>
    </div>

    <hr />
    <div v-if="work.content" class="work-content">{{ work.content }}</div>
    <p v-else class="muted">{{ $t('reader.activityWork.empty') }}</p>

    <div class="work-foot">
      <router-link :to="backTo" class="btn">{{ $t('reader.activityWork.backToActivity') }}</router-link>
    </div>
  </article>
</template>

<style scoped>
.work-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px 14px;
  margin-bottom: 12px;
  font-size: 13px;
}
.activity-link { color: var(--accent); font-weight: 600; }
.winner-pill {
  display: inline-block;
  padding: 4px 12px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  color: var(--accent);
  border: 1px solid var(--accent);
  background: rgba(130, 130, 200, 0.1);
}
.work-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  color: var(--muted);
  font-size: 13px;
  margin: 4px 0 18px;
}
.work-author { display: inline-flex; align-items: center; gap: 8px; color: var(--fg-soft); }
.work-avatar { width: 26px; height: 26px; border-radius: 50%; object-fit: cover; }
.work-avatar.fallback {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: rgba(130, 130, 200, 0.18);
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
}
.votes { color: var(--accent); font-weight: 700; }
.work-cover { margin: 8px 0 4px; text-align: center; }
.work-cover img {
  max-width: 100%;
  max-height: 560px;
  object-fit: contain;
  border-radius: 12px;
  box-shadow: var(--shadow);
}
.work-link-row { margin: 16px 0 0; }
.work-content {
  color: var(--fg-soft);
  line-height: 1.8;
  font-size: 16px;
  white-space: pre-wrap;
  word-break: break-word;
}
.work-foot { margin-top: 30px; }
</style>
