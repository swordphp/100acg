<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import api from '@/api'
import GalleryFanCard from '@/components/GalleryFanCard.vue'

const props = defineProps({ id: { type: [String, Number], required: true } })
const route = useRoute()
const gallery = ref(null)
const loading = ref(true)
const notFound = ref(false)
const lightbox = ref(-1)

const images = computed(() => {
  const list = (gallery.value && gallery.value.images) || []
  return list.map((i) => (typeof i === 'string' ? { url: i } : i))
})

async function load(id) {
  loading.value = true
  notFound.value = false
  lightbox.value = -1
  try {
    gallery.value = await api.pubGallery(id)
    if (gallery.value && gallery.value.title) document.title = gallery.value.title
  } catch (e) {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

function openAt(i) { lightbox.value = i }
function close() { lightbox.value = -1 }
function prev() {
  if (!images.value.length) return
  lightbox.value = (lightbox.value - 1 + images.value.length) % images.value.length
}
function next() {
  if (!images.value.length) return
  lightbox.value = (lightbox.value + 1) % images.value.length
}
function onKey(e) {
  if (lightbox.value < 0) return
  if (e.key === 'Escape') close()
  else if (e.key === 'ArrowLeft') prev()
  else if (e.key === 'ArrowRight') next()
}

watch(() => props.id, (id) => load(id))
onMounted(() => {
  load(route.params.id || props.id)
  window.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <router-link to="/galleries" class="back-link">{{ $t('reader.galleries.back') }}</router-link>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <div v-else-if="notFound" class="empty">{{ $t('reader.galleries.notFound') }}</div>

  <template v-else>
    <div class="gallery-hero">
      <GalleryFanCard :gallery="gallery" />
      <div class="gallery-intro">
        <h1 class="gallery-title">{{ gallery.title }}</h1>
        <p v-if="gallery.description" class="gallery-desc">{{ gallery.description }}</p>
        <div v-if="(gallery.tags || []).length" class="gallery-tags">
          <span v-for="tag in gallery.tags" :key="tag.id" class="gallery-tag">{{ tag.tagName }}</span>
        </div>
        <p class="muted">
          {{ $t('reader.galleries.count', { n: images.length }) }}
          <template v-if="gallery.articleId">
            · <router-link :to="`/article/${gallery.articleId}`">{{ $t('reader.galleries.relatedArticle') }}</router-link>
          </template>
        </p>
      </div>
    </div>

    <div v-if="images.length" class="gallery-thumbs">
      <button v-for="(img, i) in images" :key="i" type="button" class="gallery-thumb" @click="openAt(i)">
        <img :src="img.thumbUrl || img.url" alt="" loading="lazy" />
      </button>
    </div>

    <Teleport to="body">
      <div v-if="lightbox >= 0" class="lightbox" @click.self="close">
        <button class="lb-close" type="button" @click="close">×</button>
        <button class="lb-nav prev" type="button" @click.stop="prev">‹</button>
        <img class="lb-image" :src="images[lightbox] && images[lightbox].url" alt="" />
        <button class="lb-nav next" type="button" @click.stop="next">›</button>
        <div class="lb-count">{{ lightbox + 1 }} / {{ images.length }}</div>
      </div>
    </Teleport>
  </template>
</template>

<style scoped>
.gallery-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
  margin: 8px 0 28px;
}
.gallery-intro { text-align: center; max-width: 720px; }
.gallery-title { font-size: clamp(24px, 3.6vw, 34px); margin: 0 0 10px; }
.gallery-desc { color: var(--fg-soft); margin: 0 0 8px; }
.gallery-tags { display: flex; flex-wrap: wrap; gap: 8px; justify-content: center; margin: 4px 0 10px; }
.gallery-tag {
  font-size: 12px; padding: 3px 12px; border-radius: 999px;
  border: 1px solid var(--border); color: var(--fg-soft); background: var(--card);
}
.gallery-thumbs {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 12px;
}
.gallery-thumb {
  padding: 0;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  overflow: hidden;
  background: var(--card);
  cursor: zoom-in;
  aspect-ratio: 1 / 1;
  transition: transform 0.18s ease, box-shadow 0.18s ease;
}
.gallery-thumb:hover { transform: translateY(-3px); box-shadow: var(--shadow-hover); }
/* 非等比例图片居中裁切,不变形 */
.gallery-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }

.lightbox {
  position: fixed;
  inset: 0;
  z-index: 2000;
  background: rgba(6, 8, 12, 0.92);
  display: flex;
  align-items: center;
  justify-content: center;
}
.lb-image {
  max-width: 92vw;
  max-height: 84vh;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.6);
}
.lb-close {
  position: absolute;
  top: 18px;
  right: 24px;
  font-size: 34px;
  line-height: 1;
  color: #fff;
  background: transparent;
  border: none;
  cursor: pointer;
}
.lb-nav {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 54px;
  height: 54px;
  border-radius: 50%;
  border: none;
  font-size: 34px;
  line-height: 1;
  color: #fff;
  background: rgba(255, 255, 255, 0.14);
  cursor: pointer;
}
.lb-nav:hover { background: rgba(255, 255, 255, 0.26); }
.lb-nav.prev { left: 20px; }
.lb-nav.next { right: 20px; }
.lb-count {
  position: absolute;
  bottom: 22px;
  left: 50%;
  transform: translateX(-50%);
  color: rgba(255, 255, 255, 0.85);
  font-size: 13px;
}
@media (max-width: 560px) {
  .lb-nav { width: 42px; height: 42px; font-size: 26px; }
  .lb-nav.prev { left: 8px; }
  .lb-nav.next { right: 8px; }
}
</style>
