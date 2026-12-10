<script setup>
import { reactive, ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import LangSwitch from '@/components/LangSwitch.vue'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import logoUrl from '@/assets/logo.png'

const router = useRouter()
const auth = useAuthStore()
const site = useSiteStore()

const f = reactive({ email: '', code: '', password: '', nickname: '' })
const sending = ref(false)
const loading = ref(false)
const err = ref('')
const countdown = ref(0)
let timer = null

onMounted(() => site.load())
onUnmounted(() => { if (timer) clearInterval(timer) })

function startCountdown() {
  countdown.value = 60
  timer = setInterval(() => {
    countdown.value--
    if (countdown.value <= 0) {
      clearInterval(timer)
      timer = null
    }
  }, 1000)
}

async function sendCode() {
  err.value = ''
  if (!f.email) {
    err.value = '请先填写邮箱'
    return
  }
  sending.value = true
  try {
    await api.authSendCode(f.email)
    startCountdown()
  } catch (e) {
    err.value = e.message || '验证码发送失败'
  } finally {
    sending.value = false
  }
}

async function submit() {
  err.value = ''
  if (!f.email || !f.code || !f.password) {
    err.value = '请填写邮箱、验证角色和密码'
    return
  }
  loading.value = true
  try {
    await api.authRegister({ ...f })
    await auth.fetchMe()
    router.push('/member')
  } catch (e) {
    err.value = e.message || '注册失败'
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
          <h1 class="auth-title">加入社团</h1>
          <p class="auth-sub">邮箱会收到两个动漫角色名,填写正确即可注册</p>
          <form @submit.prevent="submit">
            <div class="field">
              <label>邮箱</label>
              <input v-model="f.email" class="input" type="email" placeholder="you@example.com" />
            </div>
            <div class="field">
              <label>邮箱验证角色</label>
              <div class="row-inline">
                <input v-model="f.code" class="input" placeholder="如:古河渚 康娜" />
                <button type="button" class="btn" :disabled="sending || countdown > 0" @click="sendCode">
                  {{ countdown > 0 ? `${countdown}s` : '发送角色名' }}
                </button>
              </div>
            </div>
            <div class="field">
              <label>密码(至少 6 位)</label>
              <input v-model="f.password" class="input" type="password" placeholder="设置密码" />
            </div>
            <div class="field">
              <label>昵称(可选)</label>
              <input v-model="f.nickname" class="input" placeholder="显示名称" />
            </div>
            <p v-if="err" class="muted" style="color:#ff5c7a">{{ err }}</p>
            <button class="btn primary" style="width:100%" :disabled="loading" type="submit">
              {{ loading ? '注册中…' : '注册并登录' }}
            </button>
          </form>
          <p class="auth-alt">已有账号?<router-link to="/login">去登录</router-link></p>
        </div>
      </div>
    </main>
  </div>
</template>
