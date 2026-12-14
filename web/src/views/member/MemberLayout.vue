<script setup>
import SiteHeader from '@/components/SiteHeader.vue'
import SiteFooter from '@/components/SiteFooter.vue'
</script>

<template>
  <div class="reader-layout">
    <SiteHeader />

    <main class="main">
      <div class="container"><router-view /></div>
    </main>

    <SiteFooter />
  </div>
</template>
