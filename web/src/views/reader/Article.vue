<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import GalleryFanCard from '@/components/GalleryFanCard.vue'

const props = defineProps({ id: { type: [String, Number], required: true } })

const { t } = useI18n()
const auth = useAuthStore()
const article = ref(null)
const tags = ref([])
const album = ref(null)
const galleries = ref([])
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
    galleries.value = data.galleries || []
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
    alert(e.message || t('reader.article.commentFailed'))
  } finally {
    sending.value = false
  }
}

async function removeComment(c) {
  if (!confirm(t('reader.article.confirmDel'))) return
  try {
    await api.removeComment(c.id)
    await loadComments(Number(props.id))
  } catch (e) {
    alert(e.message || t('reader.article.delFailed'))
  }
}

watch(() => props.id, (id) => load(id))
onMounted(() => {
  if (!auth.checked) auth.fetchMe()
  load(props.id)
})
</script>

<template>
  <router-link to="/" class="back-link">{{ $t('reader.backHome') }}</router-link>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <div v-else-if="notFound" class="empty">{{ $t('reader.notFoundArticle') }}</div>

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
        {{ $t('reader.albumOf') }}<router-link :to="`/album/${album.id}`">{{ album.albumName }}</router-link>
      </div>
      <hr />
      <div class="article-content" v-html="contentHtml"></div>
    </article>

    <section v-if="galleries.length" class="article-galleries">
      <div class="section-head">
        <h3>{{ $t('reader.galleries.articleTitle') }}</h3>
      </div>
      <div class="article-gallery-list">
        <GalleryFanCard v-for="g in galleries" :key="g.id" :gallery="g" />
      </div>
    </section>

    <section class="comments">
      <h3>{{ $t('reader.article.comments') }} {{ comments.length ? `(${comments.length})` : '' }}</h3>

      <div v-if="comments.length">
        <div v-for="c in comments" :key="c.id" class="comment">
          <div class="comment-avatar">
            <img v-if="c.userInfo && c.userInfo.headImageUri" :src="c.userInfo.headImageUri" alt="" class="comment-avatar" />
            <span v-else>{{ (c.userInfo && c.userInfo.nickName || '?').slice(0, 1) }}</span>
          </div>
          <div class="comment-body">
            <div class="comment-head">
              <b>{{ c.userInfo && c.userInfo.nickName || $t('reader.article.anonymous') }}</b>
              <span>{{ fmtDate(c.createTime, true) }}</span>
              <button v-if="canDelete(c)" class="btn small ghost" style="margin-left:auto" @click="removeComment(c)">{{ $t('common.del') }}</button>
            </div>
            <div class="comment-text">{{ c.content }}</div>
          </div>
        </div>
      </div>
      <p v-else class="muted">{{ $t('reader.article.noComments') }}</p>

      <template v-if="article.allowComment !== 0">
        <div v-if="auth.isLoggedIn()" class="comment-form">
          <textarea v-model="commentText" class="input" :placeholder="$t('reader.article.ph')" maxlength="1000"></textarea>
          <div style="text-align:right">
            <button class="btn primary" :disabled="sending || !commentText.trim()" @click="submitComment">
              {{ sending ? $t('reader.article.sending') : $t('reader.article.submit') }}
            </button>
          </div>
        </div>
        <p v-else class="muted" style="margin-top:16px">
          <router-link to="/login">{{ $t('reader.article.login') }}</router-link>{{ $t('reader.article.afterLogin') }}
        </p>
      </template>
      <p v-else class="muted" style="margin-top:16px">{{ $t('reader.article.commentsClosed') }}</p>
    </section>
  </template>
</template>

<style scoped>
.comment-avatar img { width: 100%; height: 100%; border-radius: 50%; object-fit: cover; }
.article-galleries { margin: 28px 0; }
.article-galleries h3 { margin: 0; font-size: 20px; }
.article-gallery-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr));
  gap: 24px;
  justify-items: center;
  margin-top: 14px;
}
</style>
