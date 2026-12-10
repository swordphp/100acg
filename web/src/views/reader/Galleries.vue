<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api'
import GalleryFanCard from '@/components/GalleryFanCard.vue'

const galleries = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    galleries.value = (await api.pubGalleries()) || []
  } catch (e) {
    galleries.value = []
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <router-link to="/" class="back-link">{{ $t('reader.backHome') }}</router-link>
  <div class="section-head" style="margin-top:6px">
    <h2>{{ $t('reader.galleries.title') }}</h2>
    <span class="more">{{ $t('reader.galleries.total', { n: galleries.length }) }}</span>
  </div>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <template v-else>
    <div class="gallery-fan-grid">
      <GalleryFanCard v-for="g in galleries" :key="g.id" :gallery="g" />
    </div>
    <p v-if="!galleries.length" class="empty">{{ $t('reader.galleries.empty') }}</p>
  </template>
</template>

<style scoped>
.gallery-fan-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 360px), 1fr));
  gap: 24px;
  justify-items: center;
}
</style>
