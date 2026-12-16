<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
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
const savingProfile = ref(false)
const msg = ref('')
const pw = reactive({ oldPassword: '', newPassword: '' })
const invites = ref([])
const inviteLimit = ref(5)
const inviteRemaining = ref(5)
const generatingInvite = ref(false)
const inviteMsg = ref('')
const joinRequests = ref([])
const joinMsg = ref('')
const joinBusy = ref(0)
const avatarPresets = ref([])
const presetOpen = ref(false)
const avatarUploading = ref(false)
const CROP_VIEW = 280
const GIF_MAX_BYTES = 1024 * 1024
const crop = reactive({
  open: false, src: '', el: null, w: 0, h: 0,
  zoom: 1, x: 0, y: 0,
  dragging: false, startX: 0, startY: 0, ox: 0, oy: 0,
  uploading: false,
})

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
  if (!auth.isLoggedIn()) return
  syncProfile()
  loadArticles()
  loadInvites()
  loadJoinRequests()
  loadAvatarPresets()
})

async function loadJoinRequests() {
  try {
    joinRequests.value = (await api.memberJoinRequests()) || []
  } catch (e) {
    joinRequests.value = []
  }
}

function joinStatusLabel(s) {
  return {
    pending: 'memberArea.joinPending',
    approved: 'memberArea.joinApproved',
    verified: 'memberArea.joinVerified',
    rejected: 'memberArea.joinRejected',
  }[s] || 'memberArea.joinPending'
}

async function approveJoin(row) {
  joinMsg.value = ''
  joinBusy.value = row.id
  try {
    await api.memberJoinApprove(row.id)
    joinMsg.value = t('memberArea.joinMailSent')
    await loadJoinRequests()
  } catch (e) {
    joinMsg.value = e.message || t('memberArea.joinActionFailed')
  } finally {
    joinBusy.value = 0
  }
}

async function rejectJoin(row) {
  if (!confirm(t('memberArea.joinRejectConfirm', { email: row.email }))) return
  joinMsg.value = ''
  joinBusy.value = row.id
  try {
    await api.memberJoinReject(row.id)
    joinMsg.value = t('memberArea.joinRejectedMsg')
    await loadJoinRequests()
  } catch (e) {
    joinMsg.value = e.message || t('memberArea.joinActionFailed')
  } finally {
    joinBusy.value = 0
  }
}

async function loadAvatarPresets() {
  try {
    const data = await api.memberAvatarPresets()
    avatarPresets.value = (data && data.urls) || []
  } catch (e) {
    avatarPresets.value = []
  }
}

function pickPreset(url) {
  profile.headImageUri = url
  presetOpen.value = false
}

const cropBaseScale = computed(() =>
  crop.w && crop.h ? CROP_VIEW / Math.min(crop.w, crop.h) : 1
)

const cropStyle = computed(() => ({
  width: Math.round(crop.w * cropBaseScale.value) + 'px',
  height: Math.round(crop.h * cropBaseScale.value) + 'px',
  transform: `translate(calc(-50% + ${crop.x}px), calc(-50% + ${crop.y}px)) scale(${crop.zoom})`,
}))

function clampCrop() {
  const s = cropBaseScale.value * crop.zoom
  const maxX = Math.max(0, (crop.w * s - CROP_VIEW) / 2)
  const maxY = Math.max(0, (crop.h * s - CROP_VIEW) / 2)
  crop.x = Math.min(maxX, Math.max(-maxX, crop.x))
  crop.y = Math.min(maxY, Math.max(-maxY, crop.y))
}

function openCrop(file) {
  const url = URL.createObjectURL(file)
  const img = new Image()
  img.onload = () => {
    crop.src = url
    crop.el = img
    crop.w = img.naturalWidth || img.width
    crop.h = img.naturalHeight || img.height
    crop.zoom = 1
    crop.x = 0
    crop.y = 0
    crop.open = true
  }
  img.onerror = () => {
    URL.revokeObjectURL(url)
    alert(t('memberArea.uploadFailed'))
  }
  img.src = url
}

