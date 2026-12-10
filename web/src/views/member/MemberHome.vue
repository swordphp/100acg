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
const invites = ref([])
const inviteLimit = ref(5)
const inviteRemaining = ref(5)
const generatingInvite = ref(false)
const inviteMsg = ref('')

function goSection(id) {
  const el = document.getElementById(id)
  if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function syncProfile() {
  profile.nickname = (auth.user && auth.user.nickName) || ''
  profile.headImageUri = (auth.user && auth.user.headImageUri) || ''
  profile.tagline = (auth.user && auth.user.tagline) || ''
}

function visibilityLabel(v) {
  if (v === 'public') return t('memberArea.visibilityPublic')
  if (v === 'private') return t('memberArea.visibilityPrivate')
  return t('memberArea.visibilityMember')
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
  loadInvites()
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

async function loadInvites() {
  try {
    const data = await api.memberInvites()
    invites.value = (data && data.codes) || []
    inviteLimit.value = (data && data.limit) || 5
    inviteRemaining.value = (data && data.remaining) || 0
  } catch (e) {
    inviteMsg.value = e.message || t('memberArea.inviteLoadFailed')
  }
}

async function generateInvite() {
  inviteMsg.value = ''
  generatingInvite.value = true
  try {
    const data = await api.memberInviteGenerate()
    if (data && data.code) invites.value = [data.code, ...invites.value]
    if (data) {
      inviteLimit.value = data.limit || inviteLimit.value
      inviteRemaining.value = data.remaining
    }
  } catch (e) {
    inviteMsg.value = e.message || t('memberArea.inviteFailed')
  } finally {
    generatingInvite.value = false
  }
}

async function copyInvite(code) {
  try {
    await navigator.clipboard.writeText(code)
    inviteMsg.value = t('memberArea.copied')
  } catch (e) {
    inviteMsg.value = t('memberArea.copyFailed')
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

  <div class="profile-layout">
    <aside class="profile-anchor">
      <a href="#profile" @click.prevent="goSection('profile')">{{ $t('memberArea.home') }}</a>
      <a href="#password" @click.prevent="goSection('password')">{{ $t('memberArea.passwordTitle') }}</a>
      <a href="#invites" @click.prevent="goSection('invites')">{{ $t('memberArea.inviteTitle') }}</a>
      <a href="#articles" @click.prevent="goSection('articles')">{{ $t('memberArea.myArticles') }}</a>
    </aside>

    <div class="profile-content">
      <div class="panel" id="profile">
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

  <div class="panel" id="password">
    <h2>{{ $t('memberArea.passwordTitle') }}</h2>
    <div class="field"><label>{{ $t('memberArea.oldPassword') }}</label><input v-model="pw.oldPassword" class="input" type="password" /></div>
    <div class="field"><label>{{ $t('memberArea.newPassword') }}</label><input v-model="pw.newPassword" class="input" type="password" /></div>
    <button class="btn" @click="changePassword">{{ $t('memberArea.changePassword') }}</button>
  </div>

  <div class="panel" id="invites">
    <div class="section-head" style="margin-bottom:12px">
      <h2 style="margin:0">{{ $t('memberArea.inviteTitle') }}</h2>
      <button class="btn small primary" :disabled="generatingInvite || inviteRemaining <= 0" @click="generateInvite">
        {{ generatingInvite ? $t('memberArea.generating') : $t('memberArea.generate') }}
      </button>
    </div>
    <p class="muted" style="margin:0 0 4px">{{ $t('memberArea.inviteRemaining', { n: inviteRemaining, limit: inviteLimit }) }}</p>
    <p class="muted" style="font-size:13px;margin:0 0 12px">{{ $t('memberArea.inviteHint') }}</p>
    <p v-if="inviteMsg" class="muted" style="font-size:13px">{{ inviteMsg }}</p>
    <div v-for="c in invites" :key="c.id" class="list-row">
      <div class="grow">
        <code style="font-size:16px;letter-spacing:.14em">{{ c.code }}</code>
        <span class="badge" :class="{ draft: c.used }" style="margin-left:8px">{{ c.used ? $t('memberArea.used') : $t('memberArea.unused') }}</span>
      </div>
      <button v-if="!c.used" class="btn small" @click="copyInvite(c.code)">{{ $t('memberArea.copy') }}</button>
    </div>
    <p v-if="!invites.length" class="muted" style="font-size:13px;margin:8px 0 0">{{ $t('memberArea.noInvites') }}</p>
  </div>

  <div class="panel" id="articles">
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
            <span class="badge" style="margin-left:8px">{{ visibilityLabel(a.visibility) }}</span>
          </div>
        </div>
        <router-link :to="`/member/edit/${a.id}`" class="btn small">{{ $t('memberArea.edit') }}</router-link>
        <button class="btn small ghost" @click="removeArticle(a)">{{ $t('memberArea.delete') }}</button>
      </div>
      <p v-if="!articles.length" class="empty">{{ $t('memberArea.empty') }}</p>
    </template>
  </div>
    </div>
  </div>
</template>

<style scoped>
.profile-layout {
  display: grid;
  grid-template-columns: 172px minmax(0, 1fr);
  gap: 22px;
  align-items: start;
}
.profile-anchor {
  position: sticky;
  top: 84px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px 10px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
}
.profile-anchor a {
  padding: 8px 12px;
  border-radius: 8px;
  color: var(--fg-soft);
  font-size: 14px;
  line-height: 1.4;
  transition: background 0.15s ease, color 0.15s ease;
}
.profile-anchor a:hover { background: rgba(255, 255, 255, 0.06); color: var(--fg); }
.profile-content .panel { scroll-margin-top: 96px; }
.profile-content .panel:last-child { margin-bottom: 0; }
@media (max-width: 720px) {
  .profile-layout { grid-template-columns: 1fr; gap: 14px; }
  .profile-anchor {
    position: sticky;
    top: 76px;
    z-index: 10;
    flex-direction: row;
    gap: 6px;
    overflow-x: auto;
    padding: 8px;
  }
  .profile-anchor a { white-space: nowrap; padding: 6px 10px; font-size: 13px; }
  .profile-content .panel { scroll-margin-top: 140px; }
}
</style>
