<template>
  <div class="wave-divider" :class="{ compact }" aria-hidden="true">
    <div class="wave-track">
      <svg viewBox="0 0 1440 90" preserveAspectRatio="none">
        <path d="M0,46 C240,86 480,6 720,46 C960,86 1200,6 1440,46 L1440,90 L0,90 Z" fill="currentColor" />
      </svg>
      <svg viewBox="0 0 1440 90" preserveAspectRatio="none">
        <path d="M0,46 C240,86 480,6 720,46 C960,86 1200,6 1440,46 L1440,90 L0,90 Z" fill="currentColor" />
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
.wave-divider.compact { margin-top: 2px; }
.wave-track {
  display: flex;
  width: 200%;
  animation: wave-drift 10s linear infinite;
  will-change: transform;
}
.wave-track svg { width: 50%; height: 44px; flex: 0 0 50%; display: block; }
@keyframes wave-drift {
  from { transform: translate3d(0, 0, 0); }
  to { transform: translate3d(-50%, 0, 0); }
}
@media (prefers-reduced-motion: reduce) {
  .wave-track { animation: none; }
}
</style>
