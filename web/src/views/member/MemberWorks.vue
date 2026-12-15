<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { fmtDate } from '@/utils/format'

const router = useRouter()
const { t } = useI18n()
const works = ref([])
const loading = ref(true)

function typeLabel(w) {
  return { audio: 'work.typeAudio', video: 'work.typeVideo', images: 'work.typeImages' }[w.type] || 'work.typeImages'
}

function statusLabel(s) {
  return { pending: 'work.pending', approved: 'work.approved', rejected: 'work.rejected' }[s] || 'work.pending'
}

function coverOf(w) {
  return w.cover || (w.images && w.images[0]) || ''
}

async function load() {
  loading.value = true
  try {
    works.value = (await api.memberWorks()) || []
  } catch (e) {
    works.value = []
  } finally {
    loading.value = false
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

onMounted(load)
</script>

<template>
  <div class="member-works">
    <div class="section-head">
      <h2>{{ $t('work.myWorks') }}</h2>
      <div class="head-actions">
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
            </div>
            <div class="work-meta">
              {{ $t(typeLabel(w)) }} · {{ fmtDate(w.updateTime, true) }}
            </div>
            <div v-if="w.status === 'rejected' && w.reviewNote" class="review-note">
              {{ $t('work.reviewNote') }}:{{ w.reviewNote }}
            </div>
          </div>
          <div class="row-actions">
            <router-link class="btn small" :to="`/member/work/${w.id}`">{{ $t('common.edit') }}</router-link>
            <button class="btn small ghost" @click="remove(w)">{{ $t('common.del') }}</button>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.head-actions { display: flex; gap: 10px; }
.work-row { display: flex; align-items: center; gap: 14px; padding: 14px 0; border-bottom: 1px solid var(--border); }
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
.row-actions { display: flex; gap: 8px; flex: none; }
</style>
