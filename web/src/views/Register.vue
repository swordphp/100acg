<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import LangSwitch from '@/components/LangSwitch.vue'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import logoUrl from '@/assets/logo.png'

const router = useRouter()
const { t } = useI18n()
const auth = useAuthStore()
const site = useSiteStore()

const f = reactive({ email: '', inviteCode: '', password: '', nickname: '' })
const loading = ref(false)
const err = ref('')

onMounted(() => site.load())

async function submit() {
  err.value = ''
  if (!f.email || !f.inviteCode || !f.password) {
    err.value = t('auth.register.needInput')
    return
  }
  loading.value = true
  try {
    await api.authRegister({ ...f })
    await auth.fetchMe()
    router.push('/member')
  } catch (e) {
    err.value = e.message || t('auth.register.failed')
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
          <h1 class="auth-title">{{ $t('auth.register.title') }}</h1>
          <p class="auth-sub">{{ $t('auth.register.sub') }}</p>
          <form @submit.prevent="submit">
            <div class="field">
              <label>{{ $t('auth.register.email') }}</label>
              <input v-model="f.email" class="input" type="email" placeholder="you@example.com" />
            </div>
            <div class="field">
              <label>{{ $t('auth.register.invite') }}</label>
              <input v-model="f.inviteCode" class="input" :placeholder="$t('auth.register.invitePh')" autocapitalize="characters" />
            </div>
            <div class="field">
              <label>{{ $t('auth.register.password') }}</label>
              <input v-model="f.password" class="input" type="password" :placeholder="$t('auth.register.passwordPh')" />
            </div>
            <div class="field">
              <label>{{ $t('auth.register.nickname') }}</label>
              <input v-model="f.nickname" class="input" :placeholder="$t('auth.register.nicknamePh')" />
            </div>
            <p v-if="err" class="muted" style="color:#ff5c7a">{{ err }}</p>
            <button class="btn primary" style="width:100%" :disabled="loading" type="submit">
              {{ loading ? $t('auth.register.submitting') : $t('auth.register.submit') }}
            </button>
          </form>
          <p class="auth-alt">{{ $t('auth.register.hasAccount') }}<router-link to="/login">{{ $t('auth.register.login') }}</router-link></p>
        </div>
      </div>
    </main>
  </div>
</template>
