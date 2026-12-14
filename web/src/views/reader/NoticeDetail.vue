<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { marked } from 'marked'
import api from '@/api'
import { fmtDate } from '@/utils/format'

const props = defineProps({ id: { type: [String, Number], required: true } })

const notice = ref(null)
const loading = ref(true)
const notFound = ref(false)

const contentHtml = computed(() => {
  if (!notice.value) return ''
  if (notice.value.contentType === 'html') return notice.value.content || ''
  return marked.parse(notice.value.content || '')
})

async function load(id) {
  loading.value = true
  notFound.value = false
  try {
    const data = await api.pubArticleInfo(id)
    const info = data.articleInfo
    // 只允许公告走这个页面,普通文章重定向到文章详情
    if (!info || info.articleType !== 'notice') {
      notFound.value = true
      return
    }
    notice.value = info
    if (info.title) document.title = info.title
  } catch (e) {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.id, (id) => load(id))
onMounted(() => load(props.id))
</script>

<template>
  <router-link to="/notices" class="back-link">{{ $t('notice.back') }}</router-link>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <div v-else-if="notFound || !notice" class="empty">{{ $t('notice.notFound') }}</div>

  <article v-else class="article">
    <h1 class="article-title">
      <span v-if="notice.pinned === 1" class="notice-top">{{ $t('notice.top') }}</span>{{ notice.title }}
    </h1>
    <div class="post-meta">
      {{ notice.authorInfo && notice.authorInfo.nickName }} · {{ fmtDate(notice.createTime, true) }}
    </div>
    <hr />
    <div class="article-content" v-html="contentHtml"></div>
  </article>
</template>

<style scoped>
.notice-top {
  display: inline-block;
  margin-right: 10px;
  padding: 0 8px;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 600;
  line-height: 24px;
  vertical-align: 6px;
  color: #fff;
  background: #d9534f;
}
</style>
