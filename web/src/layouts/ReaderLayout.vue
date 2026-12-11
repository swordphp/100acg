<script setup>
import { onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useSiteStore } from '@/stores/site'
import { useAuthStore } from '@/stores/auth'
import LangSwitch from '@/components/LangSwitch.vue'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import logoUrl from '@/assets/logo.png'

const site = useSiteStore()
const auth = useAuthStore()
const router = useRouter()

onMounted(async () => {
  site.load()
  if (!auth.checked) await auth.fetchMe()
})

const githubUrl = computed(() => {
  const v = (site.github || '').trim()
  if (!v) return ''
  return /^https?:\/\//i.test(v) ? v : `https://github.com/${v.replace(/^@/, '')}`
})

async function onLogout() {
  await auth.logout()
  router.push({ name: 'home' })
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
          <router-link to="/activities">{{ $t('nav.activities') }}</router-link>
          <router-link to="/galleries">{{ $t('memberGallery.title') }}</router-link>
          <router-link to="/albums">{{ $t('nav.albums') }}</router-link>
          <router-link to="/members">{{ $t('nav.members') }}</router-link>
          <router-link to="/about">{{ $t('nav.about') }}</router-link>
          <a v-if="githubUrl" :href="githubUrl" target="_blank" rel="noopener">GitHub</a>
        </nav>
        <div class="nav-right">
          <ThemeSwitch />
          <LangSwitch />
          <template v-if="auth.isLoggedIn()">
            <router-link v-if="auth.isAdmin()" to="/admin" class="nav-plain">{{ $t('nav.admin') }}</router-link>
            <router-link to="/member" class="nav-plain">{{ auth.user && auth.user.nickName || $t('nav.mySpace') }}</router-link>
            <button class="btn small ghost" @click="onLogout">{{ $t('nav.logout') }}</button>
          </template>
          <template v-else>
            <router-link to="/login" class="nav-plain">{{ $t('nav.login') }}</router-link>
            <router-link to="/register" class="btn small primary">{{ $t('nav.join') }}</router-link>
          </template>
        </div>
      </div>
    </header>

    <main class="main">
      <div class="container"><router-view /></div>
    </main>

    <footer class="site-footer">
      {{ site.sitename }} · {{ $t('reader.club') }} · <a href="/api/rss">RSS</a>
    </footer>
  </div>
</template>

<style scoped>
.nav-plain { color: var(--fg-soft); font-weight: 600; font-size: 14px; }
.nav-plain:hover { color: var(--accent); text-decoration: none; }
</style>
