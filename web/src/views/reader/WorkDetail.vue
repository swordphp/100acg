<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WorkMedia from '@/components/WorkMedia.vue'
import BaseModal from '@/components/BaseModal.vue'

const props = defineProps({ id: { type: [String, Number], required: true } })
const { t } = useI18n()

const work = ref(null)
const loading = ref(true)
const notFound = ref(false)
const claimOpen = ref(false)
const claiming = ref(false)
const claimError = ref('')
const claimMsg = ref('')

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

function openClaim() {
  claimError.value = ''
  claimOpen.value = true
}

async function confirmClaim() {
  claiming.value = true
  claimError.value = ''
  try {
    await api.memberWorkClaim(work.value.id)
    claimOpen.value = false
    claimMsg.value = t('work.claimSuccess')
    await load(work.value.id)
  } catch (e) {
    claimError.value = e.message || t('work.claimFailed')
  } finally {
    claiming.value = false
  }
}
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
        <template v-if="work.guarantorId">
          · {{ $t('work.guarantor') }}：{{ (work.guarantorInfo && work.guarantorInfo.nickName) || ('#' + work.guarantorId) }}
          <span v-if="work.selfGuaranteed">（{{ $t('work.selfGuaranteeTag') }}）</span>
        </template>
      </div>
      <div v-if="work.claimable" class="claim-row">
        <button class="btn primary" @click="openClaim">{{ $t('work.claim') }}</button>
        <span class="muted claim-tip">{{ $t('work.claimableHint') }}</span>
      </div>
      <p v-if="claimMsg" class="claim-notice">{{ claimMsg }}</p>
    </div>

    <WorkMedia :work="work" />

    <div v-if="descriptionHtml" class="work-description article-content" v-html="descriptionHtml"></div>
  </article>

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
.claim-row { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; margin-top: 12px; }
.claim-tip { font-size: 12px; }
.claim-notice { color: var(--accent); font-size: 13px; margin: 10px 0 0; }
.claim-text { margin: 0 0 8px; color: var(--fg); }
.claim-hint { font-size: 12px; margin: 0; }
.claim-error { color: #ff6b81; font-size: 13px; margin: 8px 0 0; }
</style>
