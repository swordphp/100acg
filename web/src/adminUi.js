import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import en from 'element-plus/es/locale/lang/en'

let installed = false

// installAdminUi 在首次进入 /admin 路由前注册 Element Plus.
// 全站全局注册会把它打进读者端首屏(约 300KB gzip),这里改为按需加载.
export function installAdminUi(app) {
  if (installed) return
  installed = true
  app.use(ElementPlus)
}

// elLocale 返回 Element Plus 组件此刻应使用的语言包.
export function elLocale(locale) {
  return locale === 'en' ? en : zhCn
}
