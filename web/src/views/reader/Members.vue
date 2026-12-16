<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import WaveDivider from '@/components/WaveDivider.vue'
import BaseModal from '@/components/BaseModal.vue'

const { t } = useI18n()
const auth = useAuthStore()
const members = ref([])
const loading = ref(true)

const joinOpen = ref(false)
const joinTarget = ref(null)
const joinForm = reactive({ email: '', password: '' })
const joinSubmitting = ref(false)
const joinError = ref('')
const joinDone = ref(false)

const emojis = ['🐱', '🐶', '🐰', '🦊', '🐼', '🐨', '🐯', '🦄', '🐸', '🐧', '🦉', '🐙', '🐳', '🦋']

function emojiOf(m) {
  return emojis[(m.id || 0) % emojis.length]
}
function hueOf(m) {
  return ((m.id || 0) * 47) % 360
}
function taglineOf(m) {
  return (m.tagline || '').trim() || t('reader.members.noTagline')
}

function isSelf(m) {
  return !!(auth.user && auth.user.id === m.id)
}

function openJoin(m) {
  joinTarget.value = m
  joinForm.email = ''
  joinForm.password = ''
  joinError.value = ''
  joinDone.value = false
  joinOpen.value = true
}

function closeJoin() {
  if (!joinSubmitting.value) joinOpen.value = false
}

async function submitJoin() {
  joinError.value = ''
  if (!joinForm.email || !joinForm.password) {
    joinError.value = t('reader.members.joinRequired')
    return
  }
  joinSubmitting.value = true
  try {
    await api.joinRequest({
      email: joinForm.email,
      password: joinForm.password,
      targetUserId: joinTarget.value.id,
    })
    joinDone.value = true
  } catch (e) {
    joinError.value = e.message || t('reader.members.joinFailed')
  } finally {
    joinSubmitting.value = false
  }
}

onMounted(async () => {
  if (!auth.checked) auth.fetchMe()
  try {
    members.value = (await api.pubMembers()) || []
  } catch (e) {
    members.value = []
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <section class="timeline-hero">
    <h1 class="timeline-title">{{ $t('reader.members.title') }}</h1>
    <p class="timeline-sub">{{ $t('reader.members.sub') }}</p>
  </section>

  <WaveDivider />

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <template v-else>
    <div class="member-grid">
      <article v-for="m in members" :key="m.id" class="member-card tape">
        <button
          v-if="!isSelf(m)"
          type="button"
          class="join-float"
          @click="openJoin(m)"
        >{{ $t('reader.members.askJoin') }}</button>
        <div class="avatar" :style="{ '--hue': hueOf(m) }">
          <img v-if="m.headImageUri" :src="m.headImageUri" :alt="m.nickName" loading="lazy" />
          <span v-else>{{ emojiOf(m) }}</span>
        </div>
        <h3>{{ m.nickName || $t('reader.members.unnamed') }}</h3>
        <span class="member-role" :class="{ admin: m.role === 'admin' }">
          {{ m.role === 'admin' ? $t('reader.members.admin') : $t('reader.members.member') }}
        </span>
        <p class="member-tag">{{ taglineOf(m) }}</p>
        <div class="member-since">{{ $t('reader.members.joined', { date: fmtDate(m.createTime) }) }}</div>
      </article>
    </div>

    <p v-if="!members.length" class="empty">{{ $t('reader.members.empty') }}</p>
    <div v-if="members.length" class="member-cta">
      <router-link v-if="auth.isLoggedIn()" to="/member" class="btn primary">{{ $t('reader.members.invite') }}</router-link>
      <router-link v-else to="/register" class="btn primary">{{ $t('reader.members.join') }}</router-link>
    </div>
  </template>

  <BaseModal :open="joinOpen" :title="$t('reader.members.joinTitle')" @close="closeJoin">
    <template v-if="joinDone">
      <p class="join-done">
        {{ $t('reader.members.joinSubmitted', { name: (joinTarget && joinTarget.nickName) || $t('reader.members.unnamed') }) }}
      </p>
      <p class="muted join-hint">{{ $t('reader.members.joinSubmittedHint') }}</p>
    </template>
    <template v-else>
      <p class="join-target">
        {{ $t('reader.members.joinTarget', { name: (joinTarget && joinTarget.nickName) || $t('reader.members.unnamed') }) }}
      </p>
      <div class="field">
        <label>{{ $t('reader.members.joinEmail') }}</label>
        <input v-model.trim="joinForm.email" class="input" type="email" autocomplete="email" />
      </div>
      <div class="field">
        <label>{{ $t('reader.members.joinPassword') }}</label>
        <input v-model="joinForm.password" class="input" type="password" autocomplete="new-password" />
      </div>
      <p class="muted join-hint">{{ $t('reader.members.joinHint') }}</p>
      <p v-if="joinError" class="join-error">{{ joinError }}</p>
    </template>
    <template #actions>
      <button v-if="joinDone" class="btn primary" @click="closeJoin">{{ $t('reader.members.joinClose') }}</button>
      <template v-else>
        <button class="btn" @click="closeJoin">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="joinSubmitting" @click="submitJoin">
          {{ joinSubmitting ? $t('reader.members.joinSubmitting') : $t('reader.members.joinSubmit') }}
        </button>
      </template>
    </template>
  </BaseModal>
</template>

<style scoped>
.join-float {
  position: absolute;
  top: 10px;
  right: 10px;
  z-index: 2;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border-strong);
  background: var(--card);
  color: var(--fg-soft);
  font-size: 12px;
  line-height: 20px;
  cursor: pointer;
  transition: all .16s ease;
}
.join-float:hover {
  color: #fff;
  border-color: transparent;
  background: linear-gradient(120deg, var(--accent), var(--accent-2));
  transform: translateY(-1px);
}
.join-target { margin: 0 0 14px; font-size: 14px; color: var(--fg); }
.join-hint { font-size: 12px; margin: 2px 0 0; }
.join-done { margin: 4px 0 8px; color: var(--fg); }
.join-error { color: #ff6b81; font-size: 13px; margin: 8px 0 0; }
</style>
