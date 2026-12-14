import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import i18n from './i18n'
import App from './App.vue'
import { initTheme } from './theme'
import { useAuthStore } from './stores/auth'
import '@/styles/reader.css'

initTheme()

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)
app.use(router)
app.use(i18n)

// 接口返回 401(会话过期 / 未登录)时统一跳到登录页,页面里不再冒 401 错误。
window.addEventListener('app:auth-expired', () => {
  const auth = useAuthStore(pinia)
  auth.user = null
  auth.checked = true
  const current = router.currentRoute.value
  if (current.name === 'login' || current.name === 'admin-login') return
  if (current.path.startsWith('/admin')) {
    router.push({ name: 'admin-login', query: { redirect: current.fullPath } })
  } else {
    router.push({ name: 'login', query: { redirect: current.fullPath } })
  }
})

// Element Plus 只有管理端用得到:进入 /admin 时才加载,
// 读者端首屏因此少下 ~300KB 的 JS + CSS.
router.beforeEach(async (to) => {
  if (to.path.startsWith('/admin')) {
    const { installAdminUi } = await import('./adminUi')
    installAdminUi(app)
  }
})

app.mount('#app')
