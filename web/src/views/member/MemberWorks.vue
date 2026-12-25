<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WorkMedia from '@/components/WorkMedia.vue'
import BaseModal from '@/components/BaseModal.vue'

const { t } = useI18n()
const works = ref([])
const guaranteeWorks = ref([])
const darkRoom = ref({ active: false, adminForced: false, isAdmin: false, darkRoomUntil: null })
const loading = ref(true)
const gLoading = ref(true)
const busyId = ref(0)
const preview = ref(null)
const previewOpen = ref(false)

function typeLabel(w) {
  return { audio: 'work.typeAudio', video: 'work.typeVideo', images: 'work.typeImages' }[w.type] || 'work.typeImages'
}

function statusLabel(s) {
  return { pending: 'work.pending', approved: 'work.approved', rejected: 'work.rejected' }[s] || 'work.pending'
}

function coverOf(w) {
  return w.cover || (w.images && w.images[0]) || ''
}

function guarantorText(w) {
  if (!w.guarantorId) return ''
  const name = (w.guarantorInfo && w.guarantorInfo.nickName) || ('#' + w.guarantorId)
  return w.selfGuaranteed ? `${name} (${t('work.selfGuaranteeTag')})` : name
}

function authorText(w) {
  return w.authorName || (w.authorInfo && w.authorInfo.nickName) || t('work.anonymous')
}

async function load() {
  loading.value = true
  gLoading.value = true
  try {
    works.value = (await api.memberWorks()) || []
  } catch (e) {
    works.value = []
  } finally {
    loading.value = false
  }
  try {
    guaranteeWorks.value = (await api.memberGuaranteeWorks()) || []
  } catch (e) {
    guaranteeWorks.value = []
  } finally {
    gLoading.value = false
  }
  try {
    darkRoom.value = (await api.memberDarkRoomStatus()) || { active: false }
  } catch (e) {
    darkRoom.value = { active: false }
  }
}

async function enterDarkRoom() {
  if (!confirm('进入小黑屋后将持续 12 小时，期间可匿名查看未通过审核的作品，12 小时后自动退出。确认进入？')) return
  try {
    darkRoom.value = await api.memberDarkRoomEnter()
  } catch (e) {
    alert(e.message || '操作失败')
  }
}

async function remove(w) {
  if (!confirm(t('work.confirmDel', { title: w.title }))) return
  try {
    await api.memberWorkRemove(w.id)
    await load()
  } catch (e) {
    alert(e.message || t('common.delFailed'))
  }
}

async function selfApprove(w) {
  if (!confirm(t('work.selfApproveConfirm', { title: w.title }))) return
  busyId.value = w.id
  try {
    await api.memberWorkGuaranteeReview(w.id, 'approved', '')
    alert(t('work.selfApprovedMsg'))
    await load()
  } catch (e) {
    alert(e.message || t('common.saveFailed'))
  } finally {
    busyId.value = 0
  }
}

async function remind(w) {
  busyId.value = w.id
  try {
    const res = await api.memberWorkRemind(w.id)
    alert(t('work.remindSuccess', { count: (res && res.sentCount) || 0 }))
    await load()
  } catch (e) {
    alert(e.message || t('work.remindFailed'))
  } finally {
    busyId.value = 0
  }
}

async function guaranteeApprove(w) {
  if (!confirm(t('work.guaranteeConfirmApprove', { title: w.title }))) return
  busyId.value = w.id
  try {
    await api.memberWorkGuaranteeReview(w.id, 'approved', '')
    alert(t('work.approvedMsg'))
    previewOpen.value = false
    await load()
  } catch (e) {
    alert(e.message || t('common.saveFailed'))
  } finally {
    busyId.value = 0
  }
}

async function guaranteeReject(w) {
  const note = (prompt(t('work.reviewNotePrompt')) || '').trim()
  if (!note) return
  busyId.value = w.id
  try {
    await api.memberWorkGuaranteeReview(w.id, 'rejected', note)
    alert(t('work.rejectedMsg'))
    previewOpen.value = false
    await load()
  } catch (e) {
    alert(e.message || t('common.saveFailed'))
  } finally {
    busyId.value = 0
  }
}

