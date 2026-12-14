<script setup>
import { onMounted } from 'vue'
import { useSiteStore } from '@/stores/site'

const site = useSiteStore()

onMounted(() => site.load())
</script>

<template>
  <footer class="site-footer">
    {{ site.sitename }} · {{ $t('reader.club') }} · <a href="/api/rss">RSS</a>
  </footer>
</template>
