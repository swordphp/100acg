<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WaveDivider from '@/components/WaveDivider.vue'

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
  return (m.tagline || '').trim() || '这个成员很神秘,还没写一句话标签。'
}

onMounted(async () => {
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
    <span class="hero-badge">MEMBERS · 成员</span>
    <h1 class="timeline-title">核心成员墙</h1>
    <p class="timeline-sub">每一张脸、每一个外号,都是社团的一部分。</p>
  </section>

  <WaveDivider />

  <div v-if="loading" class="empty">加载中…</div>
  <template v-else>
    <div class="member-grid">
      <article v-for="m in members" :key="m.id" class="member-card tape">
        <div class="avatar" :style="{ '--hue': hueOf(m) }">
          <img v-if="m.headImageUri" :src="m.headImageUri" :alt="m.nickName" loading="lazy" />
          <span v-else>{{ emojiOf(m) }}</span>
        </div>
        <h3>{{ m.nickName || '未命名成员' }}</h3>
        <span class="member-role" :class="{ admin: m.role === 'admin' }">
          {{ m.role === 'admin' ? '管理员' : '成员' }}
        </span>
        <p class="member-tag">{{ taglineOf(m) }}</p>
        <div class="member-since">加入于 {{ fmtDate(m.createTime) }}</div>
      </article>
    </div>

    <p v-if="!members.length" class="empty">还没有成员,快来成为第一个吧。</p>
    <div v-if="members.length" class="member-cta">
      <router-link to="/register" class="btn primary">加入我们</router-link>
    </div>
  </template>
</template>
