<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { fmtDate } from '@/utils/format'

const router = useRouter()
const { t } = useI18n()
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const pinning = ref(0)

async function load(p = 1) {
  loading.value = true
  try {
    const data = await api.adminNotices({ page: p })
    list.value = (data && data.list) || []
    total.value = (data && data.total) || 0
    page.value = p
  } catch (e) {
    ElMessage.error(e.message || t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function togglePin(row) {
  if (pinning.value) return
  const next = row.pinned === 1 ? 0 : 1
  pinning.value = row.id
  try {
    await api.adminNoticePin(row.id, next)
    row.pinned = next
    ElMessage.success(t(next ? 'notice.pinnedDone' : 'notice.unpinnedDone'))
    // 置顶会影响排序,重新拉取当前页
    await load(page.value)
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    pinning.value = 0
  }
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(t('notice.confirmDel', { title: row.title }), t('common.confirmTitle'), { type: 'warning' })
  } catch (e) { return }
  try {
    await api.adminNoticeRemove(row.id)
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
    <h2 class="page-title">{{ $t('notice.listTitle') }}</h2>
    <el-button type="primary" @click="router.push({ name: 'admin-notice-new' })">{{ $t('notice.write') }}</el-button>
  </div>

  <el-table :data="list" v-loading="loading" border stripe>
    <el-table-column prop="id" :label="$t('common.id')" width="70" />
    <el-table-column :label="$t('notice.title')" min-width="260">
      <template #default="{ row }">
        <el-button link type="primary" @click="router.push({ name: 'admin-notice-edit', params: { id: row.id } })">
          {{ row.title }}
        </el-button>
        <el-tag v-if="row.pinned === 1" type="danger" size="small" style="margin-left:8px">{{ $t('notice.top') }}</el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('notice.pinned')" width="90" align="center">
      <template #default="{ row }">
        <el-switch
          :model-value="row.pinned === 1"
          :loading="pinning === row.id"
          @change="togglePin(row)"
        />
      </template>
    </el-table-column>
    <el-table-column :label="$t('article.status')" width="90">
      <template #default="{ row }">
        <el-tag :type="row.pubStatus === 1 ? 'success' : 'info'" size="small">
          {{ row.pubStatus === 1 ? $t('article.published') : $t('article.draft') }}
        </el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('article.visibility')" width="120">
      <template #default="{ row }">
        <el-tag :type="row.visibility === 'public' ? 'success' : (row.visibility === 'private' ? 'danger' : 'warning')" size="small">
          {{ row.visibility === 'public' ? $t('article.visibilityPublic') : (row.visibility === 'private' ? $t('article.visibilityPrivate') : $t('article.visibilityMember')) }}
        </el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('article.createTime')" width="170">
      <template #default="{ row }">{{ fmtDate(row.createTime, true) }}</template>
    </el-table-column>
    <el-table-column :label="$t('common.operate')" width="160" fixed="right">
      <template #default="{ row }">
        <el-button link type="primary" @click="router.push({ name: 'admin-notice-edit', params: { id: row.id } })">{{ $t('common.edit') }}</el-button>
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
    @current-change="load"
  />
</template>

<style scoped>
.bar { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.page-title { margin: 0; font-size: 20px; }
.pager { margin-top: 16px; justify-content: flex-end; }
</style>
