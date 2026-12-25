<script setup>
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import LangSwitch from '@/components/LangSwitch.vue'
import { elLocale } from '@/adminUi'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const { t, locale } = useI18n()

const elLocaleValue = computed(() => elLocale(locale.value))
const activeMenu = computed(() => route.path)
const nickName = computed(() => (auth.user && auth.user.nickName) || t('admin.menu.dashboard'))

const menuItems = [
  { index: '/admin', icon: '🏠', label: 'admin.menu.dashboard' },
  { index: '/admin/articles', icon: '📝', label: 'admin.menu.articles' },
  { index: '/admin/notices', icon: '📢', label: 'admin.menu.notices' },
  { index: '/admin/works', icon: '🎨', label: 'admin.menu.works' },
  { index: '/admin/galleries', icon: '🖼️', label: 'admin.menu.galleries' },
  { index: '/admin/albums', icon: '📚', label: 'admin.menu.albums' },
  { index: '/admin/tags', icon: '🏷️', label: 'admin.menu.tags' },
  { index: '/admin/activities', icon: '🎪', label: 'admin.menu.activities' },
  { index: '/admin/users', icon: '👥', label: 'admin.menu.users' },
  { index: '/admin/settings', icon: '⚙️', label: 'admin.menu.settings' },
]

async function onLogout() {
  await auth.logout()
  ElMessage.success(t('admin.loggedOut'))
  router.push({ name: 'admin-login' })
}
</script>

