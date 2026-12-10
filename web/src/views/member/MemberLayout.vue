<script setup>
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import LangSwitch from '@/components/LangSwitch.vue'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import logoUrl from '@/assets/logo.png'

const auth = useAuthStore()
const site = useSiteStore()
const router = useRouter()

onMounted(async () => {
  site.load()
  if (!auth.checked) await auth.fetchMe()
})

async function onLogout() {
  await auth.logout()
  router.push('/')
}
</script>

<template>
  <div class="reader-layout">
    <header class="site-header">
      <div class="container bar">
        <router-link class="brand" to="/">
          <img class="brand-logo" :src="logoUrl" :alt="site.sitename" />
        </router-link>
        <nav class="site-nav">
          <router-link to="/">{{ $t('nav.home') }}</router-link>
          <router-link to="/member">{{ $t('nav.mySpace') }}</router-link>
          <router-link to="/member/galleries">{{ $t('memberGallery.title') }}</router-link>
          <router-link to="/member/new">{{ $t('memberArea.write') }}</router-link>
        </nav>
        <div class="nav-right">
          <ThemeSwitch />
          <LangSwitch />
          <button class="btn small ghost" @click="onLogout">{{ $t('nav.logout') }}</button>
        </div>
      </div>
    </header>

    <main class="main">
      <div class="container"><router-view /></div>
    </main>

    <footer class="site-footer">{{ $t('memberArea.center') }} · {{ site.sitename }}</footer>
  </div>
</template>
