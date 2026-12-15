<script setup>
import { computed } from 'vue'

const props = defineProps({
  gallery: { type: Object, required: true },
  to: { type: [String, Object], default: null },
  subtitle: { type: String, default: '' },
})

const allImages = computed(() => props.gallery.images || [])
const shown = computed(() => allImages.value.slice(0, 6))

// 不同图片数量使用不同的扇形排布;数量超过 6 张时只展示前 6 张,总数显示在底部
const presets = {
  1: { tx: [0], rot: [0] },
  2: { tx: [-42, 42], rot: [-8, 8] },
  3: { tx: [-70, 0, 70], rot: [-12, 0, 12] },
  4: { tx: [-105, -35, 35, 105], rot: [-18, -6, 6, 18] },
  5: { tx: [-125, -62, 0, 62, 125], rot: [-22, -11, 0, 11, 22] },
  6: { tx: [-142, -85, -28, 28, 85, 142], rot: [-28, -17, -6, 6, 17, 28] },
}

const layout = computed(() => {
  const n = shown.value.length
  const p = presets[n] || presets[6]
  return p.tx.map((x, i) => ({
    tx: Math.round(x * 0.88),
    rot: Math.round(p.rot[i] * 0.86 * 10) / 10,
    hx: x,
    hrot: p.rot[i],
  }))
})

const items = computed(() =>
  shown.value.map((img, i) => ({
    url: typeof img === 'string' ? img : img.thumbUrl || img.url,
    style: {
      '--tx': layout.value[i].tx,
      '--rot': layout.value[i].rot,
      '--hx': layout.value[i].hx,
      '--hrot': layout.value[i].hrot,
      zIndex: i + 1,
    },
  }))
)

const target = computed(() => props.to || `/gallery/${props.gallery.id}`)
</script>

<template>
  <router-link class="gallery-fan-card" :to="target">
    <span class="fan-stage">
      <span v-for="(it, i) in items" :key="i" class="fan-item" :style="it.style">
        <img :src="it.url" alt="" loading="lazy" />
      </span>
    </span>
    <span class="album-footer">
      <span class="album-foot-text">
        <span class="album-title">{{ gallery.title }}</span>
        <span v-if="subtitle" class="album-sub">{{ subtitle }}</span>
      </span>
      <span class="album-count">{{ $t('reader.galleries.count', { n: allImages.length }) }}</span>
    </span>
  </router-link>
</template>

<style scoped>
.gallery-fan-card {
  --fan-scale: 1;
  position: relative;
  display: block;
  width: 100%;
  max-width: 540px;
  margin: 0 auto;
  height: 320px;
  background: radial-gradient(circle at 50% 35%, #2b303b 0%, #171a21 100%);
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 20px 44px rgba(0, 0, 0, 0.24);
  cursor: pointer;
  color: #fff;
  text-decoration: none;
}

.fan-stage {
  position: absolute;
  inset: 0;
}

.fan-item {
  position: absolute;
  left: 50%;
  bottom: calc(28px * var(--fan-scale));
  width: calc(154px * var(--fan-scale));
  height: calc(220px * var(--fan-scale));
  margin-left: calc(-77px * var(--fan-scale));
  border-radius: 12px;
  overflow: hidden;
  border: 2.5px solid rgba(255, 255, 255, 0.92);
  box-shadow: -4px 6px 16px rgba(0, 0, 0, 0.36);
  transform-origin: 50% 100%;
  transform: translateX(calc(var(--tx) * var(--fan-scale) * 1px)) rotate(calc(var(--rot) * 1deg));
  transition: transform 0.35s cubic-bezier(0.22, 1, 0.36, 1),
    bottom 0.35s cubic-bezier(0.22, 1, 0.36, 1),
    box-shadow 0.35s ease;
  background-color: #333;
}

/* 非等比例图片统一裁切填充,不变形 */
.fan-item img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.gallery-fan-card:hover .fan-item {
  bottom: calc(46px * var(--fan-scale));
  transform: translateX(calc(var(--hx) * var(--fan-scale) * 1px)) rotate(calc(var(--hrot) * 1deg));
}

.gallery-fan-card .fan-item:hover {
  z-index: 20 !important;
  transform: translateX(calc(var(--hx) * var(--fan-scale) * 1px)) translateY(-16px) scale(1.08) rotate(0deg);
  box-shadow: 0 16px 32px rgba(0, 0, 0, 0.55);
  border-color: #ffffff;
}

.album-footer {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 30;
  height: 50px;
  padding: 0 22px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: rgba(18, 20, 26, 0.68);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-top: 1px solid rgba(255, 255, 255, 0.14);
  color: #ffffff;
  opacity: 0;
  transform: translateY(100%);
  pointer-events: none;
  transition: opacity 0.3s ease, transform 0.35s cubic-bezier(0.22, 1, 0.36, 1);
}

.gallery-fan-card:hover .album-footer,
.gallery-fan-card:focus-visible .album-footer {
  opacity: 1;
  transform: translateY(0);
  pointer-events: auto;
}

.album-title {
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.5px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.album-foot-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.album-sub {
  font-size: 11px;
  color: rgba(255, 255, 255, 0.72);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 1px;
}

.album-count {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.85);
  background: rgba(255, 255, 255, 0.14);
  padding: 3px 10px;
  border-radius: 999px;
  flex-shrink: 0;
  margin-left: 12px;
}

@media (max-width: 560px) {
  .gallery-fan-card { --fan-scale: 0.72; height: 250px; border-radius: 14px; }
  .album-footer { height: 44px; padding: 0 14px; }
  .album-title { font-size: 13px; }
}

/* 触屏设备没有 hover:始终显示底部标题 */
@media (hover: none) {
  .album-footer { opacity: 1; transform: translateY(0); pointer-events: auto; }
}
</style>
