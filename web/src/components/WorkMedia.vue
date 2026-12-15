<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  work: { type: Object, required: true },
})
const lightbox = ref('')
const images = computed(() => (props.work && props.work.images) || [])
</script>

<template>
  <div class="work-media">
    <audio v-if="work.type === 'audio'" class="work-audio" controls preload="metadata" :src="work.audioUrl" />

    <template v-else-if="work.type === 'video'">
      <video
        v-if="work.videoPlatform === 'file'"
        class="work-video"
        controls
        preload="metadata"
        :src="work.videoEmbed || work.videoUrl"
      />
      <div v-else class="video-frame">
        <iframe
          :src="work.videoEmbed"
          allow="autoplay; fullscreen; picture-in-picture"
          allowfullscreen
          frameborder="0"
          scrolling="no"
          title="video"
        />
      </div>
    </template>

    <template v-else>
      <div class="image-grid">
        <button v-for="(u, i) in images" :key="u + i" type="button" class="image-cell" @click="lightbox = u">
          <img :src="u" alt="" loading="lazy" />
        </button>
      </div>
    </template>

    <div v-if="lightbox" class="lightbox" @click="lightbox = ''">
      <img :src="lightbox" alt="" />
    </div>
  </div>
</template>

<style scoped>
.work-media { width: 100%; }
.work-audio { width: 100%; }
.video-frame { position: relative; width: 100%; aspect-ratio: 16 / 9; background: #000; border-radius: 10px; overflow: hidden; }
.video-frame iframe { position: absolute; inset: 0; width: 100%; height: 100%; border: 0; }
.work-video { width: 100%; border-radius: 10px; background: #000; }
.image-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: 10px; }
.image-cell { padding: 0; border: 0; background: none; cursor: zoom-in; border-radius: 10px; overflow: hidden; aspect-ratio: 1 / 1; }
.image-cell img { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform .2s; }
.image-cell:hover img { transform: scale(1.03); }
.lightbox {
  position: fixed; inset: 0; z-index: 2000; background: rgba(0, 0, 0, .82);
  display: flex; align-items: center; justify-content: center; padding: 4vh 4vw; cursor: zoom-out;
}
.lightbox img { max-width: 100%; max-height: 100%; object-fit: contain; }
</style>
