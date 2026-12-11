<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

const { t } = useI18n()
const groups = ref({})
const loading = ref(false)
const dialog = ref(false)
const saving = ref(false)
const form = reactive({ id: 0, ConfigGroup: '', ConfigName: '', ConfigValue: '', ConfigType: 'text', ConfigOrder: 0 })

// 网站基础信息(存在配置文件里,独立于下方的配置项表)
const siteForm = reactive({ sitename: '', sitedesc: '', siteurl: '', github: '', githubshow: 0 })
const siteSaving = ref(false)

// 系统配置:存储 / 七牛 / 邮件 / 关于
const zones = ['ZoneHuadong', 'ZoneHuabei', 'ZoneHuanan', 'ZoneBeimei', 'ZoneXinjiapo']
const sysForm = reactive({
  storageDriver: 'local',
  fileviewurlpre: '',
  about: '',
  qiniu: { bucket: '', ak: '', sk: '', zone: 'ZoneHuanan', https: '1', usecdndomain: '0', pathto: '' },
  r2: { accountid: '', endpoint: '', bucket: '', accesskeyid: '', secretaccesskey: '', publicurlpre: '', pathto: '' },
  smtp: { host: '', port: '465', user: '', password: '', from: '', fromname: '100ACG', secure: '1' },
})
const sysFlags = reactive({ skSet: false, r2SecretSet: false, passSet: false })
const sysSaving = ref(false)

async function loadSite() {
  try {
    const d = await api.adminSiteConfig()
    siteForm.sitename = d.sitename || ''
    siteForm.sitedesc = d.sitedesc || ''
    siteForm.siteurl = d.siteurl || ''
    siteForm.github = d.github || ''
    siteForm.githubshow = d.githubshow === '1' || d.githubshow === 1 ? 1 : 0
  } catch (e) { /* 忽略 */ }
}

async function saveSite() {
  if (!siteForm.sitename.trim()) { ElMessage.warning(t('setting.needSiteName')); return }
  siteSaving.value = true
  try {
    await api.adminSiteConfigSave({ ...siteForm })
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    siteSaving.value = false
  }
}

async function loadSys() {
  try {
    const d = await api.adminSysConfig()
    if (!d) return
    sysForm.storageDriver = d.storageDriver || 'local'
    sysForm.fileviewurlpre = d.fileviewurlpre || ''
    sysForm.about = d.about || ''
    if (d.qiniu) {
      sysForm.qiniu.bucket = d.qiniu.bucket || ''
      sysForm.qiniu.ak = d.qiniu.ak || ''
      sysForm.qiniu.zone = d.qiniu.zone || 'ZoneHuanan'
      sysForm.qiniu.https = d.qiniu.https || '1'
      sysForm.qiniu.usecdndomain = d.qiniu.usecdndomain || '0'
      sysForm.qiniu.pathto = d.qiniu.pathto || ''
      sysFlags.skSet = !!d.qiniu.skSet
    }
    sysForm.qiniu.sk = ''
    if (d.r2) {
      sysForm.r2.accountid = d.r2.accountid || ''
      sysForm.r2.endpoint = d.r2.endpoint || ''
      sysForm.r2.bucket = d.r2.bucket || ''
      sysForm.r2.accesskeyid = d.r2.accesskeyid || ''
      sysForm.r2.publicurlpre = d.r2.publicurlpre || ''
      sysForm.r2.pathto = d.r2.pathto || ''
      sysFlags.r2SecretSet = !!d.r2.secretSet
    }
    sysForm.r2.secretaccesskey = ''
    if (d.smtp) {
      sysForm.smtp.host = d.smtp.host || ''
      sysForm.smtp.port = d.smtp.port || '465'
      sysForm.smtp.user = d.smtp.user || ''
      sysForm.smtp.from = d.smtp.from || ''
      sysForm.smtp.fromname = d.smtp.fromname || ''
      sysForm.smtp.secure = d.smtp.secure || '1'
      sysFlags.passSet = !!d.smtp.passSet
    }
    sysForm.smtp.password = ''
  } catch (e) { /* 忽略 */ }
}

async function saveSys() {
  sysSaving.value = true
  try {
    const p = {
      storageDriver: sysForm.storageDriver,
      fileviewurlpre: sysForm.fileviewurlpre,
      about: sysForm.about,
      'qiniu.bucket': sysForm.qiniu.bucket,
      'qiniu.ak': sysForm.qiniu.ak,
      'qiniu.sk': sysForm.qiniu.sk,
      'qiniu.zone': sysForm.qiniu.zone,
      'qiniu.https': sysForm.qiniu.https || '1',
      'qiniu.usecdndomain': sysForm.qiniu.usecdndomain || '0',
      'qiniu.pathto': sysForm.qiniu.pathto || '',
      'r2.accountid': sysForm.r2.accountid,
      'r2.endpoint': sysForm.r2.endpoint,
      'r2.bucket': sysForm.r2.bucket,
      'r2.accesskeyid': sysForm.r2.accesskeyid,
      'r2.secretaccesskey': sysForm.r2.secretaccesskey,
      'r2.publicurlpre': sysForm.r2.publicurlpre,
      'r2.pathto': sysForm.r2.pathto,
      'smtp.host': sysForm.smtp.host,
      'smtp.port': sysForm.smtp.port,
      'smtp.user': sysForm.smtp.user,
      'smtp.password': sysForm.smtp.password,
      'smtp.from': sysForm.smtp.from,
      'smtp.fromname': sysForm.smtp.fromname,
      'smtp.secure': sysForm.smtp.secure,
    }
    await api.adminSysConfigSave(p)
    ElMessage.success(t('common.saved'))
    loadSys()
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    sysSaving.value = false
  }
}

