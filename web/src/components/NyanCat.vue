<script setup>
import cat from '@/assets/rainbow-cat.png'
</script>

<template>
  <div class="nyan-sky" aria-hidden="true">
    <div class="nyan-runner">
      <img
        v-for="n in 6"
        :key="n"
        class="nyan-ghost"
        :src="cat"
        :style="{ '--n': n, opacity: 0.30 / n }"
        alt=""
      />
      <img class="nyan-cat" :src="cat" alt="" />
    </div>
  </div>
</template>

<style scoped>
.nyan-sky {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  z-index: 0;
}
.nyan-runner {
  position: absolute;
  top: 0;
  left: 0;
  width: 56px;
  height: 56px;
  animation: nyan-run 17s linear infinite;
  will-change: transform;
}
.nyan-cat,
.nyan-ghost {
  position: absolute;
  top: 0;
  left: 0;
  width: 56px;
  height: 56px;
  image-rendering: pixelated;
  user-select: none;
}
.nyan-cat {
  animation: nyan-bob 1.15s ease-in-out infinite;
  filter: drop-shadow(0 8px 18px rgba(255, 46, 136, .38));
  opacity: .95;
}
.nyan-ghost {
  transform: translateX(calc(var(--n) * -16px)) scale(calc(1 - var(--n) * .05));
  filter: blur(calc(var(--n) * .5px)) saturate(1.2);
}
@keyframes nyan-run {
  from { transform: translateX(-14vw); }
  to { transform: translateX(112vw); }
}
@keyframes nyan-bob {
  0%, 100% { transform: translateY(0) rotate(-2deg); }
  50% { transform: translateY(-7px) rotate(2.5deg); }
}
@media (max-width: 640px) {
  .nyan-runner, .nyan-cat, .nyan-ghost { width: 44px; height: 44px; }
  .nyan-ghost { transform: translateX(calc(var(--n) * -11px)) scale(calc(1 - var(--n) * .05)); }
}
@media (prefers-reduced-motion: reduce) {
  .nyan-runner, .nyan-cat { animation: none; }
  .nyan-runner { left: 50%; transform: translateX(-50%); }
}
</style>
