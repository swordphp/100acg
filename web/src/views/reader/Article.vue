<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import { marked } from 'marked'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import GalleryFanCard from '@/components/GalleryFanCard.vue'

const props = defineProps({ id: { type: [String, Number], required: true } })

const { t } = useI18n()
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const article = ref(null)
const tags = ref([])
const album = ref(null)
const galleries = ref([])
const comments = ref([])
const commentText = ref('')
const sending = ref(false)
const loading = ref(true)
const notFound = ref(false)

// 文章互动:点赞 / 点踩 / 礼物。计数与名单由文章详情接口一并返回。
const reactions = ref(null)
const reacting = ref(false)
const gifting = ref(false)
const giftOpen = ref(false)

const GIFTS = [
  { type: 'flower', emoji: '🌸', labelKey: 'reader.article.giftFlower' },
  { type: 'cake', emoji: '🍰', labelKey: 'reader.article.giftCake' },
  { type: 'beer', emoji: '🍺', labelKey: 'reader.article.giftBeer' },
  { type: 'star', emoji: '⭐', labelKey: 'reader.article.giftStar' },
  { type: 'heart', emoji: '💖', labelKey: 'reader.article.giftHeart' },
  { type: 'crown', emoji: '👑', labelKey: 'reader.article.giftCrown' },
]
const giftEmoji = Object.fromEntries(GIFTS.map((g) => [g.type, g.emoji]))

function goLogin() {
  router.push({ name: 'login', query: { redirect: route.fullPath } })
}

function giftSummary(u) {
  return (u.gifts || []).map((g) => `${giftEmoji[g.type] || '🎁'}×${g.count}`).join(' ')
}

async function react(kind) {
  if (!auth.isLoggedIn()) {
    goLogin()
    return
  }
  if (reacting.value || !reactions.value) return
  const next = reactions.value.myReaction === kind ? '' : kind
  reacting.value = true
  try {
    reactions.value = await api.articleReact(Number(props.id), next)
  } catch (e) {
    if (e.errNo === 401) {
      auth.user = null
      goLogin()
      return
    }
    alert(e.message || t('reader.article.reactFailed'))
  } finally {
    reacting.value = false
  }
}

