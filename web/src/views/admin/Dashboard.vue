<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '@/api'

const router = useRouter()
const stats = ref({ articles: 0, works: 0, pendingWorks: 0, albums: 0, users: 0 })
const loading = ref(true)

onMounted(async () => {
  try {
    const [arts, pending, albums, users] = await Promise.all([
      api.adminArticles({ page: 1 }),
      api.adminWorks({ page: 1, status: 'pending' }),
      api.adminAlbums(),
      api.adminUsers(),
    ])
    stats.value = {
      articles: (arts && arts.total) || 0,
      pendingWorks: (pending && pending.total) || 0,
      albums: (albums && albums.length) || 0,
      users: (users && users.length) || 0,
    }
  } catch (e) { /* 忽略 */ } finally {
    loading.value = false
  }
})

const cards = [
  { key: 'articles', icon: '📝', i18n: 'dashboard.articles', to: '/admin/articles', grad: 'linear-gradient(135deg, #c084fc 0%, #8b5cf6 100%)' },
  { key: 'pendingWorks', icon: '🎨', label: '待审作品', to: '/admin/works', grad: 'linear-gradient(135deg, #f9a8d4 0%, #ec4899 100%)' },
  { key: 'albums', icon: '📚', i18n: 'dashboard.albums', to: '/admin/albums', grad: 'linear-gradient(135deg, #7dd3fc 0%, #6366f1 100%)' },
  { key: 'users', icon: '👥', i18n: 'dashboard.users', to: '/admin/users', grad: 'linear-gradient(135deg, #fcd34d 0%, #fb7185 100%)' },
]

const shortcuts = [
  { icon: '✨', title: '发布新文章', desc: '写点新番吐槽或活动记录', to: '/admin/article/new' },
  { icon: '📢', title: '发社团公告', desc: '通知全员最近安排', to: '/admin/notices' },
  { icon: '🎨', title: '审核社员作品', desc: '看看大家最近投稿了什么', to: '/admin/works' },
  { icon: '🎪', title: '管理活动', desc: '创建活动、征集与投票', to: '/admin/activities' },
]
</script>

<template>
  <div class="welcome-card">
    <div>
      <h2>欢迎回到 100ACG 社团小窝 ✨</h2>
      <p>今天也要一起保持 100℃ 的热爱呀 ~</p>
    </div>
    <span class="welcome-emoji">🌸</span>
  </div>

  <el-row :gutter="18" v-loading="loading" class="stat-row">
    <el-col :xs="12" :sm="12" :md="6" v-for="c in cards" :key="c.key">
      <div class="stat-card" :style="{ background: c.grad }" @click="router.push(c.to)">
        <div class="stat-ico">{{ c.icon }}</div>
        <div class="stat-num">{{ stats[c.key] }}</div>
        <div class="stat-label">{{ c.i18n ? $t(c.i18n) : c.label }}</div>
      </div>
    </el-col>
  </el-row>

  <h3 class="sub-title">快捷入口</h3>
  <el-row :gutter="16">
    <el-col :xs="12" :sm="12" :md="6" v-for="s in shortcuts" :key="s.to">
      <div class="quick-card" @click="router.push(s.to)">
        <div class="quick-ico">{{ s.icon }}</div>
        <div class="quick-title">{{ s.title }}</div>
        <div class="quick-desc">{{ s.desc }}</div>
      </div>
    </el-col>
  </el-row>
</template>

<style scoped>
.welcome-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22px 28px;
  border-radius: 20px;
  margin-bottom: 20px;
  background: linear-gradient(120deg, rgba(255, 255, 255, 0.92), rgba(253, 242, 248, 0.92));
  border: 1px solid rgba(192, 132, 252, 0.22);
  box-shadow: 0 10px 28px rgba(139, 92, 246, 0.08);
}
.welcome-card h2 {
  margin: 0 0 6px;
  font-size: 21px;
  color: #4c1d95;
}
.welcome-card p {
  margin: 0;
  color: #7e6f99;
  font-size: 14px;
}
.welcome-emoji {
  font-size: 40px;
  filter: drop-shadow(0 4px 10px rgba(236, 72, 153, 0.25));
}

.stat-row {
  margin-bottom: 24px;
}
.stat-card {
  position: relative;
  overflow: hidden;
  padding: 22px 20px;
  border-radius: 20px;
  color: #fff;
  cursor: pointer;
  margin-bottom: 12px;
  box-shadow: 0 10px 24px rgba(139, 92, 246, 0.18);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}
.stat-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 14px 30px rgba(139, 92, 246, 0.26);
}
.stat-ico {
  font-size: 28px;
  opacity: 0.95;
}
.stat-num {
  font-size: 34px;
  font-weight: 800;
  margin-top: 8px;
  line-height: 1.1;
}
.stat-label {
  font-size: 13px;
  margin-top: 6px;
  opacity: 0.92;
}

.sub-title {
  margin: 0 0 14px;
  font-size: 16px;
  color: #5b4386;
}
.quick-card {
  padding: 18px 20px;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.86);
  border: 1px solid rgba(139, 92, 246, 0.14);
  cursor: pointer;
  margin-bottom: 12px;
  box-shadow: 0 6px 18px rgba(139, 92, 246, 0.05);
  transition: transform 0.18s ease, border-color 0.18s ease;
}
.quick-card:hover {
  transform: translateY(-2px);
  border-color: rgba(236, 72, 153, 0.45);
}
.quick-ico {
  font-size: 22px;
}
.quick-title {
  margin-top: 8px;
  font-size: 15px;
  font-weight: 700;
  color: #463566;
}
.quick-desc {
  margin-top: 4px;
  font-size: 12px;
  color: #8b7ea8;
}
</style>