function openPreview(w) {
  preview.value = w
  previewOpen.value = true
}

onMounted(load)
</script>

<template>
  <div class="member-works">
    <div class="section-head">
      <h2>{{ $t('work.myWorks') }}</h2>
      <div class="head-actions">
        <router-link v-if="darkRoom.active" class="btn ghost dr-link" to="/darkroom">小黑屋</router-link>
        <button v-else class="btn ghost dr-link" @click="enterDarkRoom">进入小黑屋</button>
        <router-link class="btn" to="/works">{{ $t('work.readerTitle') }}</router-link>
        <router-link class="btn primary" to="/member/work/new">{{ $t('work.write') }}</router-link>
      </div>
    </div>

    <div class="panel">
      <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
      <p v-else-if="!works.length" class="empty">{{ $t('work.myEmpty') }}</p>
      <template v-else>
        <div v-for="w in works" :key="w.id" class="work-row">
          <div class="work-thumb">
            <img v-if="coverOf(w)" :src="coverOf(w)" alt="" />
            <span v-else>{{ w.type === 'audio' ? '🎵' : (w.type === 'video' ? '🎬' : '🖼') }}</span>
          </div>
          <div class="grow">
            <div class="work-title-line">
              <router-link v-if="w.status === 'approved'" :to="`/work/${w.id}`"><b>{{ w.title }}</b></router-link>
              <b v-else>{{ w.title }}</b>
              <span class="status-tag" :class="'is-' + w.status">{{ $t(statusLabel(w.status)) }}</span>
              <span v-if="w.selfGuaranteed" class="status-tag is-self">{{ $t('work.selfGuaranteeTag') }}</span>
            </div>
            <div class="work-meta">
              {{ $t(typeLabel(w)) }} · {{ fmtDate(w.updateTime, true) }}
              <template v-if="guarantorText(w)"> · {{ $t('work.guarantor') }}：{{ guarantorText(w) }}</template>
              <template v-if="w.lastRemindAt"> · {{ $t('work.lastRemind') }}：{{ fmtDate(w.lastRemindAt, true) }}</template>
            </div>
            <div v-if="w.status === 'rejected' && w.reviewNote" class="review-note">
              {{ $t('work.reviewNote') }}:{{ w.reviewNote }}
            </div>
          </div>
          <div class="row-actions">
            <button v-if="w.status === 'pending'" class="btn small primary" :disabled="busyId === w.id" @click="selfApprove(w)">
              {{ $t('work.selfApproveQuick') }}
            </button>
            <button
              v-if="w.status === 'pending' && w.canRemind"
              class="btn small"
              :disabled="busyId === w.id"
              @click="remind(w)"
            >
              {{ $t('work.remind') }}
            </button>
            <span v-else-if="w.status === 'pending' && w.remindAvailableAt" class="remind-wait">
              {{ $t('work.remindWait', { time: fmtDate(w.remindAvailableAt, true) }) }}
            </span>
            <router-link class="btn small" :to="`/member/work/${w.id}`">{{ $t('common.edit') }}</router-link>
            <button class="btn small ghost" @click="remove(w)">{{ $t('common.del') }}</button>
          </div>
        </div>
      </template>
    </div>

    <div class="section-head g-head">
      <h2>{{ $t('work.guaranteePendingTitle') }}</h2>
    </div>
    <div class="panel">
      <div v-if="gLoading" class="empty">{{ $t('common.loading') }}</div>
      <p v-else-if="!guaranteeWorks.length" class="empty">{{ $t('work.guaranteeEmpty') }}</p>
      <template v-else>
        <div v-for="w in guaranteeWorks" :key="'g-' + w.id" class="work-row">
          <div class="work-thumb">
            <img v-if="coverOf(w)" :src="coverOf(w)" alt="" />
            <span v-else>{{ w.type === 'audio' ? '🎵' : (w.type === 'video' ? '🎬' : '🖼') }}</span>
          </div>
          <div class="grow">
            <div class="work-title-line">
              <b>{{ w.title }}</b>
              <span class="status-tag is-pending">{{ $t('work.pending') }}</span>
            </div>
            <div class="work-meta">
              {{ $t('work.author') }}：{{ authorText(w) }} · {{ $t(typeLabel(w)) }} · {{ fmtDate(w.createTime, true) }}
            </div>
          </div>
          <div class="row-actions">
            <button class="btn small" @click="openPreview(w)">{{ $t('work.preview') }}</button>
            <button class="btn small primary" :disabled="busyId === w.id" @click="guaranteeApprove(w)">
              {{ $t('work.guaranteeApprove') }}
            </button>
            <button class="btn small ghost" :disabled="busyId === w.id" @click="guaranteeReject(w)">
              {{ $t('work.reject') }}
            </button>
          </div>
        </div>
      </template>
    </div>

    <BaseModal :open="previewOpen" :title="$t('work.preview')" @close="previewOpen = false">
      <template v-if="preview">
        <div class="g-preview-head">
          <h3>{{ preview.title }}</h3>
          <div class="work-meta">{{ $t('work.author') }}：{{ authorText(preview) }} · {{ fmtDate(preview.createTime, true) }}</div>
        </div>
        <WorkMedia :work="preview" />
        <p v-if="preview.description" class="g-preview-desc">{{ preview.description }}</p>
      </template>
      <template #actions>
        <button class="btn" @click="previewOpen = false">{{ $t('common.cancel') }}</button>
        <button v-if="preview" class="btn ghost" :disabled="busyId === preview.id" @click="guaranteeReject(preview)">
          {{ $t('work.reject') }}
        </button>
        <button v-if="preview" class="btn primary" :disabled="busyId === preview.id" @click="guaranteeApprove(preview)">
          {{ $t('work.guaranteeApprove') }}
        </button>
      </template>
    </BaseModal>
  </div>
