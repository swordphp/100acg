<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import LangSwitch from '@/components/LangSwitch.vue'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import logoUrl from '@/assets/logo.png'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const site = useSiteStore()

const f = reactive({ email: '', password: '' })
const loading = ref(false)
const err = ref('')

onMounted(() => site.load())

async function submit() {
  err.value = ''
  if (!f.email || !f.password) {
    err.value = '请输入邮箱和密码'
    return
  }
  loading.value = true
  try {
    const u = await auth.login(f.email, f.password)
    if (route.query.redirect) {
      router.push(String(route.query.redirect))
    } else if (u && u.role === 'admin') {
      router.push('/admin')
    } else {
      router.push('/member')
    }
  } catch (e) {
    err.value = e.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="reader-layout">
    <header class="site-header">
      <div class="container bar">
        <router-link class="brand" to="/">
          <img class="brand-logo" :src="logoUrl" :alt="site.sitename" />
        </router-link>
        <div class="nav-right">
          <ThemeSwitch />
          <LangSwitch />
        </div>
      </div>
    </header>

    <main class="main">
      <div class="auth-wrap">
        <div class="auth-card">
          <h1 class="auth-title">登录</h1>
          <p class="auth-sub">登录后可发帖投稿与评论</p>
          <form @submit.prevent="submit">
            <div class="field">
              <label>邮箱</label>
              <input v-model="f.email" class="input" type="email" placeholder="you@example.com" />
            </div>
            <div class="field">
              <label>密码</label>
              <input v-model="f.password" class="input" type="password" placeholder="密码" @keyup.enter="submit" />
            </div>
            <p v-if="err" class="muted" style="color:#ff5c7a">{{ err }}</p>
            <button class="btn primary" style="width:100%" :disabled="loading" type="submit">
              {{ loading ? '登录中…' : '登录' }}
            </button>
          </form>
          <p class="auth-alt">还没有账号?<router-link to="/register">立即注册</router-link></p>
        </div>
      </div>
    </main>
  </div>
</template>
