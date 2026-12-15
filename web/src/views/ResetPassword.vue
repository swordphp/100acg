<script setup>
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import SiteHeader from '@/components/SiteHeader.vue'
import SiteFooter from '@/components/SiteFooter.vue'
import api from '@/api'

const route = useRoute()
const { t } = useI18n()
const token = String(route.query.token || '')
const f = reactive({ password: '', confirm: '' })
const loading = ref(false)
const err = ref('')
const done = ref(false)
const invalid = ref(!token)

async function submit() {
  err.value = ''
  if (!f.password) {
    err.value = t('auth.reset.needInput')
    return
  }
  if (f.password.length < 6) {
    err.value = t('auth.reset.password')
    return
  }
  if (f.password !== f.confirm) {
    err.value = t('auth.reset.mismatch')
    return
  }
  loading.value = true
  try {
    await api.authResetPassword({ token, password: f.password })
    done.value = true
  } catch (e) {
    err.value = e.message || t('auth.reset.failed')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="reader-layout">
    <SiteHeader />
    <main class="main">
      <div class="auth-wrap">
        <div class="auth-card">
          <h1 class="auth-title">{{ $t('auth.reset.title') }}</h1>

          <template v-if="done">
            <p class="auth-sub">{{ $t('auth.reset.done') }}</p>
            <p class="auth-alt"><router-link to="/login">{{ $t('auth.reset.login') }}</router-link></p>
          </template>

          <template v-else-if="invalid">
            <p class="auth-sub">{{ $t('auth.reset.invalid') }}</p>
            <p class="auth-alt"><router-link to="/forgot-password">{{ $t('auth.forgot.title') }}</router-link></p>
          </template>

          <template v-else>
            <p class="auth-sub">{{ $t('auth.reset.sub') }}</p>
            <form @submit.prevent="submit">
              <div class="field">
                <label>{{ $t('auth.reset.password') }}</label>
                <input v-model="f.password" class="input" type="password" autocomplete="new-password" :placeholder="$t('auth.reset.password')" />
              </div>
              <div class="field">
                <label>{{ $t('auth.reset.confirm') }}</label>
                <input v-model="f.confirm" class="input" type="password" autocomplete="new-password" :placeholder="$t('auth.reset.confirm')" @keyup.enter="submit" />
              </div>
              <p v-if="err" class="muted" style="color: #ff5c7a">{{ err }}</p>
              <button class="btn primary" style="width: 100%" :disabled="loading" type="submit">
                {{ loading ? $t('auth.reset.submitting') : $t('auth.reset.submit') }}
              </button>
              <p class="auth-alt"><router-link to="/forgot-password">{{ $t('auth.forgot.title') }}</router-link></p>
            </form>
          </template>
        </div>
      </div>
    </main>
    <SiteFooter />
  </div>
</template>
