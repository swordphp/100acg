<template>
  <div class="wave-divider" :class="{ compact }" aria-hidden="true">
    <div class="wave-track">
      <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
        <path d="M0,55 Q180,145 360,55 T720,55 T1080,55 T1440,55 L1440,110 L0,110 Z" fill="currentColor" />
      </svg>
      <svg viewBox="0 0 1440 110" preserveAspectRatio="none">
        <path d="M0,55 Q180,145 360,55 T720,55 T1080,55 T1440,55 L1440,110 L0,110 Z" fill="currentColor" />
      </svg>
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
}
.wave-divider.compact { margin-top: 0; }
.wave-track {
  display: flex;
  width: 200%;
  animation: wave-drift 10s linear infinite;
  will-change: transform;
}
.wave-track svg { width: 50%; height: 58px; flex: 0 0 50%; display: block; }
@media (max-width: 720px) {
  .wave-track svg { height: 46px; }
}
@keyframes wave-drift {
  from { transform: translate3d(0, 0, 0); }
  to { transform: translate3d(-50%, 0, 0); }
}
@media (prefers-reduced-motion: reduce) {
  .wave-track { animation: none; }
}
</style>
