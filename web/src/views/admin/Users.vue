<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const users = ref([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    users.value = (await api.adminUsers()) || []
  } catch (e) {
    ElMessage.error(e.message || t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function changeRole(row, role) {
  try {
    await api.adminUserRole(row.id, role)
    row.role = role
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  }
}

async function removeUser(row) {
  try {
    await ElMessageBox.confirm(`删除用户「${row.nickName}」?`, t('common.confirmTitle'), { type: 'warning' })
  } catch (e) { return }
  try {
    await api.adminUserRemove(row.id)
    ElMessage.success(t('common.deleted'))
    load()
  } catch (e) {
    ElMessage.error(e.message || t('common.delFailed'))
  }
}
</script>

<template>
  <h2 class="page-title">{{ $t('user.title') }}</h2>
  <el-table :data="users" v-loading="loading" border stripe>
    <el-table-column prop="id" :label="$t('common.id')" width="70" />
    <el-table-column prop="nickName" :label="$t('user.nickname')" min-width="130" />
    <el-table-column prop="accountEmail" :label="$t('user.email')" min-width="200" />
    <el-table-column label="角色" width="150">
      <template #default="{ row }">
        <el-select :model-value="row.role || 'member'" size="small" @change="(v) => changeRole(row, v)">
          <el-option label="管理员" value="admin" />
          <el-option label="成员" value="member" />
        </el-select>
      </template>
    </el-table-column>
    <el-table-column :label="$t('user.registerTime')" width="170">
      <template #default="{ row }">{{ fmtDate(row.createTime, true) }}</template>
    </el-table-column>
    <el-table-column :label="$t('common.operate')" width="120">
      <template #default="{ row }">
        <el-button
          type="danger"
          plain
          size="small"
          :disabled="auth.user && row.id === auth.user.id"
          @click="removeUser(row)"
        >删除</el-button>
      </template>
    </el-table-column>
  </el-table>
</template>

<style scoped>
.page-title { margin: 0 0 16px; font-size: 20px; }
</style>
