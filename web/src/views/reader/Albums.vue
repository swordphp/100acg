<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api'

const albums = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    albums.value = (await api.pubAlbums(1)) || []
  } catch (e) {
    albums.value = []
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <router-link to="/" class="back-link">« 返回首页</router-link>
  <div class="section-head" style="margin-top:6px">
    <h2>相册</h2>
  </div>

  <div v-if="loading" class="empty">加载中…</div>
  <template v-else>
    <div class="album-grid">
      <router-link v-for="al in albums" :key="al.id" class="album-card tape" :to="`/album/${al.id}`">
        <h3>{{ al.albumName }}</h3>
        <div class="muted">{{ al.articleTotal }} 篇作品</div>
      </router-link>
    </div>
    <p v-if="!albums.length" class="empty">还没有公开的相册。</p>
  </template>
</template>
