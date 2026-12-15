<script setup>
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import SiteHeader from '@/components/SiteHeader.vue'
import SiteFooter from '@/components/SiteFooter.vue'
import api from '@/api'

const { t } = useI18n()
const f = reactive({ email: '' })
const loading = ref(false)
const err = ref('')
const sent = ref(false)

async function submit() {
  err.value = ''
  if (!f.email) {
    err.value = t('auth.forgot.needEmail')
    return
  }
  loading.value = true
  try {
    await api.authForgotPassword(f.email.trim())
    sent.value = true
  } catch (e) {
    err.value = e.message || t('auth.forgot.needEmail')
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
          <h1 class="auth-title">{{ $t('auth.forgot.title') }}</h1>
          <p class="auth-sub">{{ $t('auth.forgot.sub') }}</p>

          <template v-if="sent">
            <p class="auth-sub" style="margin-top: 8px">{{ $t('auth.forgot.sent') }}</p>
            <p class="auth-alt"><router-link to="/login">{{ $t('auth.forgot.back') }}</router-link></p>
          </template>

          <form v-else @submit.prevent="submit">
            <div class="field">
              <label>{{ $t('auth.forgot.email') }}</label>
              <input v-model="f.email" class="input" type="email" placeholder="you@example.com" autocomplete="email" />
            </div>
            <p v-if="err" class="muted" style="color: #ff5c7a">{{ err }}</p>
            <button class="btn primary" style="width: 100%" :disabled="loading" type="submit">
              {{ loading ? $t('auth.forgot.submitting') : $t('auth.forgot.submit') }}
            </button>
            <p class="auth-alt"><router-link to="/login">{{ $t('auth.forgot.back') }}</router-link></p>
          </form>
        </div>
      </div>
    </main>
    <SiteFooter />
  </div>
</template>
