<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { uploadImage } from '@/utils/qiniu'
import { fmtDate } from '@/utils/format'

const { t } = useI18n()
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
    alert(e.message || t('memberArea.uploadFailed'))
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
    msg.value = t('memberArea.saved')
  } catch (e) {
    msg.value = e.message || t('memberArea.saveFailed')
  } finally {
    savingProfile.value = false
  }
}

async function changePassword() {
  msg.value = ''
  if (!pw.oldPassword || !pw.newPassword) {
    msg.value = t('memberArea.needPasswords')
    return
  }
  try {
    await api.authPassword(pw)
    pw.oldPassword = ''
    pw.newPassword = ''
    msg.value = t('memberArea.passwordChanged')
  } catch (e) {
    msg.value = e.message || t('memberArea.changeFailed')
  }
}

async function removeArticle(a) {
  if (!confirm(t('memberArea.confirmDel', { title: a.title }))) return
  try {
    await api.memberArticleRemove(a.id)
    loadArticles()
  } catch (e) {
    alert(e.message || t('memberArea.delFailed'))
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
      <div class="member-name">{{ profile.nickname || $t('memberArea.member') }}</div>
      <div class="member-sub">{{ auth.user && auth.user.accountEmail }}</div>
      <div v-if="profile.tagline" class="member-sub">「{{ profile.tagline }}」</div>
    </div>
  </div>

  <div class="panel">
    <h2>{{ $t('memberArea.home') }}</h2>
    <div class="field">
      <label>{{ $t('memberArea.avatar') }}</label>
      <div style="display:flex;align-items:center;gap:12px">
        <label class="btn small" style="cursor:pointer">
          {{ uploadingAvatar ? $t('memberArea.uploading') : $t('memberArea.uploadAvatar') }}
          <input type="file" accept="image/*" hidden @change="onAvatar" />
        </label>
        <span class="muted" v-if="profile.headImageUri">{{ $t('memberArea.set') }}</span>
      </div>
    </div>
    <div class="field">
      <label>{{ $t('memberArea.nickname') }}</label>
      <input v-model="profile.nickname" class="input" />
    </div>
    <div class="field">
      <label>{{ $t('memberArea.tagline') }}</label>
      <input v-model="profile.tagline" class="input" maxlength="60" :placeholder="$t('memberArea.taglinePh')" />
    </div>
    <div class="field">
      <label>{{ $t('memberArea.email') }}</label>
      <input :value="auth.user && auth.user.accountEmail" class="input" disabled />
    </div>
    <button class="btn primary" :disabled="savingProfile" @click="saveProfile">{{ $t('memberArea.saveProfile') }}</button>
  </div>

  <div class="panel">
    <h2>{{ $t('memberArea.passwordTitle') }}</h2>
    <div class="field"><label>{{ $t('memberArea.oldPassword') }}</label><input v-model="pw.oldPassword" class="input" type="password" /></div>
    <div class="field"><label>{{ $t('memberArea.newPassword') }}</label><input v-model="pw.newPassword" class="input" type="password" /></div>
    <button class="btn" @click="changePassword">{{ $t('memberArea.changePassword') }}</button>
  </div>

  <div class="panel">
    <div class="section-head" style="margin-bottom:12px">
      <h2 style="margin:0">{{ $t('memberArea.myArticles') }}</h2>
      <router-link to="/member/new" class="btn small primary">{{ $t('memberArea.write') }}</router-link>
    </div>
    <p v-if="msg" class="muted">{{ msg }}</p>
    <div v-if="loading" class="muted">{{ $t('common.loading') }}</div>
    <template v-else>
      <div v-for="a in articles" :key="a.id" class="list-row">
        <div class="grow">
          <router-link :to="`/article/${a.id}`"><b>{{ a.title }}</b></router-link>
          <div class="muted" style="font-size:13px">
            {{ fmtDate(a.updateTime, true) }}
            <span class="badge" :class="{ draft: a.pubStatus !== 1 }" style="margin-left:8px">{{ a.pubStatus === 1 ? $t('memberArea.published') : $t('memberArea.draft') }}</span>
          </div>
        </div>
        <router-link :to="`/member/edit/${a.id}`" class="btn small">{{ $t('memberArea.edit') }}</router-link>
        <button class="btn small ghost" @click="removeArticle(a)">{{ $t('memberArea.delete') }}</button>
      </div>
      <p v-if="!articles.length" class="empty">{{ $t('memberArea.empty') }}</p>
    </template>
  </div>
</template>
