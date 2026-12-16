<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import BaseModal from '@/components/BaseModal.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const auth = useAuthStore()
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const loading = ref(true)
const claimOpen = ref(false)
const claimTarget = ref(null)
const claiming = ref(false)
const claimError = ref('')
const claimMsg = ref('')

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

function openClaim(w) {
  claimTarget.value = w
  claimError.value = ''
  claimOpen.value = true
}

async function confirmClaim() {
  if (!claimTarget.value) return
  claiming.value = true
  claimError.value = ''
  try {
    await api.memberWorkClaim(claimTarget.value.id)
    claimOpen.value = false
    claimMsg.value = t('work.claimSuccess')
    await load(page.value)
  } catch (e) {
    claimError.value = e.message || t('work.claimFailed')
  } finally {
    claiming.value = false
  }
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
    <p v-if="claimMsg" class="claim-notice">{{ claimMsg }}</p>
    <div v-if="list.length" class="work-grid">
      <router-link v-for="w in list" :key="w.id" class="work-card" :to="`/work/${w.id}`">
        <div class="work-cover">
          <img v-if="coverOf(w)" :src="coverOf(w)" alt="" loading="lazy" />
          <span v-else class="work-cover-icon">{{ typeIcon(w) }}</span>
          <span class="work-type-badge">{{ $t(typeLabel(w)) }}</span>
          <button v-if="w.claimable" type="button" class="claim-pill" @click.prevent.stop="openClaim(w)">
            {{ $t('work.claim') }}
          </button>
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

  <BaseModal :open="claimOpen" :title="$t('work.claimTitle')" @close="claimOpen = false">
    <p class="claim-text">{{ $t('work.claimConfirmText') }}</p>
    <p class="muted claim-hint">{{ $t('work.claimHint') }}</p>
    <p v-if="claimError" class="claim-error">{{ claimError }}</p>
    <template #actions>
      <button class="btn" @click="claimOpen = false">{{ $t('common.cancel') }}</button>
      <button class="btn primary" :disabled="claiming" @click="confirmClaim">
        {{ claiming ? $t('work.claiming') : $t('work.claimConfirm') }}
      </button>
    </template>
  </BaseModal>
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
  font-size: 12px; color: #fff; background: rgba(0, 0, 0, .55); backdrop-filter: blur(4px);}
.work-body { padding: 12px 14px 16px; }
.work-body h3 {
  margin: 0 0 6px; font-size: 16px; line-height: 1.4; color: var(--fg);
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
.work-card:hover h3 { color: var(--accent); }
.work-meta { color: var(--muted); font-size: 12px; }
.claim-pill {
  position: absolute; top: 10px; right: 10px; padding: 3px 10px; border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, .38); background: rgba(0, 0, 0, .55);
  color: #fff; font-size: 12px; cursor: pointer; backdrop-filter: blur(4px);
}
.claim-pill:hover { background: linear-gradient(120deg, var(--accent), var(--accent-2)); border-color: transparent; }
.claim-notice { color: var(--accent); font-size: 13px; margin: 0 0 12px; }
.claim-text { margin: 0 0 8px; color: var(--fg); }
.claim-hint { font-size: 12px; margin: 0; }
.claim-error { color: #ff6b81; font-size: 13px; margin: 8px 0 0; }
</style>