async function sendGift(type) {
  if (!auth.isLoggedIn()) {
    goLogin()
    return
  }
  if (gifting.value || !reactions.value) return
  gifting.value = true
  try {
    reactions.value = await api.articleGift(Number(props.id), type)
    giftOpen.value = false
  } catch (e) {
    if (e.errNo === 401) {
      auth.user = null
      goLogin()
      return
    }
    alert(e.message || t('reader.article.giftFailed'))
  } finally {
    gifting.value = false
  }
}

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
  giftOpen.value = false
  try {
    const data = await api.pubArticleInfo(id)
    article.value = data.articleInfo
    tags.value = data.tags || []
    album.value = data.album && data.album.id ? data.album : null
    galleries.value = data.galleries || []
    reactions.value = data.reactions || null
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
    <div class="article-shell">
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

    <aside v-if="reactions" class="reaction-rail">
      <button
        type="button"
        class="reaction-btn"
        :class="{ on: reactions.myReaction === 'like' }"
        :disabled="reacting"
        :title="$t('reader.article.like')"
        @click="react('like')"
      >
        <span class="reaction-ico">👍</span>
        <span class="reaction-num">{{ reactions.likeCount }}</span>
      </button>
      <button
        type="button"
        class="reaction-btn"
        :class="{ on: reactions.myReaction === 'dislike' }"
        :disabled="reacting"
        :title="$t('reader.article.dislike')"
        @click="react('dislike')"
      >
        <span class="reaction-ico">👎</span>
        <span class="reaction-num">{{ reactions.dislikeCount }}</span>
      </button>
      <div class="gift-wrap">
        <button
          type="button"
          class="reaction-btn"
          :class="{ on: giftOpen }"
          :disabled="gifting"
          :title="$t('reader.article.gift')"
          @click="giftOpen = !giftOpen"
        >
          <span class="reaction-ico">🎁</span>
          <span class="reaction-num">{{ reactions.giftCount }}</span>
        </button>
        <div v-if="giftOpen" class="gift-pop">
          <p class="gift-pop-title">{{ $t('reader.article.giftPick') }}</p>
          <div class="gift-options">
            <button
              v-for="g in GIFTS"
              :key="g.type"
              type="button"
              class="gift-option"
              :disabled="gifting"
              @click="sendGift(g.type)"
            >
              <span class="gift-emoji">{{ g.emoji }}</span>
              <span class="gift-name">{{ $t(g.labelKey) }}</span>
            </button>
          </div>
        </div>
      </div>
    </aside>
    </div>

    <section v-if="reactions && (reactions.likeCount || reactions.giftCount)" class="article-interactions">
      <h3>{{ $t('reader.article.interactions') }}</h3>
      <div v-if="reactions.likers.length" class="interaction-block">
        <div class="interaction-label">👍 {{ $t('reader.article.likers', { n: reactions.likeCount }) }}</div>
        <div class="interaction-people">
          <div v-for="u in reactions.likers" :key="'like-' + u.id" class="interaction-person">
            <span class="ip-avatar">
              <img v-if="u.headImageUri" :src="u.headImageUri" alt="" />
              <span v-else>{{ (u.nickName || '?').slice(0, 1) }}</span>
            </span>
            <span class="ip-name">{{ u.nickName }}</span>
          </div>
          <span v-if="reactions.likeCount > reactions.likers.length" class="interaction-more">
            {{ $t('reader.article.morePeople', { n: reactions.likeCount - reactions.likers.length }) }}
          </span>
        </div>
      </div>
      <div v-if="reactions.gifters.length" class="interaction-block">
        <div class="interaction-label">🎁 {{ $t('reader.article.giftsReceived', { n: reactions.giftCount }) }}</div>
        <div class="interaction-people">
          <div v-for="u in reactions.gifters" :key="'gift-' + u.id" class="interaction-person">
            <span class="ip-avatar">
              <img v-if="u.headImageUri" :src="u.headImageUri" alt="" />
              <span v-else>{{ (u.nickName || '?').slice(0, 1) }}</span>
            </span>
            <span class="ip-name">{{ u.nickName }}</span>
            <span class="ip-gift">{{ giftSummary(u) }}</span>
          </div>
          <span v-if="reactions.gifterTotal > reactions.gifters.length" class="interaction-more">
            {{ $t('reader.article.morePeople', { n: reactions.gifterTotal - reactions.gifters.length }) }}
          </span>
        </div>
      </div>
    </section>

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
    <div v-if="reactions" class="reaction-spacer" aria-hidden="true"></div>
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

/* ===== 文章互动操作条(悬浮在视口右侧、垂直居中,不随页面滚动) ===== */
.article-shell { position: relative; }
.reaction-rail {
  position: fixed;
  right: max(12px, calc(50vw - 570px));
  top: 50%;
  transform: translateY(-50%);
  width: 56px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  z-index: 40;
}
.reaction-btn {
  width: 56px;
  padding: 10px 0 8px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  font-family: inherit;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--card);
  color: var(--fg-soft);
  cursor: pointer;
  box-shadow: var(--shadow);
  backdrop-filter: blur(10px);
  transition: border-color .15s ease, color .15s ease, transform .15s ease;
}
.reaction-btn:hover { border-color: var(--accent); color: var(--accent); transform: translateY(-2px); }
.reaction-btn.on { border-color: var(--accent); color: var(--accent); background: rgba(255, 46, 136, .14); }
.reaction-btn[disabled] { opacity: .6; cursor: default; }
.reaction-ico { font-size: 20px; line-height: 1.1; }
.reaction-num { font-size: 12px; font-weight: 700; }
.gift-wrap { position: relative; }
.gift-pop {
  position: absolute;
  right: calc(100% + 12px);
  top: 50%;
  transform: translateY(-50%);
  width: 252px;
  padding: 14px;
  background: var(--card-solid);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: var(--shadow-hover);
  z-index: 30;
}
.gift-pop-title { margin: 0 0 10px; font-size: 13px; color: var(--muted); }
.gift-options { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
.gift-option {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 8px 4px;
  border-radius: 10px;
  font-family: inherit;
  border: 1px solid var(--border);
  background: var(--bg-2);
  color: var(--fg-soft);
  cursor: pointer;
  transition: border-color .15s ease, transform .15s ease;
}
.gift-option:hover { border-color: var(--accent); transform: translateY(-2px); }
.gift-option[disabled] { opacity: .6; cursor: default; }
.gift-emoji { font-size: 22px; line-height: 1.2; }
.gift-name { font-size: 12px; }

/* ===== 底部互动名单(只展示点赞的人与送礼的人) ===== */
.article-interactions {
  margin-top: 26px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 24px 30px;
  box-shadow: var(--shadow);
}
.article-interactions h3 { margin: 0 0 16px; font-size: 18px; }
.interaction-block + .interaction-block { margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--border); }
.interaction-label { font-size: 14px; color: var(--fg-soft); margin-bottom: 10px; }
.interaction-people { display: flex; flex-wrap: wrap; gap: 8px 12px; }
.interaction-person {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px 4px 4px;
  border-radius: 999px;
  background: rgba(130, 130, 200, .12);
  font-size: 13px;
  color: var(--fg-soft);
}
.ip-avatar {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  overflow: hidden;
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  color: #fff;
  font-size: 12px;
  font-weight: 700;
}
.ip-avatar img { width: 100%; height: 100%; object-fit: cover; }
.ip-gift { color: var(--accent); }
.interaction-more { align-self: center; font-size: 13px; color: var(--muted); }

.reaction-spacer { display: none; }

@media (max-width: 1180px) {
  .reaction-rail {
    right: auto;
    left: 50%;
    top: auto;
    bottom: 16px;
    transform: translateX(-50%);
    width: auto;
    flex-direction: row;
    justify-content: center;
    gap: 8px;
    padding: 6px 10px;
    background: var(--card-solid);
    border: 1px solid var(--border);
    border-radius: 999px;
    box-shadow: var(--shadow);
    backdrop-filter: blur(12px);
  }
  .reaction-btn {
    width: auto;
    flex-direction: row;
    gap: 6px;
    padding: 8px 16px;
    border-radius: 999px;
    box-shadow: none;
  }
  .gift-pop {
    right: auto;
    left: 50%;
    top: auto;
    bottom: calc(100% + 10px);
    transform: translateX(-50%);
  }
  .reaction-spacer { display: block; height: 78px; }
}
@media (max-width: 640px) {
  .article-interactions { padding: 20px 18px; }
}

</style>
