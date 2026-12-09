<script setup>
import { ref } from 'vue'
import { getTheme, setTheme } from '@/theme'

const theme = ref(getTheme())
function toggle() {
  theme.value = theme.value === 'neon' ? 'light' : 'neon'
  setTheme(theme.value)
}
</script>

<template>
  <button class="theme-switch" type="button" @click="toggle" :title="theme === 'neon' ? '切换到清爽浅色' : '切换到霓虹深色'">
    <span v-if="theme === 'neon'">🌙</span>
    <span v-else>☀️</span>
  </button>
</template>