<template>
  <el-config-provider :locale="elLocaleValue">
    <el-container class="admin-root">
      <el-aside width="224px" class="admin-aside">
        <div class="brand" @click="router.push('/admin')">
          <span class="brand-badge">🌸</span>
          <div class="brand-text">
            <div class="brand-name">100ACG</div>
            <div class="brand-sub">社团小窝控制台</div>
          </div>
        </div>
        <el-menu :default-active="activeMenu" router unique-opened>
          <el-menu-item v-for="m in menuItems" :key="m.index" :index="m.index">
            <span class="menu-ico">{{ m.icon }}</span>
            <span>{{ $t(m.label) }}</span>
          </el-menu-item>
        </el-menu>
      </el-aside>

      <el-container class="admin-right">
        <el-header class="admin-header">
          <el-button class="write-btn" round @click="router.push({ name: 'admin-article-new' })">
            ✨ {{ $t('admin.writeArticle') }}
          </el-button>
          <div class="spacer" />
          <LangSwitch />
          <a href="/" target="_blank" class="view-site">↗ {{ $t('admin.viewSite') }}</a>
          <el-dropdown @command="(c) => c === 'logout' && onLogout()">
            <span class="user-pill">
              <span class="user-dot">✿</span>
              <span>{{ nickName }}</span>
              <el-icon class="el-icon--right"><arrow-down /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="logout">{{ $t('admin.logout') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </el-header>

        <el-main class="admin-main">
          <div class="admin-content-wrap">
            <router-view />
          </div>
        </el-main>
      </el-container>
    </el-container>
  </el-config-provider>
</template>

<style scoped>
.admin-root {
  min-height: 100vh;
  color: #2d2340;
  --fg: #2d2340;
  --fg-soft: #4c3f68;
  --muted: #766894;
  --link: #7c3aed;
  --card: #ffffff;
  --card-solid: #ffffff;
  --border: rgba(139, 92, 246, 0.16);
  --border-strong: rgba(139, 92, 246, 0.28);
  background:
    radial-gradient(circle at 12% 10%, rgba(244, 114, 182, 0.12), transparent 36%),
    radial-gradient(circle at 88% 12%, rgba(167, 139, 250, 0.16), transparent 38%),
    radial-gradient(circle at 80% 90%, rgba(125, 211, 252, 0.14), transparent 38%),
    linear-gradient(135deg, #fbf7ff 0%, #fff6fa 52%, #f4f8ff 100%);
  --admin-accent: var(--festival-accent, #8b5cf6);
  --el-color-primary: var(--admin-accent);
  --el-border-radius-base: 10px;
  --el-text-color-primary: #2d2340;
  --el-text-color-regular: #3f3356;
  --el-text-color-secondary: #6f628a;
  --el-text-color-placeholder: #9a8fb5;
  --el-bg-color: #ffffff;
  --el-bg-color-overlay: #ffffff;
  --el-fill-color-blank: #ffffff;
  --el-fill-color-light: #f6f1ff;
  --el-fill-color-lighter: #faf7ff;
  --el-border-color: rgba(139, 92, 246, 0.18);
  --el-border-color-light: rgba(139, 92, 246, 0.14);
  --el-border-color-lighter: rgba(139, 92, 246, 0.10);
}

.admin-aside {
  background: rgba(255, 255, 255, 0.78);
  backdrop-filter: blur(16px);
  border-right: 1px solid rgba(139, 92, 246, 0.14);
  padding: 16px 12px;
  box-shadow: 4px 0 24px rgba(139, 92, 246, 0.06);
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px 18px;
  cursor: pointer;
}
.brand-badge {
  width: 38px;
  height: 38px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  background: linear-gradient(135deg, #c084fc 0%, #f472b6 100%);
  box-shadow: 0 6px 16px rgba(192, 132, 252, 0.35);
}
.brand-name {
  font-size: 17px;
  font-weight: 800;
  letter-spacing: 0.6px;
  background: linear-gradient(90deg, #7c3aed, #ec4899);
  -webkit-background-clip: text;
  color: transparent;
  line-height: 1.2;
}
.brand-sub {
  font-size: 11px;
  color: #9a8fb5;
  margin-top: 2px;
}

.admin-aside :deep(.el-menu) {
  border-right: none;
  background: transparent;
}
.admin-aside :deep(.el-menu-item) {
  height: 42px;
  line-height: 42px;
  margin: 4px 0;
  border-radius: 12px;
  color: #5b5170;
  font-weight: 500;
  transition: all 0.2s ease;
}
.admin-aside :deep(.el-menu-item:hover) {
  background: rgba(167, 139, 250, 0.14);
  color: #6d28d9;
}
.admin-aside :deep(.el-menu-item.is-active) {
  color: #fff;
  background: linear-gradient(90deg, var(--admin-accent) 0%, #ec4899 100%);
  box-shadow: 0 6px 16px rgba(139, 92, 246, 0.28);
}
.menu-ico {
  font-size: 16px;
  margin-right: 8px;
  width: 20px;
  text-align: center;
}

.admin-right {
  min-width: 0;
}

.admin-header {
  display: flex;
  align-items: center;
  gap: 14px;
  height: 64px;
  margin: 14px 20px 0;
  padding: 0 20px;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.78);
  backdrop-filter: blur(14px);
  border: 1px solid rgba(139, 92, 246, 0.12);
  box-shadow: 0 6px 20px rgba(139, 92, 246, 0.06);
}
.write-btn {
  border: none;
  color: #fff;
  font-weight: 600;
  background: linear-gradient(90deg, var(--admin-accent) 0%, #f472b6 100%);
  box-shadow: 0 4px 12px rgba(236, 72, 153, 0.25);
}
.write-btn:hover {
  opacity: 0.92;
  color: #fff;
}
.spacer { flex: 1; }
.view-site {
  color: #7c3aed;
  font-size: 13px;
  font-weight: 500;
  padding: 5px 12px;
  border-radius: 999px;
  background: rgba(139, 92, 246, 0.08);
  transition: background 0.2s;
}
.view-site:hover {
  background: rgba(139, 92, 246, 0.16);
}
.user-pill {
  cursor: pointer;
  color: #4c3f68;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: 999px;
  background: rgba(244, 114, 182, 0.12);
  font-size: 13px;
  font-weight: 600;
}
.user-dot {
  color: #ec4899;
}

.admin-main {
  padding: 18px 20px 28px;
}
.admin-content-wrap {
  max-width: 1360px;
  margin: 0 auto;
}

/* 柔和化卡片 / 表格 / 弹窗，去工作感 */
.admin-main :deep(.el-card) {
  border-radius: 16px;
  border: 1px solid rgba(139, 92, 246, 0.12);
  background: rgba(255, 255, 255, 0.86);
  box-shadow: 0 8px 24px rgba(139, 92, 246, 0.06);
}
.admin-main :deep(.el-table) {
  border-radius: 16px;
  overflow: hidden;
  background: #ffffff;
  color: #2d2340;
  box-shadow: 0 8px 24px rgba(139, 92, 246, 0.06);
  --el-table-bg-color: #ffffff;
  --el-table-tr-bg-color: #ffffff;
  --el-table-text-color: #2d2340;
  --el-table-border-color: rgba(139, 92, 246, 0.12);
  --el-table-header-bg-color: #f3ecff;
  --el-table-header-text-color: #3f2d63;
  --el-table-row-hover-bg-color: #fdf2f8;
  --el-table-striped-bg-color: #faf7ff;
}
.admin-main :deep(.el-table th.el-table__cell) {
  font-weight: 700;
  color: #3f2d63;
  background-color: #f3ecff !important;
}
.admin-main :deep(.el-table td.el-table__cell) {
  color: #2d2340;
}
.admin-main :deep(.el-table--striped .el-table__body tr.el-table__row--striped td.el-table__cell) {
  background-color: #faf7ff;
}
.admin-main :deep(.el-table__body tr:hover > td.el-table__cell) {
  background-color: #fdf2f8 !important;
}
.admin-main :deep(.el-table .el-button.is-link:not(.el-button--success):not(.el-button--warning):not(.el-button--danger):not(.el-button--info)) {
  color: #6d28d9;
}
.admin-main :deep(.el-table__empty-text),
.admin-main :deep(.el-pagination),
.admin-main :deep(.el-form-item__label),
.admin-main :deep(.el-dialog__title),
.admin-main :deep(.el-dialog__body) {
  color: #2d2340;
}
.admin-main :deep(.el-radio-button__inner) {
  color: #4c3f68;
  background: #ffffff;
}
.admin-main :deep(.el-radio-button__original-radio:checked + .el-radio-button__inner) {
  color: #ffffff;
  background: var(--admin-accent);
  border-color: var(--admin-accent);
}
.admin-main :deep(.page-title) {
  color: #3f2d63;
  font-weight: 700;
}
.admin-main :deep(.el-button--primary:not(.is-link):not(.is-text):not(.is-plain)) {
  background: linear-gradient(90deg, var(--admin-accent) 0%, #ec4899 100%);
  border: none;
  color: #ffffff;
}
.admin-main :deep(.el-button--primary.is-link),
.admin-main :deep(.el-button--primary.is-text) {
  background: transparent;
  border: none;
  color: #6d28d9;
}
.admin-main :deep(.el-button--primary.is-link:hover),
.admin-main :deep(.el-button--primary.is-text:hover) {
  background: transparent;
  color: #a21caf;
}
.admin-main :deep(.el-button--primary.is-plain) {
  background: rgba(139, 92, 246, 0.08);
  border-color: rgba(139, 92, 246, 0.35);
  color: #6d28d9;
}
.admin-main :deep(.el-button--primary.is-plain:hover) {
  background: rgba(139, 92, 246, 0.16);
  border-color: rgba(139, 92, 246, 0.55);
  color: #5b21b6;
}
.admin-main :deep(.el-tag) {
  border-radius: 999px;
}
</style>
