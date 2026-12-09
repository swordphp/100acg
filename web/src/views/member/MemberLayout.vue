<script setup>
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import LangSwitch from '@/components/LangSwitch.vue'
import ThemeSwitch from '@/components/ThemeSwitch.vue'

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
        <router-link class="brand" to="/">{{ site.sitename }}</router-link>
        <nav class="site-nav">
          <router-link to="/">首页</router-link>
          <router-link to="/member">我的空间</router-link>
          <router-link to="/member/new">写文章</router-link>
        </nav>
        <div class="nav-right">
          <ThemeSwitch />
          <LangSwitch />
          <button class="btn small ghost" @click="onLogout">退出</button>
        </div>
      </div>
    </header>

    <main class="main">
      <div class="container"><router-view /></div>
    </main>

    <footer class="site-footer">会员中心 · {{ site.sitename }}</footer>
  </div>
</template>
