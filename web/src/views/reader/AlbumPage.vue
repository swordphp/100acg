<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import api from '@/api'
import { fmtDate } from '@/utils/format'

const props = defineProps({ id: { type: [String, Number], required: true } })
const route = useRoute()
const album = ref(null)
const articles = ref([])
const loading = ref(true)
const notFound = ref(false)

async function load(id) {
  loading.value = true
  notFound.value = false
  try {
    const data = await api.pubAlbum(id)
    album.value = data.album
    articles.value = data.articles || []
    if (album.value && album.value.albumName) document.title = album.value.albumName
  } catch (e) {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.id, (id) => load(id))
onMounted(() => load(route.params.id || props.id))
</script>

<template>
  <router-link to="/albums" class="back-link">{{ $t('reader.allAlbums') }}</router-link>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <div v-else-if="notFound" class="empty">{{ $t('reader.notFoundAlbum') }}</div>

  <template v-else>
    <div class="section-head">
      <h2>{{ album.albumName }}</h2>
      <span class="more">{{ $t('reader.albums.count', { n: articles.length }) }}</span>
    </div>
    <div class="post-grid">
      <router-link v-for="a in articles" :key="a.id" class="post-card" :to="`/article/${a.id}`">
        <h2>{{ a.title }}</h2>
        <div class="post-meta">{{ a.authorInfo && a.authorInfo.nickName }} · {{ fmtDate(a.updateTime) }}</div>
        <div v-if="a.brief" class="post-brief">{{ a.brief }}</div>
      </router-link>
    </div>
    <p v-if="!articles.length" class="empty">{{ $t('reader.noAlbumArticles') }}</p>
  </template>
</template>