function closeCrop() {
  if (crop.src) URL.revokeObjectURL(crop.src)
  crop.open = false
  crop.src = ''
  crop.el = null
  crop.dragging = false
}

function cropDown(e) {
  if (!crop.open) return
  crop.dragging = true
  crop.startX = e.clientX
  crop.startY = e.clientY
  crop.ox = crop.x
  crop.oy = crop.y
  if (e.currentTarget && e.currentTarget.setPointerCapture) {
    try { e.currentTarget.setPointerCapture(e.pointerId) } catch (err) {}
  }
}

function cropMove(e) {
  if (!crop.dragging) return
  crop.x = crop.ox + (e.clientX - crop.startX)
  crop.y = crop.oy + (e.clientY - crop.startY)
  clampCrop()
}

function cropUp() {
  crop.dragging = false
}

async function confirmCrop() {
  if (!crop.el || crop.uploading) return
  crop.uploading = true
  try {
    const s = cropBaseScale.value * crop.zoom
    const srcSize = CROP_VIEW / s
    const cx = crop.w / 2 - crop.x / s
    const cy = crop.h / 2 - crop.y / s
    const sx = Math.max(0, Math.min(crop.w - srcSize, cx - srcSize / 2))
    const sy = Math.max(0, Math.min(crop.h - srcSize, cy - srcSize / 2))
    const canvas = document.createElement('canvas')
    canvas.width = 320
    canvas.height = 320
    canvas.getContext('2d').drawImage(crop.el, sx, sy, srcSize, srcSize, 0, 0, 320, 320)
    const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.9))
    if (!blob) throw new Error(t('memberArea.uploadFailed'))
    profile.headImageUri = await uploadImage(new File([blob], 'avatar.jpg', { type: 'image/jpeg' }))
    closeCrop()
  } catch (e) {
    alert(e.message || t('memberArea.uploadFailed'))
  } finally {
    crop.uploading = false
  }
}

function isGifFile(file) {
  return file.type === 'image/gif' || /\.gif$/i.test(file.name || '')
}

// GIF 头像保留动画,不做裁剪和压缩;文件名不是 .gif 时补正扩展名,
// 避免七牛按错误扩展名返回 Content-Type 导致动画不播放。
function normalizeGifFile(file) {
  if (/\.gif$/i.test(file.name || '')) return file
  const base = (file.name || 'avatar').replace(/\.[^.]+$/, '') || 'avatar'
  return new File([file], `${base}.gif`, { type: 'image/gif' })
}

