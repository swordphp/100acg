<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import LangSwitch from '@/components/LangSwitch.vue'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import logoUrl from '@/assets/logo.png'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const auth = useAuthStore()
const site = useSiteStore()

const f = reactive({ email: '', password: '' })
const loading = ref(false)
const err = ref('')

onMounted(() => site.load())

async function submit() {
  err.value = ''
  if (!f.email || !f.password) {
    err.value = t('auth.login.needInput')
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
    err.value = e.message || t('auth.login.failed')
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
          <h1 class="auth-title">{{ $t('auth.login.title') }}</h1>
          <p class="auth-sub">{{ $t('auth.login.sub') }}</p>
          <form @submit.prevent="submit">
            <div class="field">
              <label>{{ $t('auth.login.email') }}</label>
              <input v-model="f.email" class="input" type="email" placeholder="you@example.com" />
            </div>
            <div class="field">
              <label>{{ $t('auth.login.password') }}</label>
              <input v-model="f.password" class="input" type="password" :placeholder="$t('auth.login.password')" @keyup.enter="submit" />
            </div>
            <p v-if="err" class="muted" style="color:#ff5c7a">{{ err }}</p>
            <button class="btn primary" style="width:100%" :disabled="loading" type="submit">
              {{ loading ? $t('auth.login.submitting') : $t('auth.login.submit') }}
            </button>
          </form>
          <p class="auth-alt">{{ $t('auth.login.noAccount') }}<router-link to="/register">{{ $t('auth.login.register') }}</router-link></p>
        </div>
      </div>
    </main>
  </div>
</template>
