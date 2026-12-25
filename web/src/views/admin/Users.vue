<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const users = ref([])
const loading = ref(false)
const createOpen = ref(false)
const creating = ref(false)
const createForm = reactive({ email: '', password: '', nickname: '', role: 'member' })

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

async function toggleDarkRoom(row) {
  const next = !(row.inDarkRoom === 1)
  try {
    await api.adminUserDarkRoom(row.id, next)
    row.inDarkRoom = next ? 1 : 0
    if (!next) row.darkRoomUntil = null
    row.darkRoomActive = next || row.role === 'admin'
    ElMessage.success(next ? '已拉入小黑屋' : '已移出小黑屋')
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  }
}

async function resetPassword(row) {
  try {
    await ElMessageBox.confirm(
      t('user.resetConfirm', { name: row.nickName || row.accountEmail }),
      t('common.confirmTitle'),
      { type: 'warning', confirmButtonText: t('user.resetPassword'), cancelButtonText: t('common.cancel') }
    )
  } catch (e) { return }
  try {
    await api.adminUserResetPassword(row.id)
    ElMessage.success(t('user.resetDone'))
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

function openCreate() {
  createForm.email = ''
  createForm.password = ''
  createForm.nickname = ''
  createForm.role = 'member'
  createOpen.value = true
}

async function submitCreate() {
  if (!createForm.email.trim()) {
    ElMessage.warning(t('user.emailPh'))
    return
  }
  if ((createForm.password || '').length < 6) {
    ElMessage.warning(t('user.passwordPh'))
    return
  }
  creating.value = true
  try {
    await api.adminUserCreate({
      email: createForm.email.trim(),
      password: createForm.password,
      nickname: createForm.nickname.trim(),
      role: createForm.role,
    })
    ElMessage.success(t('user.created'))
    createOpen.value = false
    load()
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    creating.value = false
  }
}
</script>

<template>
  <div class="page-head">
    <h2 class="page-title">{{ $t('user.title') }}</h2>
    <el-button type="primary" @click="openCreate">{{ $t('user.create') }}</el-button>
  </div>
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
    <el-table-column label="小黑屋" width="190">
      <template #default="{ row }">
        <template v-if="row.role === 'admin'">
          <el-tag size="small" type="info">管理员常驻</el-tag>
        </template>
        <template v-else>
          <el-tag v-if="row.inDarkRoom === 1" size="small" type="danger" style="margin-right: 6px;">已拉入</el-tag>
          <el-tag v-else-if="row.darkRoomActive && row.darkRoomUntil" size="small" type="warning" style="margin-right: 6px;">自助至 {{ fmtDate(row.darkRoomUntil, true) }}</el-tag>
          <el-button link size="small" :type="row.inDarkRoom === 1 ? 'success' : 'warning'" @click="toggleDarkRoom(row)">
            {{ row.inDarkRoom === 1 ? '移出' : '拉入' }}
          </el-button>
        </template>
      </template>
    </el-table-column>
    <el-table-column :label="$t('user.registerTime')" width="170">
      <template #default="{ row }">{{ fmtDate(row.createTime, true) }}</template>
    </el-table-column>
    <el-table-column :label="$t('common.operate')" width="210">
      <template #default="{ row }">
        <el-button type="warning" plain size="small" @click="resetPassword(row)">{{ $t('user.resetPassword') }}</el-button>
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

  <el-dialog v-model="createOpen" :title="$t('user.createTitle')" width="440px">
    <el-form label-width="80px">
      <el-form-item :label="$t('user.email')">
        <el-input v-model="createForm.email" :placeholder="$t('user.emailPh')" />
      </el-form-item>
      <el-form-item :label="$t('user.password')">
        <el-input v-model="createForm.password" type="password" show-password :placeholder="$t('user.passwordPh')" />
      </el-form-item>
      <el-form-item :label="$t('user.nickname')">
        <el-input v-model="createForm.nickname" :placeholder="$t('user.nicknamePh')" />
      </el-form-item>
      <el-form-item :label="$t('user.role')">
        <el-select v-model="createForm.role" style="width:100%">
          <el-option :label="$t('user.roleMember')" value="member" />
          <el-option :label="$t('user.roleAdmin')" value="admin" />
        </el-select>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="createOpen = false">{{ $t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="creating" @click="submitCreate">{{ $t('user.create') }}</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.page-head { display: flex; align-items: center; justify-content: space-between; margin: 0 0 16px; }
.page-title { margin: 0; font-size: 20px; }
</style>
