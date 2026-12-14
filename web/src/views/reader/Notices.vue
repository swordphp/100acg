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

async function load(p) {
  loading.value = true
  try {
    const data = await api.pubNotices(p)
    list.value = (data && data.list) || []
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
    <router-link v-for="n in list" :key="n.id" class="post-card" :to="`/notice/${n.id}`">
      <h2>
        <span v-if="n.pinned === 1" class="notice-pin">{{ $t('notice.top') }}</span>{{ n.title }}
      </h2>
      <div class="post-meta">{{ fmtDate(n.createTime, true) }}</div>
      <div v-if="n.brief" class="post-brief">{{ n.brief }}</div>
    </router-link>
    <p v-if="!list.length" class="empty">{{ $t('notice.empty') }}</p>

    <nav v-if="total > pageSize" class="pager">
      <button class="btn" :disabled="page <= 1" @click="goPage(page - 1)">{{ $t('reader.prevPage') }}</button>
      <span class="muted">{{ $t('reader.pageN', { page }) }}</span>
      <button class="btn" :disabled="page * pageSize >= total" @click="goPage(page + 1)">{{ $t('reader.nextPage') }}</button>
    </nav>
  </template>
</template>

<style scoped>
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
