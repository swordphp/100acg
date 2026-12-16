<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import SiteHeader from '@/components/SiteHeader.vue'
import SiteFooter from '@/components/SiteFooter.vue'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const { t } = useI18n()
const auth = useAuthStore()
const token = String(route.query.token || '')
const state = ref(token ? 'loading' : 'invalid')
const err = ref('')

onMounted(async () => {
  if (!token) return
  try {
    await api.joinVerify(token)
    await auth.fetchMe()
    state.value = 'done'
  } catch (e) {
    err.value = e.message || t('joinVerify.failed')
    state.value = 'failed'
  }
})
</script>

<template>
  <div class="reader-layout">
    <SiteHeader />
    <main class="main">
      <div class="auth-wrap">
        <div class="auth-card">
          <h1 class="auth-title">{{ $t('joinVerify.title') }}</h1>

          <template v-if="state === 'loading'">
            <p class="auth-sub">{{ $t('joinVerify.verifying') }}</p>
          </template>

          <template v-else-if="state === 'done'">
            <p class="auth-sub">{{ $t('joinVerify.done') }}</p>
            <p class="auth-alt"><router-link to="/member">{{ $t('joinVerify.goMember') }}</router-link></p>
          </template>

          <template v-else-if="state === 'invalid'">
            <p class="auth-sub">{{ $t('joinVerify.invalid') }}</p>
            <p class="auth-alt"><router-link to="/members">{{ $t('joinVerify.goMembers') }}</router-link></p>
          </template>

          <template v-else>
            <p class="auth-sub">{{ err || $t('joinVerify.failed') }}</p>
            <p class="auth-alt"><router-link to="/members">{{ $t('joinVerify.goMembers') }}</router-link></p>
          </template>
        </div>
      </div>
    </main>
    <SiteFooter />
  </div>
</template>
