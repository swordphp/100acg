<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '@/api'
import { fmtDate } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(true)
// 每张卡片随机一个轻微倾斜角(不超过 4°)并左右微偏,让列表不那么呆板
const TILT_MAX = 4
const SHIFT_MAX = 14

function withTilt(items) {
  return items.map((n) => ({
    ...n,
    tilt: Number(((Math.random() * 2 - 1) * TILT_MAX).toFixed(2)),
    shift: Math.round((Math.random() * 2 - 1) * SHIFT_MAX),
  }))
}

async function load(p) {
  loading.value = true
  try {
    const data = await api.pubNotices(p)
    list.value = withTilt((data && data.list) || [])
    total.value = (data && data.total) || 0
    page.value = p
  } catch (e) {
    list.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function goPage(p) {
  if (p < 1) return
  router.push({ name: 'reader-notices', query: { page: p } })
}

watch(() => route.query.page, (q) => load(Number(q) || 1))
onMounted(() => load(Number(route.query.page) || 1))
</script>

<template>
  <router-link to="/" class="back-link">{{ $t('reader.backHome') }}</router-link>
  <h2 style="margin:6px 0 18px">{{ $t('notice.readerTitle') }}</h2>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <template v-else>
    <div v-if="list.length" class="notice-list">
      <router-link
        v-for="n in list"
        :key="n.id"
        class="post-card"
        :style="{ '--tilt': `${n.tilt}deg`, '--shift': `${n.shift}px` }"
        :to="`/notice/${n.id}`"
      >
        <h2>
          <span v-if="n.pinned === 1" class="notice-pin">{{ $t('notice.top') }}</span>{{ n.title }}
        </h2>
        <div class="post-meta">{{ fmtDate(n.createTime, true) }}</div>
        <div v-if="n.brief" class="post-brief">{{ n.brief }}</div>
      </router-link>
    </div>
    <p v-if="!list.length" class="empty">{{ $t('notice.empty') }}</p>

    <nav v-if="total > pageSize" class="pager">
      <button class="btn" :disabled="page <= 1" @click="goPage(page - 1)">{{ $t('reader.prevPage') }}</button>
      <span class="muted">{{ $t('reader.pageN', { page }) }}</span>
      <button class="btn" :disabled="page * pageSize >= total" @click="goPage(page + 1)">{{ $t('reader.nextPage') }}</button>
    </nav>
  </template>
</template>

<style scoped>
.notice-list {
  display: flex;
  flex-direction: column;
  gap: 58px;
  max-width: 820px;
  margin: 0 auto;
  padding: 12px 18px 26px;
}
.notice-list .post-card {
  transform: translateX(var(--shift, 0px)) rotate(var(--tilt, 0deg));
}
.notice-list .post-card:hover {
  transform: translateY(-4px);
  z-index: 2;
}
@media (max-width: 720px) {
  .notice-list { gap: 44px; padding: 8px 10px 20px; }
  /* 窄屏不再左右偏移,避免卡片顶出可视区域 */
  .notice-list .post-card { transform: rotate(var(--tilt, 0deg)); }
}
@media (prefers-reduced-motion: reduce) {
  .notice-list .post-card,
  .notice-list .post-card:hover { transform: none; }
}
.notice-pin {
  display: inline-block;
  margin-right: 8px;
  padding: 0 6px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
  line-height: 20px;
  vertical-align: 2px;
  color: #fff;
  background: #d9534f;
}
</style>
