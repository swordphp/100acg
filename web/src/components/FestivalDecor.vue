<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { getActiveFestival } from '@/utils/festival'

const festival = ref(null)
const closed = ref(false)
let timer = null

function storageKey(f) {
  const y = new Date().getFullYear()
  return `100acg_festival_closed_${y}_${f.id}`
}

function detect() {
  const f = getActiveFestival(new Date(), window.location.search)
  festival.value = f
  if (f) {
    try {
      const override = new URLSearchParams(window.location.search).get('festival')
      closed.value = override ? false : localStorage.getItem(storageKey(f)) === '1'
    } catch (e) {
      closed.value = false
    }
  } else {
    closed.value = false
  }
}

function closeDecor() {
  closed.value = true
  if (festival.value) {
    try { localStorage.setItem(storageKey(festival.value), '1') } catch (e) { /* ignore */ }
  }
}

function reopenDecor() {
  closed.value = false
  if (festival.value) {
    try { localStorage.removeItem(storageKey(festival.value)) } catch (e) { /* ignore */ }
  }
}

// 主题色微调：通过 CSS 变量给全站叠加轻微节日氛围，并广播给 WaveDivider 等组件
watch([festival, closed], ([f, isClosed]) => {
  const root = document.documentElement
  if (f && !isClosed) {
    root.setAttribute('data-festival', f.id)
    root.style.setProperty('--festival-accent', f.accent)
    root.style.setProperty('--festival-wave-1', f.waveColor || f.accent)
    root.style.setProperty('--festival-wave-2', f.waveColor2 || f.accent)
  } else {
    root.removeAttribute('data-festival')
    root.style.removeProperty('--festival-accent')
    root.style.removeProperty('--festival-wave-1')
    root.style.removeProperty('--festival-wave-2')
  }
  window.dispatchEvent(new CustomEvent('100acg:festival-toggle', {
    detail: { festival: f && !isClosed ? f : null },
  }))
}, { immediate: true })

// 生成稳定且分布均匀的粒子列表
const particles = computed(() => {
  if (!festival.value) return []
  const chars = festival.value.particles
  const n = festival.value.particleCount || 18
  return Array.from({ length: n }, (_, i) => {
    const left = ((i * 53 + 17) % 96) + 2
    const delay = ((i * 1.37) % 10).toFixed(2)
    const duration = (8 + ((i * 2.13) % 7)).toFixed(2)
    const size = 14 + ((i * 5) % 14)
    const opacity = (0.45 + ((i * 11) % 40) / 100).toFixed(2)
    return {
      key: i,
      char: chars[i % chars.length],
      style: {
        left: `${left}%`,
        fontSize: `${size}px`,
        animationDelay: `${delay}s`,
        animationDuration: `${duration}s`,
        opacity,
      },
    }
  })
})

onMounted(() => {
  detect()
  // 每 5 分钟重新检测一次跨天切换
  timer = setInterval(detect, 5 * 60 * 1000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <template v-if="festival">
    <!-- 激活态：顶部横幅 + 角落挂件 + 粒子飘落 -->
    <template v-if="!closed">
      <div class="festival-banner" :style="{ background: festival.bannerBg }">
        <span class="festival-banner-text">{{ festival.bannerText }}</span>
        <button class="festival-close" type="button" title="关闭节日装饰" @click="closeDecor">关闭装饰 ×</button>
      </div>

      <div class="festival-corner is-left" aria-hidden="true">{{ festival.cornerLeft }}</div>
      <div class="festival-corner is-right" aria-hidden="true">{{ festival.cornerRight }}</div>

      <div class="festival-particles" aria-hidden="true">
        <span v-for="p in particles" :key="p.key" class="festival-particle" :style="p.style">
          {{ p.char }}
        </span>
      </div>
    </template>

    <!-- 关闭后：右下角极小徽章，可随时重新开启 -->
    <button
      v-else
      class="festival-reopen"
      type="button"
      :title="`重新开启${festival.name}装饰`"
      @click="reopenDecor"
    >
      {{ festival.cornerLeft }} {{ festival.badge }}
    </button>
  </template>
</template>

<style scoped>
.festival-banner {
  position: relative;
  z-index: 1200;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 7px 16px;
  color: #fff;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.3px;
  text-shadow: 0 1px 2px rgba(0, 0, 0, .2);
  box-shadow: 0 2px 10px rgba(0, 0, 0, .12);
  flex-wrap: wrap;
}
.festival-banner-text {
  text-align: center;
}
.festival-close {
  border: 1px solid rgba(255, 255, 255, .45);
  background: rgba(255, 255, 255, .18);
  color: #fff;
  font-size: 12px;
  padding: 2px 10px;
  border-radius: 999px;
  cursor: pointer;
  transition: background .2s;
  backdrop-filter: blur(4px);
}
.festival-close:hover {
  background: rgba(255, 255, 255, .32);
}

.festival-corner {
  position: fixed;
  top: 40px;
  z-index: 1100;
  font-size: 30px;
  line-height: 1;
  pointer-events: none;
  filter: drop-shadow(0 4px 8px rgba(0, 0, 0, .18));
  animation: festival-sway 3.6s ease-in-out infinite;
}
.festival-corner.is-left { left: 10px; transform-origin: top center; }
.festival-corner.is-right { right: 10px; transform-origin: top center; animation-delay: 0.9s; }

.festival-particles {
  position: fixed;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  z-index: 1050;
}
.festival-particle {
  position: absolute;
  top: -36px;
  user-select: none;
  animation-name: festival-fall;
  animation-timing-function: linear;
  animation-iteration-count: infinite;
  will-change: transform;
}

.festival-reopen {
  position: fixed;
  right: 14px;
  bottom: 14px;
  z-index: 1200;
  border: 1px solid rgba(139, 92, 246, .28);
  background: rgba(255, 255, 255, .86);
  color: #4c1d95;
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 999px;
  cursor: pointer;
  box-shadow: 0 4px 14px rgba(109, 40, 217, .14);
  backdrop-filter: blur(8px);
  opacity: 0.72;
  transition: opacity .2s, transform .2s;
}
.festival-reopen:hover {
  opacity: 1;
  transform: translateY(-1px);
}

@keyframes festival-fall {
  0% {
    transform: translate3d(0, -10px, 0) rotate(0deg);
  }
  50% {
    transform: translate3d(20px, 52vh, 0) rotate(180deg);
  }
  100% {
    transform: translate3d(-12px, 110vh, 0) rotate(360deg);
  }
}

@keyframes festival-sway {
  0%, 100% { transform: rotate(-6deg); }
  50% { transform: rotate(6deg); }
}

@media (max-width: 640px) {
  .festival-banner { font-size: 12px; padding: 6px 10px; }
  .festival-corner { font-size: 22px; top: 36px; }
}
</style>
