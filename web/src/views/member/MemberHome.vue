<script setup>
import { ref, reactive, onMounted } from 'vue'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { uploadImage } from '@/utils/qiniu'
import { fmtDate } from '@/utils/format'

const auth = useAuthStore()
const articles = ref([])
const loading = ref(false)
const profile = reactive({ nickname: '', headImageUri: '', tagline: '' })
const uploadingAvatar = ref(false)
const savingProfile = ref(false)
const msg = ref('')
const pw = reactive({ oldPassword: '', newPassword: '' })

function syncProfile() {
  profile.nickname = (auth.user && auth.user.nickName) || ''
  profile.headImageUri = (auth.user && auth.user.headImageUri) || ''
  profile.tagline = (auth.user && auth.user.tagline) || ''
}

async function loadArticles() {
  loading.value = true
  try {
    articles.value = (await api.memberArticles()) || []
  } catch (e) {
    articles.value = []
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  if (!auth.checked) await auth.fetchMe()
  syncProfile()
  loadArticles()
})

async function onAvatar(ev) {
  const file = ev.target.files && ev.target.files[0]
  if (!file) return
  uploadingAvatar.value = true
  try {
    profile.headImageUri = await uploadImage(file)
  } catch (e) {
    alert(e.message || '上传失败')
  } finally {
    uploadingAvatar.value = false
    ev.target.value = ''
  }
}

async function saveProfile() {
  savingProfile.value = true
  msg.value = ''
  try {
    const u = await api.authProfile(profile)
    auth.user = u
    msg.value = '资料已保存'
  } catch (e) {
    msg.value = e.message || '保存失败'
  } finally {
    savingProfile.value = false
  }
}

async function changePassword() {
  msg.value = ''
  if (!pw.oldPassword || !pw.newPassword) {
    msg.value = '请填写原密码和新密码'
    return
  }
  try {
    await api.authPassword(pw)
    pw.oldPassword = ''
    pw.newPassword = ''
    msg.value = '密码已修改'
  } catch (e) {
    msg.value = e.message || '修改失败'
  }
}

async function removeArticle(a) {
  if (!confirm(`删除文章「${a.title}」?`)) return
  try {
    await api.memberArticleRemove(a.id)
    loadArticles()
  } catch (e) {
    alert(e.message || '删除失败')
  }
}
</script>

<template>
  <div class="member-head">
    <div class="member-avatar">
      <img v-if="profile.headImageUri" :src="profile.headImageUri" alt="" style="width:100%;height:100%;border-radius:50%;object-fit:cover" />
      <span v-else>{{ (profile.nickname || '?').slice(0, 1) }}</span>
    </div>
    <div>
      <div class="member-name">{{ profile.nickname || '成员' }}</div>
      <div class="member-sub">{{ auth.user && auth.user.accountEmail }}</div>
      <div v-if="profile.tagline" class="member-sub">「{{ profile.tagline }}」</div>
    </div>
  </div>

  <div class="panel">
    <h2>个人资料</h2>
    <div class="field">
      <label>头像</label>
      <div style="display:flex;align-items:center;gap:12px">
        <label class="btn small" style="cursor:pointer">
          {{ uploadingAvatar ? '上传中…' : '上传头像' }}
          <input type="file" accept="image/*" hidden @change="onAvatar" />
        </label>
        <span class="muted" v-if="profile.headImageUri">已设置</span>
      </div>
    </div>
    <div class="field">
      <label>昵称</label>
      <input v-model="profile.nickname" class="input" />
    </div>
    <div class="field">
      <label>一句话标签(会显示在成员墙,最多 60 字)</label>
      <input v-model="profile.tagline" class="input" maxlength="60" placeholder="例如:本命是鹿乃子,永远在补番" />
    </div>
    <div class="field">
      <label>邮箱(不可修改)</label>
      <input :value="auth.user && auth.user.accountEmail" class="input" disabled />
    </div>
    <button class="btn primary" :disabled="savingProfile" @click="saveProfile">保存资料</button>
  </div>

  <div class="panel">
    <h2>修改密码</h2>
    <div class="field"><label>原密码</label><input v-model="pw.oldPassword" class="input" type="password" /></div>
    <div class="field"><label>新密码(至少 6 位)</label><input v-model="pw.newPassword" class="input" type="password" /></div>
    <button class="btn" @click="changePassword">修改密码</button>
  </div>

  <div class="panel">
    <div class="section-head" style="margin-bottom:12px">
      <h2 style="margin:0">我的文章</h2>
      <router-link to="/member/new" class="btn small primary">写文章</router-link>
    </div>
    <p v-if="msg" class="muted">{{ msg }}</p>
    <div v-if="loading" class="muted">加载中…</div>
    <template v-else>
      <div v-for="a in articles" :key="a.id" class="list-row">
        <div class="grow">
          <router-link :to="`/article/${a.id}`"><b>{{ a.title }}</b></router-link>
          <div class="muted" style="font-size:13px">
            {{ fmtDate(a.updateTime, true) }}
            <span class="badge" :class="{ draft: a.pubStatus !== 1 }" style="margin-left:8px">{{ a.pubStatus === 1 ? '已发布' : '草稿' }}</span>
          </div>
        </div>
        <router-link :to="`/member/edit/${a.id}`" class="btn small">编辑</router-link>
        <button class="btn small ghost" @click="removeArticle(a)">删除</button>
      </div>
      <p v-if="!articles.length" class="empty">还没有文章,去写一篇吧。</p>
    </template>
  </div>
</template>
