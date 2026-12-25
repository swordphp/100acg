<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WorkMedia from '@/components/WorkMedia.vue'
import BaseModal from '@/components/BaseModal.vue'

const loading = ref(true)
const denied = ref(false)
const status = ref(null)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const preview = ref(null)
const previewOpen = ref(false)

function coverOf(w) {
  return w.cover || (w.images && w.images[0]) || ''
}

function typeLabel(tp) {
  return { audio: '音频', video: '视频', images: '图片集' }[tp] || '图片集'
}

async function load(p = 1) {
  loading.value = true
  denied.value = false
  try {
    status.value = await api.memberDarkRoomStatus()
    if (!status.value || !status.value.active) {
      denied.value = true
      return
    }
    const data = await api.memberDarkRoomWorks(p)
    list.value = (data && data.list) || []
    total.value = (data && data.total) || 0
    page.value = p
  } catch (e) {
    denied.value = true
  } finally {
    loading.value = false
  }
}

async function openWork(w) {
  try {
    preview.value = await api.memberDarkRoomWork(w.id)
    previewOpen.value = true
  } catch (e) {
    preview.value = null
  }
}

onMounted(() => load(1))
</script>

<template>
  <div v-if="loading" class="empty">加载中…</div>
  <div v-else-if="denied" class="empty">页面不存在</div>
  <div v-else class="darkroom-page">
    <div class="dr-head">
      <div>
        <h2>小黑屋</h2>
        <p class="dr-sub">
          未通过审核的作品将匿名展示于此，仅小黑屋成员可见。
          <template v-if="status && status.isAdmin">（管理员可常驻查看）</template>
          <template v-else-if="status && status.adminForced">（由管理员拉入）</template>
          <template v-else-if="status && status.darkRoomUntil">
            （将于 {{ fmtDate(status.darkRoomUntil, true) }} 自动退出）
          </template>
        </p>
      </div>
      <router-link class="btn small" to="/member/works">返回我的作品</router-link>
    </div>

    <p v-if="!list.length" class="empty">小黑屋里暂时没有作品。</p>
    <div v-else class="dr-grid">
      <div v-for="w in list" :key="w.id" class="dr-card" @click="openWork(w)">
        <div class="dr-cover">
          <img v-if="coverOf(w)" :src="coverOf(w)" alt="" />
          <span v-else>{{ w.type === 'audio' ? '🎵' : (w.type === 'video' ? '🎬' : '🖼') }}</span>
        </div>
        <div class="dr-body">
          <div class="dr-title">{{ w.title }}</div>
          <div class="dr-meta">匿名社员 · {{ typeLabel(w.type) }} · {{ fmtDate(w.reviewTime || w.updateTime, true) }}</div>
        </div>
      </div>
    </div>

    <div v-if="total > pageSize" class="dr-pager">
      <button class="btn small" :disabled="page <= 1" @click="load(page - 1)">上一页</button>
      <span class="dr-meta">{{ page }} / {{ Math.ceil(total / pageSize) }}</span>
      <button class="btn small" :disabled="page * pageSize >= total" @click="load(page + 1)">下一页</button>
    </div>

    <BaseModal :open="previewOpen" :title="(preview && preview.title) || '作品预览'" @close="previewOpen = false">
      <template v-if="preview">
        <div class="dr-meta" style="margin-bottom: 12px;">
          匿名社员 · {{ typeLabel(preview.type) }} · {{ fmtDate(preview.reviewTime || preview.updateTime, true) }}
        </div>
        <WorkMedia :work="preview" />
        <p v-if="preview.description" class="dr-desc">{{ preview.description }}</p>
      </template>
      <template #actions>
        <button class="btn" @click="previewOpen = false">关闭</button>
      </template>
    </BaseModal>
  </div>
</template>

<style scoped>
.darkroom-page {
  background: #14121b;
  color: #dcd8e8;
  border: 1px solid #2b2538;
  border-radius: var(--radius);
  padding: 24px;
}
.dr-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; flex-wrap: wrap; margin-bottom: 20px; }
.dr-head h2 { margin: 0 0 6px; color: #f0ecf8; }
.dr-sub { margin: 0; font-size: 13px; color: #9a92ad; }
.dr-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 14px; }
.dr-card {
  background: #1d1a26; border: 1px solid #2e283c; border-radius: 10px;
  overflow: hidden; cursor: pointer; transition: transform .15s, border-color .15s;
}
.dr-card:hover { transform: translateY(-2px); border-color: #6b5b95; }
.dr-cover {
  aspect-ratio: 16 / 10; display: flex; align-items: center; justify-content: center;
  background: linear-gradient(135deg, #211c2d, #322845); font-size: 32px; color: #b8aecf;
}
.dr-cover img { width: 100%; height: 100%; object-fit: cover; display: block; }
.dr-body { padding: 12px; }
.dr-title { font-size: 15px; font-weight: 600; color: #f0ecf8; margin-bottom: 4px; }
.dr-meta { font-size: 12px; color: #8e86a2; }
.dr-pager { display: flex; justify-content: center; align-items: center; gap: 12px; margin-top: 20px; }
.dr-desc { white-space: pre-wrap; margin: 14px 0 0; line-height: 1.6; font-size: 14px; color: #dcd8e8; }
</style>
