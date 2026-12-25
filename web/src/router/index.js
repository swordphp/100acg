import { createRouter, createWebHistory } from 'vue-router'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'

import ReaderLayout from '@/layouts/ReaderLayout.vue'
import Home from '@/views/reader/Home.vue'
import Article from '@/views/reader/Article.vue'
import TagPage from '@/views/reader/TagPage.vue'
import Albums from '@/views/reader/Albums.vue'
import AlbumPage from '@/views/reader/AlbumPage.vue'
import Galleries from '@/views/reader/Galleries.vue'
import GalleryPage from '@/views/reader/GalleryPage.vue'
import ActivityWork from '@/views/reader/ActivityWork.vue'
import About from '@/views/reader/About.vue'
import Activities from '@/views/reader/Activities.vue'
import Members from '@/views/reader/Members.vue'
import Install from '@/views/Install.vue'

const routes = [
  {
    path: '/',
    component: ReaderLayout,
    children: [
      { path: '', name: 'home', component: Home },
      { path: 'notices', name: 'reader-notices', component: () => import('@/views/reader/Notices.vue') },
      { path: 'notice/:id', name: 'reader-notice', component: () => import('@/views/reader/NoticeDetail.vue'), props: true },
      { path: 'works', name: 'reader-works', component: () => import('@/views/reader/Works.vue'), meta: { requiresAuth: true } },
      { path: 'work/:id', name: 'reader-work', component: () => import('@/views/reader/WorkDetail.vue'), props: true, meta: { requiresAuth: true } },
      { path: 'darkroom', name: 'darkroom', component: () => import('@/views/member/DarkRoom.vue'), meta: { requiresAuth: true } },
      { path: 'article/:id', name: 'reader-article', component: Article, props: true },
      { path: 'tag/:id', name: 'reader-tag', component: TagPage, props: true },
      { path: 'albums', name: 'reader-albums', component: Albums },
      { path: 'album/:id', name: 'reader-album', component: AlbumPage, props: true },
      { path: 'galleries', name: 'reader-galleries', component: Galleries },
      { path: 'gallery/:id', name: 'reader-gallery', component: GalleryPage, props: true },
      { path: 'activities', name: 'reader-activities', component: Activities },
      { path: 'activity/:id', name: 'reader-activity', component: () => import('@/views/reader/ActivityDetail.vue'), props: true },
      { path: 'activity-work/:id', name: 'reader-activity-work', component: ActivityWork, props: true },
      { path: 'members', name: 'reader-members', component: Members },
      { path: 'about', name: 'about', component: About },
    ],
  },

  { path: '/login', name: 'login', component: () => import('@/views/Login.vue') },
  { path: '/register', name: 'register', component: () => import('@/views/Register.vue') },
  { path: '/forgot-password', name: 'forgot-password', component: () => import('@/views/ForgotPassword.vue') },
  { path: '/reset-password', name: 'reset-password', component: () => import('@/views/ResetPassword.vue') },
  { path: '/join-verify', name: 'join-verify', component: () => import('@/views/JoinVerify.vue') },

  {
    path: '/member',
    component: () => import('@/views/member/MemberLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', name: 'member-home', component: () => import('@/views/member/MemberHome.vue') },
      { path: 'new', name: 'member-new', component: () => import('@/views/member/ArticleEdit.vue') },
      { path: 'galleries', name: 'member-galleries', component: () => import('@/views/member/Galleries.vue') },
      { path: 'works', name: 'member-works', component: () => import('@/views/member/MemberWorks.vue') },
      { path: 'work/new', name: 'member-work-new', component: () => import('@/views/member/MemberWorkEdit.vue') },
      { path: 'work/:id', name: 'member-work-edit', component: () => import('@/views/member/MemberWorkEdit.vue'), props: true },
      { path: 'edit/:id', name: 'member-edit', component: () => import('@/views/member/ArticleEdit.vue'), props: true },
    ],
  },

  { path: '/install', name: 'install', component: Install },

  // 管理端:异步分包,Element Plus 只打进这些 chunk
  { path: '/admin/login', name: 'admin-login', component: () => import('@/views/admin/Login.vue') },
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true, requiresAdmin: true },
    children: [
      { path: '', name: 'admin-dashboard', component: () => import('@/views/admin/Dashboard.vue') },
      { path: 'articles', name: 'admin-articles', component: () => import('@/views/admin/Articles.vue') },
      { path: 'notices', name: 'admin-notices', component: () => import('@/views/admin/NoticesAdmin.vue') },
      { path: 'works', name: 'admin-works', component: () => import('@/views/admin/WorksAdmin.vue') },
      { path: 'article/new', name: 'admin-article-new', component: () => import('@/views/admin/ArticleEdit.vue') },
      { path: 'article/:id', name: 'admin-article-edit', component: () => import('@/views/admin/ArticleEdit.vue'), props: true },
      { path: 'notice/new', name: 'admin-notice-new', component: () => import('@/views/admin/ArticleEdit.vue'), props: { notice: true } },
      { path: 'notice/:id', name: 'admin-notice-edit', component: () => import('@/views/admin/ArticleEdit.vue'), props: (route) => ({ id: route.params.id, notice: true }) },
      { path: 'tags', name: 'admin-tags', component: () => import('@/views/admin/Tags.vue') },
      { path: 'albums', name: 'admin-albums', component: () => import('@/views/admin/AlbumsAdmin.vue') },
      { path: 'galleries', name: 'admin-galleries', component: () => import('@/views/admin/GalleriesAdmin.vue') },
      { path: 'activities', name: 'admin-activities', component: () => import('@/views/admin/ActivitiesAdmin.vue') },
      { path: 'settings', name: 'admin-settings', component: () => import('@/views/admin/Settings.vue') },
      { path: 'users', name: 'admin-users', component: () => import('@/views/admin/Users.vue') },
    ],
  },
]

const router = createRouter({
  history: createWebHistory('/'),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

// 安装状态缓存:只需确认一次「已安装」。
let installedCache = false
async function ensureInstalled() {
  if (installedCache) return true
  try {
    const data = await api.installStatus()
    installedCache = !!(data && data.installed)
  } catch (e) {
    installedCache = false
  }
  return installedCache
}

router.beforeEach(async (to) => {
  // 安装向导本身不做拦截
  if (to.name === 'install') return true

  const installed = await ensureInstalled()
  if (!installed) return { name: 'install' }

  // 已登录用户不再展示登录/注册页,直接回到自己的空间
  if (to.name === 'login' || to.name === 'register' || to.name === 'admin-login') {
    const auth = useAuthStore()
    if (!auth.checked) await auth.fetchMe()
    if (auth.isLoggedIn()) {
      return { name: auth.isAdmin() ? 'admin-dashboard' : 'member-home' }
    }
  }

  if (to.meta.requiresAuth) {
    const auth = useAuthStore()
    if (!auth.checked) await auth.fetchMe()
    if (!auth.isLoggedIn()) {
      return { name: 'login', query: { redirect: to.fullPath } }
    }
    if (to.meta.requiresAdmin && !auth.isAdmin()) {
      return { name: 'member-home' }
    }
  }
  return true
})

export default router