</template>

<style scoped>
.head-actions { display: flex; gap: 10px; }
.g-head { margin-top: 26px; }
.work-row { display: flex; align-items: center; gap: 14px; padding: 14px 0; border-bottom: 1px solid var(--border); flex-wrap: wrap; }
.work-row:last-child { border-bottom: none; }
.work-thumb {
  width: 64px; height: 64px; border-radius: 10px; overflow: hidden; flex: none;
  display: flex; align-items: center; justify-content: center; font-size: 26px;
  background: linear-gradient(135deg, #2a2140, #3d2b56); color: #fff;
}
.work-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.work-title-line { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.work-title-line b { font-size: 16px; color: var(--fg); }
.work-meta { color: var(--muted); font-size: 13px; margin-top: 4px; }
.review-note { margin-top: 6px; font-size: 13px; color: #d9534f; }
.status-tag { font-size: 12px; padding: 1px 8px; border-radius: 999px; background: rgba(130,130,200,.14); color: var(--muted); }
.status-tag.is-pending { color: #d08800; background: rgba(208,136,0,.14); }
.status-tag.is-approved { color: #2f9e44; background: rgba(47,158,68,.14); }
.status-tag.is-rejected { color: #d9534f; background: rgba(217,83,79,.14); }
.status-tag.is-self { color: #5b6bd5; background: rgba(91,107,213,.14); }
.row-actions { display: flex; gap: 8px; flex: none; align-items: center; flex-wrap: wrap; }
.remind-wait { font-size: 12px; color: var(--muted); }
.g-preview-head h3 { margin: 0 0 6px; color: var(--fg); }
.g-preview-desc { white-space: pre-wrap; margin: 12px 0 0; font-size: 14px; line-height: 1.6; color: var(--fg-soft); }
.dr-link {
  opacity: 0.08;
  font-size: 11px;
  border-color: transparent !important;
  background: transparent !important;
  box-shadow: none !important;
  padding: 2px 6px;
  transition: opacity .35s ease;
}
.dr-link:hover { opacity: 0.85; }
</style>
