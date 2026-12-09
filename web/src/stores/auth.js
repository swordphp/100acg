import { defineStore } from 'pinia'
import { ref } from 'vue'
import api from '@/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)       // { accountEmail, nickName, headImageUri, role }
  const checked = ref(false)   // 是否已向后端确认过登录态

  async function fetchMe() {
    try {
      const data = await api.authMe()
      user.value = data && data.user && data.user.accountEmail ? data.user : null
    } catch (e) {
      user.value = null
    } finally {
      checked.value = true
    }
    return user.value
  }

  async function login(email, password) {
    const data = await api.authLogin(email, password)
    user.value = data
    checked.value = true
    return data
  }

  async function logout() {
    try { await api.authLogout() } catch (e) { /* ignore */ }
    user.value = null
  }

  const isLoggedIn = () => !!(user.value && user.value.accountEmail)
  const isAdmin = () => !!(user.value && user.value.role === 'admin')

  return { user, checked, fetchMe, login, logout, isLoggedIn, isAdmin }
})
