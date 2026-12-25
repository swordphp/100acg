<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WorkMedia from '@/components/WorkMedia.vue'

const { t } = useI18n()
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const status = ref('pending')
const loading = ref(false)
const preview = ref(null)
const previewOpen = ref(false)
const reviewing = ref(false)

const TABS = ['pending', 'approved', 'rejected', 'all']

function statusLabel(s) {
  return { pending: 'work.pending', approved: 'work.approved', rejected: 'work.rejected' }[s] || 'work.pending'
}

function statusTag(s) {
  return { pending: 'warning', approved: 'success', rejected: 'danger' }[s] || 'info'
}

function typeLabel(tp) {
  return { audio: 'work.typeAudio', video: 'work.typeVideo', images: 'work.typeImages' }[tp] || 'work.typeImages'
}

function coverOf(w) {
  return w.cover || (w.images && w.images[0]) || ''
}

async function load(p = 1, s = status.value) {
  loading.value = true
  status.value = s
  try {
    const data = await api.adminWorks({ page: p, status: s })
    list.value = (data && data.list) || []
    total.value = (data && data.total) || 0
    page.value = p
  } catch (e) {
    ElMessage.error(e.message || t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

function switchStatus(s) {
  load(1, s)
}

async function openPreview(row) {
  try {
    preview.value = await api.adminWork(row.id)
  } catch (e) {
    preview.value = row
  }
  previewOpen.value = true
}

function afterReview() {
  previewOpen.value = false
  preview.value = null
}

async function approve(row) {
  try {
    await ElMessageBox.confirm(t('work.confirmApprove', { title: row.title }), t('common.confirmTitle'), { type: 'info' })
  } catch (e) { return }
  reviewing.value = true
  try {
    await api.adminWorkReview(row.id, 'approved', '')
    ElMessage.success(t('work.approvedMsg'))
    afterReview()
    await load(page.value)
    if (!list.value.length && page.value > 1) await load(page.value - 1)
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    reviewing.value = false
  }
}

async function reject(row) {
  let note = ''
  try {
    const res = await ElMessageBox.prompt(t('work.reviewNotePrompt'), t('work.rejectTitle'), {
      confirmButtonText: t('work.reject'),
      cancelButtonText: t('common.cancel'),
      inputPlaceholder: t('work.reviewNotePh'),
      inputValidator: (v) => (v && v.trim() ? true : t('work.needReviewNote')),
    })
    note = (res.value || '').trim()
  } catch (e) { return }
  reviewing.value = true
  try {
    await api.adminWorkReview(row.id, 'rejected', note)
    ElMessage.success(t('work.rejectedMsg'))
    afterReview()
    await load(page.value)
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    reviewing.value = false
  }
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(t('work.confirmDel', { title: row.title }), t('common.confirmTitle'), { type: 'warning' })
  } catch (e) { return }
  try {
    await api.adminWorkRemove(row.id)
    ElMessage.success(t('common.deleted'))
    await load(page.value)
    if (!list.value.length && page.value > 1) await load(page.value - 1)
  } catch (e) {
    ElMessage.error(e.message || t('common.delFailed'))
  }
}

onMounted(() => load(1))
</script>

<template>
  <div class="bar">
    <h2 class="page-title">{{ $t('work.reviewTitle') }}</h2>
    <el-radio-group :model-value="status" @change="switchStatus">
      <el-radio-button v-for="s in TABS" :key="s" :value="s">{{ $t('work.tab' + s.charAt(0).toUpperCase() + s.slice(1)) }}</el-radio-button>
    </el-radio-group>
  </div>

  <el-table :data="list" v-loading="loading" border stripe>
    <el-table-column prop="id" :label="$t('common.id')" width="65" />
    <el-table-column :label="$t('work.cover')" width="90">
      <template #default="{ row }">
        <div class="thumb">
          <img v-if="coverOf(row)" :src="coverOf(row)" alt="" />
          <span v-else>{{ row.type === 'audio' ? '🎵' : (row.type === 'video' ? '🎬' : '🖼') }}</span>
        </div>
      </template>
    </el-table-column>
    <el-table-column :label="$t('work.title')" min-width="200">
      <template #default="{ row }">
        <el-button link type="primary" @click="openPreview(row)">{{ row.title }}</el-button>
      </template>
    </el-table-column>
    <el-table-column :label="$t('work.author')" width="120">
      <template #default="{ row }">{{ row.authorName || (row.authorInfo && row.authorInfo.nickName) }}</template>
    </el-table-column>
    <el-table-column :label="$t('work.guarantor')" width="140">
      <template #default="{ row }">
        <span v-if="row.guarantorId">
          {{ (row.guarantorInfo && row.guarantorInfo.nickName) || ('#' + row.guarantorId) }}
          <el-tag v-if="row.selfGuaranteed" size="small" type="info">{{ $t('work.selfGuaranteeTag') }}</el-tag>
        </span>
        <span v-else class="muted">-</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('work.type')" width="90">
      <template #default="{ row }">{{ $t(typeLabel(row.type)) }}</template>
    </el-table-column>
    <el-table-column :label="$t('work.status')" width="100">
      <template #default="{ row }">
        <el-tag :type="statusTag(row.status)" size="small">{{ $t(statusLabel(row.status)) }}</el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('work.submitTime')" width="170">
      <template #default="{ row }">{{ fmtDate(row.createTime, true) }}</template>
    </el-table-column>
    <el-table-column :label="$t('common.operate')" width="230" fixed="right">
      <template #default="{ row }">
        <el-button link type="primary" @click="openPreview(row)">{{ $t('work.preview') }}</el-button>
        <el-button v-if="row.status !== 'approved'" link type="success" @click="approve(row)">{{ $t('work.approve') }}</el-button>
        <el-button v-if="row.status !== 'rejected'" link type="warning" @click="reject(row)">{{ $t('work.reject') }}</el-button>
        <el-button link type="danger" @click="remove(row)">{{ $t('common.del') }}</el-button>
      </template>
    </el-table-column>
  </el-table>

  <el-pagination
    v-if="total > pageSize"
    class="pager"
    layout="total, prev, pager, next"
    :total="total"
    :page-size="pageSize"
    :current-page="page"
    @current-change="(p) => load(p)"
  />

  <el-dialog v-model="previewOpen" :title="$t('work.preview')" width="820px" destroy-on-close @closed="preview = null">
    <template v-if="preview">
      <div class="preview-head">
        <h3>{{ preview.title }}</h3>
        <div class="muted">
          {{ preview.authorName || (preview.authorInfo && preview.authorInfo.nickName) }} · {{ fmtDate(preview.createTime, true) }}
          · {{ $t(typeLabel(preview.type)) }}
          <template v-if="preview.guarantorId">
            · {{ $t('work.guarantor') }}：{{ (preview.guarantorInfo && preview.guarantorInfo.nickName) || ('#' + preview.guarantorId) }}
            <span v-if="preview.selfGuaranteed">（{{ $t('work.selfGuaranteeTag') }}）</span>
          </template>
          <template v-if="preview.lastRemindAt"> · {{ $t('work.lastRemind') }}：{{ fmtDate(preview.lastRemindAt, true) }}</template>
        </div>
        <div class="muted" v-if="preview.reviewNote">{{ $t('work.reviewNote') }}:{{ preview.reviewNote }}</div>
      </div>
      <WorkMedia :work="preview" />
      <div v-if="preview.description" class="preview-desc">{{ preview.description }}</div>
      <div class="dialog-actions">
        <el-button :loading="reviewing" type="success" @click="approve(preview)">{{ $t('work.approve') }}</el-button>
        <el-button :loading="reviewing" type="warning" @click="reject(preview)">{{ $t('work.reject') }}</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<style scoped>
.bar { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.page-title { margin: 0; font-size: 20px; }
.pager { margin-top: 16px; justify-content: flex-end; }
.thumb { width: 56px; height: 42px; border-radius: 6px; overflow: hidden; display: flex; align-items: center; justify-content: center; background: linear-gradient(135deg, #2a2140, #3d2b56); font-size: 20px; }
.thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.preview-head { margin-bottom: 14px; }
.preview-head h3 { margin: 0 0 6px; }
.muted { color: #909399; font-size: 13px; }
.preview-desc { margin-top: 16px; white-space: pre-wrap; line-height: 1.7; color: #303133; }
.dialog-actions { margin-top: 20px; display: flex; justify-content: flex-end; gap: 10px; }
</style>
