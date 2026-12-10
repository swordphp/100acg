<template>
  <div class="wave-divider" :class="{ compact }" aria-hidden="true">
    <div class="wave-layer">
      <div class="wave-track">
        <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
          <path d="M0,55 Q104,135 207.9,55 Q319.7,-31 431.5,55 Q509.5,115 587.4,55 Q657.6,1 727.8,55 Q824,129 920.2,55 Q1016.3,-19 1112.5,55 Q1172.3,101 1232.1,55 Q1336,-25 1440,55 L1440,110 L0,110 Z" fill="currentColor" />
        </svg>
        <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
          <path d="M0,55 Q104,135 207.9,55 Q319.7,-31 431.5,55 Q509.5,115 587.4,55 Q657.6,1 727.8,55 Q824,129 920.2,55 Q1016.3,-19 1112.5,55 Q1172.3,101 1232.1,55 Q1336,-25 1440,55 L1440,110 L0,110 Z" fill="currentColor" />
        </svg>
      </div>
    </div>
    <div class="wave-layer">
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

<script setup>
defineProps({ compact: Boolean })
</script>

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
.wave-divider.compact { margin-top: 0; }
.wave-layer { position: absolute; inset: 0; overflow: hidden; }
.wave-track {
  display: flex;
  width: 200%;
  height: 100%;
  animation: wave-drift 11s linear infinite;
  will-change: transform;
}
.wave-track.reverse { animation-duration: 17s; animation-direction: reverse; }
.wave-track svg { width: 50%; height: 100%; flex: 0 0 50%; display: block; }
@keyframes wave-drift {
  from { transform: translate3d(0, 0, 0); }
  to { transform: translate3d(-50%, 0, 0); }
}
@media (max-width: 720px) {
  .wave-divider { height: 46px; }
}
@media (prefers-reduced-motion: reduce) {
  .wave-track { animation: none; }
}
</style>
