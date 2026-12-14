<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { uploadImage } from '@/utils/qiniu'
import { fmtDate } from '@/utils/format'

const rows = ref([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = 20
const dialog = ref(false)
const saving = ref(false)
const uploading = ref(false)
const form = reactive({
  id: 0, title: '', cover: '', summary: '', content: '', location: '',
  mode: 'work', status: 'normal', startTime: '', endTime: '', signupStart: '', signupEnd: '', submitEnd: '', voteEnd: '',
})

async function load(p = page.value) {
  loading.value = true
  try {
    const data = await api.adminActivities({ page: p })
    rows.value = (data && data.list) || []
    total.value = (data && data.total) || 0
    page.value = p
  } catch (e) {
    ElMessage.error(e.message || '加载失败')
  } finally {
    loading.value = false
  }
}

async function reload() {
  await load(page.value)
  if (!rows.value.length && page.value > 1) await load(page.value - 1)
}

function toInputTime(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (isNaN(d.getTime())) return String(iso).slice(0, 19)
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

function shortDate(iso) {
  if (!iso) return '—'
  const d = new Date(iso)
  if (isNaN(d.getTime())) return String(iso).slice(5, 16).replace('T', ' ')
  const p = (n) => String(n).padStart(2, '0')
  return `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

function addDays(iso, days) {
  const d = new Date(iso)
  d.setDate(d.getDate() + days)
  return d.toISOString()
}

// 后台表格展示的关键日期节点,与后端未配置时的兜底规则保持一致。
function keyDates(row) {
  const signupStart = row.signupStart || row.createTime
  const signupEnd = row.signupEnd || row.startTime
  const list = [{ k: '报名', text: `${shortDate(signupStart)} ~ ${shortDate(signupEnd)}` }]
  if (row.mode === 'simple') {
    list.push({ k: '结束', text: shortDate(row.endTime || row.startTime) })
  } else {
    const submitEnd = row.submitEnd || addDays(signupEnd, 7)
    const voteEnd = row.voteEnd || addDays(submitEnd, 7)
    list.push({ k: '提交', text: '至 ' + shortDate(submitEnd) })
    list.push({ k: '投票', text: '至 ' + shortDate(voteEnd) })
  }
  return list
}

function openCreate() {
  Object.assign(form, {
    id: 0, title: '', cover: '', summary: '', content: '', location: '',
    mode: 'work', status: 'normal', startTime: '', endTime: '', signupStart: '', signupEnd: '', submitEnd: '', voteEnd: '',
  })
  dialog.value = true
}

function openEdit(row) {
  Object.assign(form, {
    id: row.id,
    title: row.title,
    cover: row.cover,
    summary: row.summary,
    content: row.content,
    location: row.location,
    mode: row.mode === 'simple' ? 'simple' : 'work',
    status: ['flaked', 'postponed'].includes(row.status) ? row.status : 'normal',
    startTime: toInputTime(row.startTime),
    endTime: toInputTime(row.endTime),
    signupStart: toInputTime(row.signupStart),
    signupEnd: toInputTime(row.signupEnd),
    submitEnd: toInputTime(row.submitEnd),
    voteEnd: toInputTime(row.voteEnd),
  })
  dialog.value = true
}

async function onCover(ev) {
  const file = ev.target.files && ev.target.files[0]
  if (!file) return
  uploading.value = true
  try {
    form.cover = await uploadImage(file)
    ElMessage.success('封面已上传')
  } catch (e) {
    ElMessage.error(e.message || '上传失败')
  } finally {
    uploading.value = false
    ev.target.value = ''
  }
}

async function submit() {
  if (!form.title.trim()) { ElMessage.warning('请填写活动标题'); return }
  if (!form.startTime) { ElMessage.warning('请选择活动时间'); return }
  if (form.mode === 'simple' && form.endTime && new Date(form.endTime) < new Date(form.startTime)) {
    ElMessage.warning('活动结束时间不能早于活动开始时间')
    return
  }
  if (form.signupStart && form.signupEnd && new Date(form.signupEnd) <= new Date(form.signupStart)) {
    ElMessage.warning('报名截止时间必须晚于报名开始时间')
    return
  }
  saving.value = true
  try {
    await api.adminActivitySave(form)
    ElMessage.success('已保存')
    dialog.value = false
    reload()
  } catch (e) {
    ElMessage.error(e.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(`删除活动「${row.title}」?`, '提示', { type: 'warning' })
  } catch (e) {
    return
  }
  try {
    await api.adminActivityRemove(row.id)
    ElMessage.success('已删除')
    reload()
  } catch (e) {
    ElMessage.error(e.message || '删除失败')
  }
}

function isUpcoming(t) {
  return new Date(t).getTime() > Date.now()
}

onMounted(load)
</script>

<template>
  <div class="bar">
    <h2 class="page-title">活动时间轴</h2>
    <el-button type="primary" @click="openCreate">新建活动</el-button>
  </div>

  <el-table :data="rows" v-loading="loading" border stripe>
    <el-table-column prop="id" label="ID" width="70" />
    <el-table-column prop="title" label="标题" min-width="180" />
    <el-table-column label="活动时间" width="150">
      <template #default="{ row }">{{ fmtDate(row.startTime, true) }}</template>
    </el-table-column>
    <el-table-column label="关键日期" min-width="210">
      <template #default="{ row }">
        <div v-for="d in keyDates(row)" :key="d.k" class="date-node">
          <span class="date-key">{{ d.k }}</span><span>{{ d.text }}</span>
        </div>
      </template>
    </el-table-column>
    <el-table-column label="形式" width="110">
      <template #default="{ row }">
        <el-tag :type="row.mode === 'simple' ? 'warning' : 'success'" size="small">
          {{ row.mode === 'simple' ? '仅报名' : '作品征集' }}
        </el-tag>
      </template>
    </el-table-column>
    <el-table-column label="状态" width="120">
      <template #default="{ row }">
        <el-tag v-if="row.status === 'flaked'" type="danger" size="small">被鸽了</el-tag>
        <el-tag v-else-if="row.status === 'postponed'" type="danger" size="small">无限延期</el-tag>
        <el-tag v-else :type="isUpcoming(row.startTime) ? 'success' : 'info'" size="small">
          {{ isUpcoming(row.startTime) ? '预告' : '回顾' }}
        </el-tag>
      </template>
    </el-table-column>
    <el-table-column prop="location" label="地点" min-width="140" />
    <el-table-column label="操作" width="130">
      <template #default="{ row }">
        <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
        <el-button link type="danger" @click="remove(row)">删除</el-button>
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

  <el-dialog v-model="dialog" :title="form.id ? '编辑活动' : '新建活动'" width="860px" top="4vh">
    <el-form label-width="90px">
      <el-form-item label="标题">
        <el-input v-model="form.title" placeholder="例如:十月番观影会" />
      </el-form-item>
      <el-form-item label="活动形式">
        <el-radio-group v-model="form.mode">
          <el-radio value="work">作品征集(报名 + 提交作品 + 投票)</el-radio>
          <el-radio value="simple">仅报名参与(户外、观影会等)</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="活动状态">
        <el-select v-model="form.status" style="width: 220px">
          <el-option label="正常流转" value="normal" />
          <el-option label="被鸽了(锁定)" value="flaked" />
          <el-option label="无限延期(锁定)" value="postponed" />
        </el-select>
        <span class="muted" style="margin-left: 10px; font-size: 12px">
          锁定后阶段不再流转,也不能报名/投稿/投票
        </span>
      </el-form-item>
      <el-form-item label="活动时间">
        <el-date-picker
          v-model="form.startTime"
          type="datetime"
          value-format="YYYY-MM-DDTHH:mm:ss"
          placeholder="选择日期时间"
          style="width:100%"
        />
      </el-form-item>
      <el-form-item v-if="form.mode === 'simple'" label="活动结束">
        <el-date-picker
          v-model="form.endTime"
          type="datetime"
          value-format="YYYY-MM-DDTHH:mm:ss"
          placeholder="留空则与活动开始时间相同"
          style="width:100%"
          clearable
        />
      </el-form-item>
      <el-form-item label="报名开始">
        <el-date-picker
          v-model="form.signupStart"
          type="datetime"
          value-format="YYYY-MM-DDTHH:mm:ss"
          placeholder="留空则默认为创建时间"
          style="width:100%"
          clearable
        />
      </el-form-item>
      <el-form-item label="报名截止">
        <el-date-picker
          v-model="form.signupEnd"
          type="datetime"
          value-format="YYYY-MM-DDTHH:mm:ss"
          placeholder="留空则默认为活动时间"
          style="width:100%"
          clearable
        />
      </el-form-item>
      <template v-if="form.mode === 'work'">
        <el-form-item label="提交截止">
          <el-date-picker
            v-model="form.submitEnd"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss"
            placeholder="留空则默认为报名截止后 7 天"
            style="width:100%"
            clearable
          />
        </el-form-item>
        <el-form-item label="投票截止">
          <el-date-picker
            v-model="form.voteEnd"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss"
            placeholder="留空则默认为提交截止后 7 天"
            style="width:100%"
            clearable
          />
        </el-form-item>
      </template>
      <el-form-item>
        <span class="muted" style="font-size:12px;line-height:1.6">
          <template v-if="form.mode === 'work'">
            报名截止后不能再报名;作品提交截止后作品锁定;投票在提交截止后开始,投票截止后出结果。
          </template>
          <template v-else>
            仅报名活动不需要提交作品和投票;报名截止后不能再报名,活动按开始/结束时间展示。
          </template>
        </span>
      </el-form-item>
      <el-form-item label="地点">
        <el-input v-model="form.location" placeholder="例如:活动室 A" />
      </el-form-item>
      <el-form-item label="一句话简介">
        <el-input v-model="form.summary" maxlength="120" show-word-limit placeholder="显示在时间轴卡片上的一句话" />
      </el-form-item>
      <el-form-item label="封面">
        <div style="display:flex;align-items:center;gap:12px;width:100%">
          <el-input v-model="form.cover" placeholder="图片 URL(可上传)" />
          <label class="el-button el-button--default" style="cursor:pointer;margin:0">
            {{ uploading ? '上传中…' : '上传' }}
            <input type="file" accept="image/*" hidden @change="onCover" />
          </label>
        </div>
        <img v-if="form.cover" :src="form.cover" alt="" style="margin-top:10px;max-width:220px;border-radius:6px" />
      </el-form-item>
      <el-form-item label="正文">
        <el-input
          v-model="form.content"
          type="textarea"
          :autosize="{ minRows: 12, maxRows: 30 }"
          placeholder="支持 Markdown,可写活动回顾、参与方式等"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialog = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submit">保存</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.bar { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.page-title { margin: 0; font-size: 20px; }
.pager { margin-top: 16px; justify-content: flex-end; }
.date-node { display: flex; gap: 6px; font-size: 12px; line-height: 1.7; color: #606266; white-space: nowrap; }
.date-key { flex: 0 0 28px; color: #909399; }
</style>
