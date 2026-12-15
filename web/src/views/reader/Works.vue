<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const loading = ref(true)

function coverOf(w) {
  return w.cover || (w.images && w.images[0]) || ''
}

function typeIcon(w) {
  if (w.type === 'audio') return '🎵'
  if (w.type === 'video') return '🎬'
  return '🖼'
}

function typeLabel(w) {
  return { audio: 'work.typeAudio', video: 'work.typeVideo', images: 'work.typeImages' }[w.type] || 'work.typeImages'
}

async function load(p) {
  loading.value = true
  try {
    const data = await api.pubWorks(p)
    list.value = (data && data.list) || []
    total.value = (data && data.total) || 0
    page.value = p
  } catch (e) {
    list.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function goPage(p) {
  if (p < 1) return
  router.push({ name: 'reader-works', query: { page: p } })
}

watch(() => route.query.page, (q) => load(Number(q) || 1))
onMounted(() => {
  if (!auth.checked) auth.fetchMe()
  load(Number(route.query.page) || 1)
})
</script>

<template>
  <router-link to="/" class="back-link">{{ $t('reader.backHome') }}</router-link>

  <div class="section-head">
    <h2>{{ $t('work.readerTitle') }}</h2>
    <router-link v-if="auth.isLoggedIn()" class="submit-link" to="/member/works">{{ $t('work.submit') }}</router-link>
  </div>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <template v-else>
    <div v-if="list.length" class="work-grid">
      <router-link v-for="w in list" :key="w.id" class="work-card" :to="`/work/${w.id}`">
        <div class="work-cover">
          <img v-if="coverOf(w)" :src="coverOf(w)" alt="" loading="lazy" />
          <span v-else class="work-cover-icon">{{ typeIcon(w) }}</span>
          <span class="work-type-badge">{{ $t(typeLabel(w)) }}</span>
        </div>
        <div class="work-body">
          <h3>{{ w.title }}</h3>
          <div class="work-meta">
            {{ w.authorName || (w.authorInfo && w.authorInfo.nickName) || $t('work.anonymous') }} · {{ fmtDate(w.createTime) }}
          </div>
        </div>
      </router-link>
    </div>
    <p v-else class="empty">{{ $t('work.empty') }}</p>

    <nav v-if="total > pageSize" class="pager">
      <button class="btn" :disabled="page <= 1" @click="goPage(page - 1)">{{ $t('reader.prevPage') }}</button>
      <span class="muted">{{ $t('reader.pageN', { page }) }}</span>
      <button class="btn" :disabled="page * pageSize >= total" @click="goPage(page + 1)">{{ $t('reader.nextPage') }}</button>
    </nav>
  </template>
</template>

<style scoped>
.submit-link { color: var(--accent); font-weight: 600; font-size: 14px; }
.work-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); gap: 18px; }
.work-card {
  display: flex; flex-direction: column; background: var(--card); border: 1px solid var(--border);
  border-radius: var(--radius); overflow: hidden; box-shadow: var(--shadow); color: inherit;
}
.work-card:hover { transform: translateY(-3px); box-shadow: var(--shadow-hover); text-decoration: none; }
.work-cover { position: relative; aspect-ratio: 4 / 3; background: linear-gradient(135deg, #2a2140, #3d2b56); display: flex; align-items: center; justify-content: center; }
.work-cover img { width: 100%; height: 100%; object-fit: cover; display: block; }
.work-cover-icon { font-size: 46px; opacity: .9; }
.work-type-badge {
  position: absolute; left: 10px; bottom: 10px; padding: 1px 8px; border-radius: 999px;
  font-size: 12px; color: #fff; background: rgba(0, 0, 0, .55); backdrop-filter: blur(4px);
}
.work-body { padding: 12px 14px 16px; }
.work-body h3 {
  margin: 0 0 6px; font-size: 16px; line-height: 1.4; color: var(--fg);
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
.work-card:hover h3 { color: var(--accent); }
.work-meta { color: var(--muted); font-size: 12px; }
</style>