async function load() {
  loading.value = true
  try {
    groups.value = (await api.adminSettings()) || {}
  } catch (e) {
    ElMessage.error(e.message || t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function saveRow(row) {
  try {
    await api.adminSettingSave({
      id: row.id,
      ConfigGroup: row.group,
      ConfigName: row.configName,
      ConfigValue: row.configValue,
      ConfigType: row.type,
      ConfigOrder: row.order,
    })
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  }
}

async function removeRow(row) {
  try {
    await ElMessageBox.confirm(t('setting.confirmDel', { name: row.configName }), t('common.confirmTitle'), { type: 'warning' })
  } catch (e) { return }
  try {
    await api.adminSettingRemove(row.id)
    ElMessage.success(t('common.deleted'))
    load()
  } catch (e) {
    ElMessage.error(e.message || t('common.delFailed'))
  }
}

function openAdd() {
  Object.assign(form, { id: 0, ConfigGroup: '', ConfigName: '', ConfigValue: '', ConfigType: 'text', ConfigOrder: 0 })
  dialog.value = true
}

async function submitAdd() {
  if (!form.ConfigGroup.trim() || !form.ConfigName.trim()) {
    ElMessage.warning(t('setting.needGroupName')); return
  }
  saving.value = true
  try {
    await api.adminSettingAdd({ ...form })
    ElMessage.success(t('common.saved'))
    dialog.value = false
    load()
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(() => { loadSite(); loadSys(); load() })
</script>
<template>
  <div class="bar">
    <h2 class="page-title">{{ $t('setting.title') }}</h2>
    <el-button type="primary" @click="openAdd">{{ $t('setting.addItem') }}</el-button>
  </div>

  <el-card class="group-card" shadow="never">
    <template #header><b>{{ $t('setting.siteSection') }}</b></template>
    <el-form label-width="90px" style="max-width:620px">
      <el-form-item :label="$t('setting.siteName')">
        <el-input v-model="siteForm.sitename" :placeholder="$t('setting.siteNamePh')" />
      </el-form-item>
      <el-form-item :label="$t('setting.siteDesc')">
        <el-input v-model="siteForm.sitedesc" type="textarea" :rows="2" :placeholder="$t('setting.siteDescPh')" />
      </el-form-item>
      <el-form-item :label="$t('setting.siteUrl')">
        <el-input v-model="siteForm.siteurl" :placeholder="$t('setting.siteUrlPh')" />
      </el-form-item>
      <el-form-item :label="$t('setting.github')">
        <el-input v-model="siteForm.github" :placeholder="$t('setting.githubPh')" />
      </el-form-item>
      <el-form-item :label="$t('setting.githubShow')">
        <el-switch v-model="siteForm.githubshow" :active-value="1" :inactive-value="0" />
        <span class="muted" style="margin-left:10px">{{ $t('setting.githubShowHint') }}</span>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="siteSaving" @click="saveSite">{{ $t('common.save') }}</el-button>
      </el-form-item>
    </el-form>
  </el-card>

  <el-card class="group-card" shadow="never">
    <template #header><b>系统配置(存储 / 七牛直传 / 邮件)</b></template>
    <el-form label-width="120px" style="max-width:680px">
      <el-form-item label="存储方式">
        <el-select v-model="sysForm.storageDriver" style="width:220px">
          <el-option label="本地磁盘 local" value="local" />
          <el-option label="Cloudflare R2(推荐)" value="r2" />
          <el-option label="七牛云 qiniu" value="qiniu" />
        </el-select>
      </el-form-item>
      <el-form-item label="图片访问域名">
        <el-input v-model="sysForm.fileviewurlpre" placeholder="https://cdn.example.com/(以 / 结尾)" />
      </el-form-item>

      <el-divider content-position="left">七牛云</el-divider>
      <el-form-item label="Bucket"><el-input v-model="sysForm.qiniu.bucket" /></el-form-item>
      <el-form-item label="AccessKey"><el-input v-model="sysForm.qiniu.ak" /></el-form-item>
      <el-form-item label="SecretKey">
        <el-input v-model="sysForm.qiniu.sk" type="password" :placeholder="sysFlags.skSet ? '已设置,留空表示不修改' : '未设置'" />
      </el-form-item>
      <el-form-item label="区域">
        <el-select v-model="sysForm.qiniu.zone" style="width:240px">
          <el-option v-for="z in zones" :key="z" :label="z" :value="z" />
        </el-select>
      </el-form-item>
      <el-form-item label="Path 前缀">
        <el-input v-model="sysForm.qiniu.pathto" placeholder="可选,如 uploads/" />
      </el-form-item>

      <el-divider content-position="left">Cloudflare R2</el-divider>
      <el-form-item label="Account ID"><el-input v-model="sysForm.r2.accountid" /></el-form-item>
      <el-form-item label="Endpoint">
        <el-input v-model="sysForm.r2.endpoint" placeholder="留空则用 https://<accountid>.r2.cloudflarestorage.com" />
      </el-form-item>
      <el-form-item label="Bucket"><el-input v-model="sysForm.r2.bucket" /></el-form-item>
      <el-form-item label="Access Key ID"><el-input v-model="sysForm.r2.accesskeyid" /></el-form-item>
      <el-form-item label="Secret Access Key">
        <el-input v-model="sysForm.r2.secretaccesskey" type="password" :placeholder="sysFlags.r2SecretSet ? '已设置,留空表示不修改' : '未设置'" />
      </el-form-item>
      <el-form-item label="公开访问前缀">
        <el-input v-model="sysForm.r2.publicurlpre" placeholder="https://img.example.com/(以 / 结尾)" />
      </el-form-item>
      <el-form-item label="Path 前缀">
        <el-input v-model="sysForm.r2.pathto" placeholder="可选,如 uploads/" />
      </el-form-item>

      <el-divider content-position="left">邮件服务 SMTP(注册验证码)</el-divider>
      <el-form-item label="Host"><el-input v-model="sysForm.smtp.host" placeholder="smtp.qq.com" /></el-form-item>
      <el-form-item label="Port"><el-input v-model="sysForm.smtp.port" placeholder="465" /></el-form-item>
      <el-form-item label="账号"><el-input v-model="sysForm.smtp.user" placeholder="发信邮箱" /></el-form-item>
      <el-form-item label="密码/授权码">
        <el-input v-model="sysForm.smtp.password" type="password" :placeholder="sysFlags.passSet ? '已设置,留空表示不修改' : '未设置'" />
      </el-form-item>
      <el-form-item label="发件人"><el-input v-model="sysForm.smtp.from" placeholder="留空则用账号" /></el-form-item>
      <el-form-item label="发件人名称"><el-input v-model="sysForm.smtp.fromname" /></el-form-item>
      <el-form-item label="加密方式">
        <el-select v-model="sysForm.smtp.secure" style="width:220px">
          <el-option label="SSL(465)" value="1" />
          <el-option label="STARTTLS(587)" value="0" />
        </el-select>
      </el-form-item>

      <el-divider content-position="left">关于社团</el-divider>
      <el-form-item label="关于内容">
        <el-input v-model="sysForm.about" type="textarea" :rows="6" placeholder="支持 Markdown,显示在 /about 页面" />
      </el-form-item>

      <el-form-item>
        <el-button type="primary" :loading="sysSaving" @click="saveSys">保存系统配置</el-button>
      </el-form-item>
    </el-form>
  </el-card>

  <div v-loading="loading">
    <el-card v-for="(items, groupName) in groups" :key="groupName" class="group-card" shadow="never">
      <template #header><b>{{ groupName || $t('setting.noGroup') }}</b></template>
      <div v-for="row in items" :key="row.id" class="setting-row">
        <span class="name">{{ row.configName }}</span>
        <el-input v-model="row.configValue" class="val" />
        <el-button type="primary" @click="saveRow(row)">{{ $t('common.save') }}</el-button>
        <el-button type="danger" plain @click="removeRow(row)">{{ $t('common.del') }}</el-button>
      </div>
      <p v-if="!items.length" class="muted">{{ $t('setting.emptyGroup') }}</p>
    </el-card>
    <p v-if="!Object.keys(groups).length" class="muted">{{ $t('setting.empty') }}</p>
  </div>

  <el-dialog v-model="dialog" :title="$t('setting.addItem')" width="460px">
    <el-form label-width="70px">
      <el-form-item :label="$t('setting.group')"><el-input v-model="form.ConfigGroup" /></el-form-item>
      <el-form-item :label="$t('setting.cfgName')"><el-input v-model="form.ConfigName" /></el-form-item>
      <el-form-item :label="$t('setting.cfgValue')"><el-input v-model="form.ConfigValue" /></el-form-item>
      <el-form-item :label="$t('setting.cfgType')"><el-input v-model="form.ConfigType" placeholder="text" /></el-form-item>
      <el-form-item :label="$t('setting.cfgOrder')"><el-input v-model.number="form.ConfigOrder" type="number" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialog = false">{{ $t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="submitAdd">{{ $t('common.add') }}</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.bar { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.page-title { margin: 0; font-size: 20px; }
.group-card { margin-bottom: 16px; }
.setting-row { display: flex; align-items: center; gap: 10px; margin-bottom: 10px; }
.setting-row .name { width: 160px; color: #555; flex-shrink: 0; }
.setting-row .val { flex: 1; }
.muted { color: #999; font-size: 13px; }
</style>
