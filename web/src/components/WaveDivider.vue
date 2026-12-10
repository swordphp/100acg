<template>
  <div class="wave-divider" aria-hidden="true">
    <svg viewBox="0 0 1440 90" preserveAspectRatio="none">
      <path d="M0,46 C220,96 420,4 720,38 C1020,72 1240,10 1440,52 L1440,90 L0,90 Z" fill="currentColor" />
    </svg>
  </div>
</template>

<style scoped>
.wave-divider {
  color: var(--border-strong);
  line-height: 0;
  margin: 18px 0 26px;
  opacity: .75;
}
.wave-divider svg { width: 100%; height: 44px; display: block; }
</style>
