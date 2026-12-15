<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import WaveDivider from '@/components/WaveDivider.vue'

const { t } = useI18n()
const auth = useAuthStore()
const members = ref([])
const loading = ref(true)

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
</template>
