<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { getActiveFestival } from '@/utils/festival'

defineProps({ compact: Boolean })

const activeFestival = ref(null)

function syncFromEnv() {
  const rootFestival = document.documentElement.getAttribute('data-festival')
  if (!rootFestival) {
    // 若用户已关闭节日装饰，保持原样
    const f = getActiveFestival(new Date(), window.location.search)
    if (f) {
      try {
        const override = new URLSearchParams(window.location.search).get('festival')
        const y = new Date().getFullYear()
        const isClosed = !override && localStorage.getItem(`100acg_festival_closed_${y}_${f.id}`) === '1'
        activeFestival.value = isClosed ? null : f
      } catch (e) {
        activeFestival.value = f
      }
    } else {
      activeFestival.value = null
    }
    return
  }
  activeFestival.value = getActiveFestival(new Date(), window.location.search)
}

function onToggle(ev) {
  activeFestival.value = (ev && ev.detail && ev.detail.festival) || null
}

// 沿着浪尖均匀分布的漂浮节日小道具（双倍复制实现无缝漂流）
const floats = computed(() => {
  if (!activeFestival.value || !activeFestival.value.waveFloats) return []
  const items = activeFestival.value.waveFloats
  return [...items, ...items].map((char, idx) => ({
    key: idx,
    char,
    style: {
      animationDelay: `${(idx * 0.45).toFixed(2)}s`,
    },
  }))
})

onMounted(() => {
  syncFromEnv()
  window.addEventListener('100acg:festival-toggle', onToggle)
})

onBeforeUnmount(() => {
  window.removeEventListener('100acg:festival-toggle', onToggle)
})
</script>

<template>
  <div
    class="wave-divider"
    :class="{ compact, 'has-festival': !!activeFestival }"
    aria-hidden="true"
  >
    <!-- 浪尖漂浮节日小道具 -->
    <div v-if="activeFestival && floats.length" class="wave-floats-track">
      <span v-for="item in floats" :key="item.key" class="wave-float" :style="item.style">
        {{ item.char }}
      </span>
    </div>

    <!-- 第一层波浪 -->
    <div class="wave-layer wave-layer-1">
      <div class="wave-track">
        <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
          <path d="M0,55 Q104,135 207.9,55 Q319.7,-31 431.5,55 Q509.5,115 587.4,55 Q657.6,1 727.8,55 Q824,129 920.2,55 Q1016.3,-19 1112.5,55 Q1172.3,101 1232.1,55 Q1336,-25 1440,55 L1440,110 L0,110 Z" fill="currentColor" />
        </svg>
        <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
          <path d="M0,55 Q104,135 207.9,55 Q319.7,-31 431.5,55 Q509.5,115 587.4,55 Q657.6,1 727.8,55 Q824,129 920.2,55 Q1016.3,-19 1112.5,55 Q1172.3,101 1232.1,55 Q1336,-25 1440,55 L1440,110 L0,110 Z" fill="currentColor" />
        </svg>
      </div>
    </div>

    <!-- 第二层波浪 -->
    <div class="wave-layer wave-layer-2">
      <div class="wave-track reverse">
        <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
          <path d="M0,55 Q120,100 240,55 T480,55 T720,55 T960,55 T1200,55 T1440,55 L1440,110 L0,110 Z" fill="currentColor" />
        </svg>
        <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
          <path d="M0,55 Q120,100 240,55 T480,55 T720,55 T960,55 T1200,55 T1440,55 L1440,110 L0,110 Z" fill="currentColor" />
        </svg>
      </div>
    </div>
  </div>
</template>

<style scoped>
.wave-divider {
  color: var(--border-strong);
  line-height: 0;
  margin: 18px 0 26px;
  opacity: .75;
  overflow: hidden;
  position: relative;
  height: 58px;
}
.wave-divider.has-festival {
  opacity: .92;
  height: 68px;
}
.wave-divider.compact { margin-top: 0; }
.wave-layer { position: absolute; inset: 0; overflow: hidden; }
.wave-divider.has-festival .wave-layer-1 {
  color: var(--festival-wave-1, var(--border-strong));
}
.wave-divider.has-festival .wave-layer-2 {
  color: var(--festival-wave-2, var(--border-strong));
}

.wave-track {
  display: flex;
  width: 200%;
  height: 100%;
  animation: wave-drift 11s linear infinite;
  will-change: transform;
}
.wave-track.reverse { animation-duration: 17s; animation-direction: reverse; }
.wave-track svg { width: 50%; height: 100%; flex: 0 0 50%; display: block; }

.wave-floats-track {
  position: absolute;
  top: 2px;
  left: 0;
  width: 200%;
  display: flex;
  justify-content: space-around;
  align-items: center;
  z-index: 2;
  pointer-events: none;
  animation: wave-drift 20s linear infinite;
  will-change: transform;
}
.wave-float {
  font-size: 20px;
  line-height: 1;
  filter: drop-shadow(0 3px 6px rgba(0, 0, 0, .18));
  animation: wave-bob 2.6s ease-in-out infinite;
}

@keyframes wave-drift {
  from { transform: translate3d(0, 0, 0); }
  to { transform: translate3d(-50%, 0, 0); }
}
@keyframes wave-bob {
  0%, 100% { transform: translateY(0) rotate(-6deg); }
  50% { transform: translateY(10px) rotate(6deg); }
}

@media (max-width: 720px) {
  .wave-divider { height: 46px; }
  .wave-divider.has-festival { height: 54px; }
  .wave-float { font-size: 16px; }
}
@media (prefers-reduced-motion: reduce) {
  .wave-track, .wave-floats-track, .wave-float { animation: none; }
}
</style>
