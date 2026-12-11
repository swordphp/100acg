import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import i18n from './i18n'
import App from './App.vue'
import { initTheme } from './theme'
import '@/styles/reader.css'

initTheme()

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(i18n)

// Element Plus 只有管理端用得到:进入 /admin 时才加载,
// 读者端首屏因此少下 ~300KB 的 JS + CSS.
router.beforeEach(async (to) => {
  if (to.path.startsWith('/admin')) {
    const { installAdminUi } = await import('./adminUi')
    installAdminUi(app)
  }
})

app.mount('#app')
