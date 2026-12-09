<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { marked } from 'marked'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'

const props = defineProps({ id: { type: [String, Number], required: true } })

const auth = useAuthStore()
const article = ref(null)
const tags = ref([])
const album = ref(null)
const comments = ref([])
const commentText = ref('')
const sending = ref(false)
const loading = ref(true)
const notFound = ref(false)

const contentHtml = computed(() => {
  if (!article.value) return ''
  // 富文本文章正文已是 HTML,直接渲染;其余按 Markdown 处理
  if (article.value.contentType === 'html') return article.value.content || ''
  return marked.parse(article.value.content || '')
})

function canDelete(c) {
  return auth.isAdmin() || (auth.user && c.userId && c.userId === auth.user.id)
}

async function loadComments(id) {
  try {
    comments.value = (await api.pubComments(id)) || []
  } catch (e) {
    comments.value = []
  }
}

async function load(id) {
  loading.value = true
  notFound.value = false
  try {
    const data = await api.pubArticleInfo(id)
    article.value = data.articleInfo
    tags.value = data.tags || []
    album.value = data.album && data.album.id ? data.album : null
    if (article.value && article.value.title) document.title = article.value.title
    await loadComments(id)
  } catch (e) {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

async function submitComment() {
  const text = commentText.value.trim()
  if (!text) return
  sending.value = true
  try {
    await api.addComment(Number(props.id), text)
    commentText.value = ''
    await loadComments(Number(props.id))
  } catch (e) {
    alert(e.message || '评论失败')
  } finally {
    sending.value = false
  }
}

async function removeComment(c) {
  if (!confirm('删除这条评论?')) return
  try {
    await api.removeComment(c.id)
    await loadComments(Number(props.id))
  } catch (e) {
    alert(e.message || '删除失败')
  }
}

watch(() => props.id, (id) => load(id))
onMounted(() => {
  if (!auth.checked) auth.fetchMe()
  load(props.id)
})
</script>

<template>
  <router-link to="/" class="back-link">« 返回首页</router-link>

  <div v-if="loading" class="empty">加载中…</div>
  <div v-else-if="notFound" class="empty">文章不存在,或尚未发布。</div>

  <template v-else>
    <article class="article">
      <h1 class="article-title">{{ article.title }}</h1>
      <div class="post-meta">
        {{ article.authorInfo && article.authorInfo.nickName }} · {{ fmtDate(article.createTime, true) }}
      </div>
      <div v-if="tags.length" style="margin:10px 0 4px">
        <router-link v-for="t in tags" :key="t.id" class="tag-badge" :to="`/tag/${t.id}`">{{ t.tagName }}</router-link>
      </div>
      <div v-if="album" class="muted" style="margin-bottom:10px;font-size:13px">
        专辑:<router-link :to="`/album/${album.id}`">{{ album.albumName }}</router-link>
      </div>
      <hr />
      <div class="article-content" v-html="contentHtml"></div>
    </article>

    <section class="comments">
      <h3>评论 {{ comments.length ? `(${comments.length})` : '' }}</h3>

      <div v-if="comments.length">
        <div v-for="c in comments" :key="c.id" class="comment">
          <div class="comment-avatar">
            <img v-if="c.userInfo && c.userInfo.headImageUri" :src="c.userInfo.headImageUri" alt="" class="comment-avatar" />
            <span v-else>{{ (c.userInfo && c.userInfo.nickName || '?').slice(0, 1) }}</span>
          </div>
          <div class="comment-body">
            <div class="comment-head">
              <b>{{ c.userInfo && c.userInfo.nickName || '匿名' }}</b>
              <span>{{ fmtDate(c.createTime, true) }}</span>
              <button v-if="canDelete(c)" class="btn small ghost" style="margin-left:auto" @click="removeComment(c)">删除</button>
            </div>
            <div class="comment-text">{{ c.content }}</div>
          </div>
        </div>
      </div>
      <p v-else class="muted">还没有评论,来抢沙发吧。</p>

      <div v-if="auth.isLoggedIn()" class="comment-form">
        <textarea v-model="commentText" class="input" placeholder="写下你的评论…(最多 1000 字)" maxlength="1000"></textarea>
        <div style="text-align:right">
          <button class="btn primary" :disabled="sending || !commentText.trim()" @click="submitComment">
            {{ sending ? '发送中…' : '发表评论' }}
          </button>
        </div>
      </div>
      <p v-else class="muted" style="margin-top:16px">
        <router-link to="/login">登录</router-link> 后参与评论。
      </p>
    </section>
  </template>
</template>

<style scoped>
.comment-avatar img { width: 100%; height: 100%; border-radius: 50%; object-fit: cover; }
</style>
