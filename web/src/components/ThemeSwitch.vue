<script setup>
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getTheme, setTheme } from '@/theme'

const { t } = useI18n()
const theme = ref(getTheme())
function toggle() {
  theme.value = theme.value === 'neon' ? 'light' : 'neon'
  setTheme(theme.value)
}
</script>

<template>
  <button class="theme-switch" type="button" @click="toggle" :title="theme === 'neon' ? t('theme.toLight') : t('theme.toDark')">
    <span v-if="theme === 'neon'">🌙</span>
    <span v-else>☀️</span>
  </button>
</template>
