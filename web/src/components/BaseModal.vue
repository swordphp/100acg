<script setup>
defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '' },
  width: { type: String, default: '440px' },
})
defineEmits(['close'])
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="base-modal-mask" @click.self="$emit('close')">
      <div class="base-modal-card" :style="{ maxWidth: width }" role="dialog" aria-modal="true">
        <div class="base-modal-head">
          <h3>{{ title }}</h3>
          <button type="button" class="base-modal-x" @click="$emit('close')">×</button>
        </div>
        <div class="base-modal-body"><slot /></div>
        <div v-if="$slots.actions" class="base-modal-actions"><slot name="actions" /></div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.base-modal-mask {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(0, 0, 0, .58);
  backdrop-filter: blur(3px);
  -webkit-backdrop-filter: blur(3px);
}
.base-modal-card {
  width: 100%;
  max-height: 86vh;
  overflow: auto;
  padding: 20px 22px 22px;
  background: var(--card-solid, var(--card));
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow-hover);
}
.base-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}
.base-modal-head h3 { margin: 0; font-size: 18px; color: var(--fg); }
.base-modal-x {
  border: none;
  background: transparent;
  color: var(--muted);
  font-size: 22px;
  line-height: 1;
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 8px;
}
.base-modal-x:hover { color: var(--fg); background: rgba(130, 130, 200, .14); }
.base-modal-body { color: var(--fg-soft); font-size: 14px; }
.base-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 18px;
}
</style>