async function onAvatar(ev) {
  const file = ev.target.files && ev.target.files[0]
  ev.target.value = ''
  if (!file) return
  // 动态 GIF:不动画面、不压缩,超过 1MB 直接报错。
  if (isGifFile(file)) {
    if (file.size > GIF_MAX_BYTES) {
      alert(t('memberArea.avatarGifTooLarge'))
      return
    }
    avatarUploading.value = true
    try {
      profile.headImageUri = await uploadImage(normalizeGifFile(file))
    } catch (e) {
      alert(e.message || t('memberArea.uploadFailed'))
    } finally {
      avatarUploading.value = false
    }
    return
  }
  openCrop(file)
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
    <div class="member-tools">
      <router-link to="/member/galleries" class="btn small">{{ $t('memberGallery.title') }}</router-link>
      <router-link to="/member/new" class="btn small primary">{{ $t('memberArea.write') }}</router-link>
    </div>
  </div>

  <div class="profile-layout">
    <aside class="profile-anchor">
      <a href="#profile" @click.prevent="goSection('profile')">{{ $t('memberArea.home') }}</a>
      <a href="#password" @click.prevent="goSection('password')">{{ $t('memberArea.passwordTitle') }}</a>
      <a href="#invites" @click.prevent="goSection('invites')">{{ $t('memberArea.inviteTitle') }}</a>
      <a href="#joins" @click.prevent="goSection('joins')">{{ $t('memberArea.joinTitle') }}</a>
      <a href="#articles" @click.prevent="goSection('articles')">{{ $t('memberArea.myArticles') }}</a>
      <router-link to="/member/works">{{ $t('work.myWorks') }}</router-link>
    </aside>

    <div class="profile-content">
      <div class="panel" id="profile">
        <h2>{{ $t('memberArea.home') }}</h2>
    <div class="field">
      <label>{{ $t('memberArea.avatar') }}</label>
      <div class="avatar-row">
        <div class="avatar-preview">
          <img v-if="profile.headImageUri" :src="profile.headImageUri" alt="" />
          <span v-else>{{ (profile.nickname || '?').slice(0, 1) }}</span>
        </div>
        <div class="avatar-actions">
          <label class="btn small" style="cursor:pointer">
            {{ $t('memberArea.uploadAvatar') }}
            <input type="file" accept="image/*" hidden @change="onAvatar" />
          </label>
          <button type="button" class="btn small" :disabled="!avatarPresets.length" @click="presetOpen = true">
            {{ $t('memberArea.choosePreset') }}
          </button>
          <span class="muted" v-if="avatarUploading">{{ $t('memberArea.uploading') }}</span>
          <span class="muted" v-else-if="profile.headImageUri">{{ $t('memberArea.set') }}</span>
        </div>
      </div>
      <p class="avatar-hint muted">{{ $t('memberArea.avatarHint') }}</p>
      <p class="avatar-hint avatar-gif-hint">{{ $t('memberArea.avatarGifHint') }}</p>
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

  <div class="panel" id="joins">
    <div class="section-head" style="margin-bottom:12px">
      <h2 style="margin:0">{{ $t('memberArea.joinTitle') }}</h2>
      <span class="muted" style="font-size:13px">{{ $t('memberArea.joinHint') }}</span>
    </div>
    <p v-if="joinMsg" class="muted" style="font-size:13px">{{ joinMsg }}</p>
    <div v-for="r in joinRequests" :key="r.id" class="list-row">
      <div class="grow">
        <b>{{ r.email }}</b>
        <span class="badge" style="margin-left:8px">{{ $t(joinStatusLabel(r.status)) }}</span>
        <div class="muted" style="font-size:13px">{{ fmtDate(r.createTime, true) }}</div>
      </div>
      <template v-if="r.status === 'pending'">
        <button class="btn small primary" :disabled="joinBusy === r.id" @click="approveJoin(r)">
          {{ $t('memberArea.joinAccept') }}
        </button>
        <button class="btn small ghost" :disabled="joinBusy === r.id" @click="rejectJoin(r)">
          {{ $t('memberArea.joinRejectBtn') }}
        </button>
      </template>
      <button v-else-if="r.status === 'approved'" class="btn small" :disabled="joinBusy === r.id" @click="approveJoin(r)">
        {{ $t('memberArea.joinResend') }}
      </button>
    </div>
    <p v-if="!joinRequests.length" class="empty">{{ $t('memberArea.joinEmpty') }}</p>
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

  <div v-if="presetOpen" class="modal-mask" @click.self="presetOpen = false">
    <div class="modal-card preset-card">
      <div class="modal-head">
        <h3>{{ $t('memberArea.choosePreset') }}</h3>
        <button type="button" class="modal-x" @click="presetOpen = false">×</button>
      </div>
      <p class="muted" style="margin:0 0 10px;font-size:13px">{{ $t('memberArea.choosePresetHint') }}</p>
      <div class="preset-grid">
        <button
          v-for="u in avatarPresets"
          :key="u"
          type="button"
          class="preset-item"
          :class="{ on: profile.headImageUri === u }"
          @click="pickPreset(u)"
        >
          <img :src="u" alt="" loading="lazy" />
        </button>
      </div>
    </div>
  </div>

  <div v-if="crop.open" class="modal-mask">
    <div class="modal-card crop-card">
      <div class="modal-head">
        <h3>{{ $t('memberArea.cropTitle') }}</h3>
        <button type="button" class="modal-x" @click="closeCrop()">×</button>
      </div>
      <div
        class="crop-view"
        @pointerdown="cropDown"
        @pointermove="cropMove"
        @pointerup="cropUp"
        @pointercancel="cropUp"
      >
        <img v-if="crop.src" :src="crop.src" :style="cropStyle" alt="" draggable="false" />
        <span class="crop-ring" aria-hidden="true"></span>
      </div>
      <input class="crop-zoom" type="range" min="1" max="3" step="0.01" v-model.number="crop.zoom" @input="clampCrop" />
      <div class="modal-foot">
        <button class="btn" @click="closeCrop()">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="crop.uploading" @click="confirmCrop">
          {{ crop.uploading ? $t('memberArea.uploading') : $t('memberArea.cropConfirm') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.member-tools {
  margin-left: auto;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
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
  .member-head { flex-wrap: wrap; }
  .member-tools { margin-left: 0; width: 100%; }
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
.avatar-row { display: flex; align-items: center; gap: 16px; }
.avatar-preview {
  width: 72px; height: 72px; border-radius: 50%; overflow: hidden; flex: 0 0 auto;
  border: 1px solid var(--border); background: #2a2d36;
  display: flex; align-items: center; justify-content: center;
  font-size: 24px; color: var(--muted);
}
.avatar-preview img { width: 100%; height: 100%; object-fit: cover; display: block; }
.avatar-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
.avatar-hint { margin: 8px 0 0; font-size: 12px; line-height: 1.65; }
.avatar-gif-hint { margin-top: 4px; color: var(--accent-2); }
.modal-mask {
  position: fixed; inset: 0; z-index: 1000; padding: 20px;
  background: rgba(5, 7, 12, 0.72);
  display: flex; align-items: center; justify-content: center;
}
.modal-card {
  width: min(560px, 100%); max-height: min(86vh, 720px);
  display: flex; flex-direction: column;
  background: var(--card); border: 1px solid var(--border);
  border-radius: var(--radius); box-shadow: var(--shadow-hover);
  padding: 18px 20px;
}
.modal-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; }
.modal-head h3 { margin: 0; font-size: 17px; }
.modal-x {
  border: none; background: transparent; color: var(--muted);
  font-size: 22px; line-height: 1; cursor: pointer; padding: 0 4px;
}
.modal-x:hover { color: var(--fg); }
.preset-grid {
  display: grid; grid-template-columns: repeat(auto-fill, minmax(64px, 1fr));
  grid-auto-rows: 31px; gap: 10px;
  overflow-y: auto; padding: 4px 2px 2px;
}
.preset-item {
  position: relative; z-index: 1;
  width: 64px; height: 64px; justify-self: center;
  padding: 0; border-radius: 50%; overflow: hidden;
  border: 2px solid transparent; background: #222; cursor: pointer;
}
.preset-item img { width: 100%; height: 100%; object-fit: cover; display: block; }
.preset-item:hover, .preset-item.on { z-index: 3; }
.preset-item:hover { border-color: var(--accent-2); }
.preset-item.on { border-color: var(--accent); }
.crop-card { width: min(360px, 100%); }
.crop-view {
  position: relative; width: 280px; height: 280px; margin: 6px auto 14px;
  border-radius: 50%; overflow: hidden; background: #0b0d12;
  cursor: grab; touch-action: none;
}
.crop-view:active { cursor: grabbing; }
.crop-view img {
  position: absolute; left: 50%; top: 50%;
  max-width: none; user-select: none; -webkit-user-drag: none;
  transform-origin: center;
}
.crop-ring {
  position: absolute; inset: 0; border-radius: 50%; pointer-events: none;
  box-shadow: inset 0 0 0 2px rgba(255, 255, 255, 0.55);
}
.crop-zoom { width: 100%; margin: 0 0 14px; accent-color: var(--accent); }
.modal-foot { display: flex; justify-content: flex-end; gap: 10px; }
</style>
