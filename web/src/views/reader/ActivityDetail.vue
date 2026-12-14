<script setup>
import { ref, reactive, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import { uploadImage } from '@/utils/qiniu'

const props = defineProps({ id: { type: [String, Number], required: true } })

const route = useRoute()
const router = useRouter()
const { t, locale } = useI18n()
const auth = useAuthStore()

const detail = ref(null)
const state = ref(null)
const loading = ref(true)
const notFound = ref(false)
const busy = ref('')
const uploading = ref(false)
const notice = ref('')
const form = reactive({ title: '', cover: '', link: '', content: '' })
const nowTs = ref(Date.now())
let clock = null

const activity = computed(() => (detail.value && detail.value.activity) || null)
const works = computed(() => (detail.value && detail.value.works) || [])
const phase = computed(() => (detail.value && detail.value.phase) || '')
const deadlines = computed(() => (detail.value && detail.value.deadlines) || {})
const signedUp = computed(() => !!(state.value && state.value.signedUp))
const myWork = computed(() => (state.value && state.value.work) || null)
const votedWorkId = computed(() => (state.value && state.value.voteWorkId) || 0)
const winnerId = computed(() => (detail.value && detail.value.winnerWorkId) || 0)
const loginLink = computed(() => ({ name: 'login', query: { redirect: route.fullPath } }))

const contentHtml = computed(() => (activity.value ? marked.parse(activity.value.content || '') : ''))
const isSimple = computed(() => {
  if (detail.value && detail.value.mode) return detail.value.mode === 'simple'
  return !!activity.value && activity.value.mode === 'simple'
})
const isLocked = computed(() => phase.value === 'flaked' || phase.value === 'postponed')
const stages = computed(() => (detail.value && detail.value.stages) || [])
const activityEnd = computed(
  () => (detail.value && detail.value.activityEnd) || (activity.value && activity.value.startTime) || ''
)
const startInfo = computed(() => {
  if (!activity.value || !activity.value.startTime) return null
  const d = new Date(activity.value.startTime)
  if (isNaN(d.getTime())) return null
  const p = (n) => String(n).padStart(2, '0')
  return {
    day: p(d.getDate()),
    ym: `${d.getFullYear()}.${p(d.getMonth() + 1)}`,
    weekday: d.toLocaleDateString(locale.value === 'zh' ? 'zh-CN' : 'en-US', { weekday: 'long' }),
  }
})
const signupState = computed(() => {
  const s = stages.value.find((x) => x.key === 'signup')
  if (!s) return 'closed'
  const n = nowTs.value
  if (n < new Date(s.start).getTime()) return 'upcoming'
  if (n > new Date(s.end).getTime()) return 'closed'
  return 'open'
})
const phaseLabel = computed(() => {
  const map = {
    upcoming: 'reader.activity.phaseUpcoming',
    signup: 'reader.activity.phaseSignup',
    submit: 'reader.activity.phaseSubmit',
    vote: 'reader.activity.phaseVote',
    waiting: 'reader.activity.phaseWaiting',
    ongoing: 'reader.activity.phaseOngoing',
    ended: 'reader.activity.phaseEnded',
    flaked: 'reader.activity.phaseFlaked',
    postponed: 'reader.activity.phasePostponed',
  }
  return map[phase.value] ? t(map[phase.value]) : ''
})

const STAGE_KEYS = { signup: 'stageSignup', submit: 'stageSubmit', vote: 'stageVote', event: 'stageEvent' }

function stageLabel(key) {
  return t('reader.activity.' + (STAGE_KEYS[key] || 'stageSignup'))
}

function stageState(s) {
  const n = nowTs.value
  const start = new Date(s.start).getTime()
  const end = new Date(s.end).getTime()
  if (n < start) return 'pending'
  if (n <= end) return 'active'
  return 'done'
}

function stageFill(s) {
  const n = nowTs.value
  const start = new Date(s.start).getTime()
  const end = new Date(s.end).getTime()
  if (n <= start) return 0
  if (end <= start) return n >= end ? 100 : 0
  if (n >= end) return 100
  return Math.round(((n - start) / (end - start)) * 100)
}

function isOwn(w) {
  return !!(auth.user && w.author && w.author.id === auth.user.id)
}

function workRoute(w) {
  return { name: 'reader-activity-work', params: { id: w.id } }
}

function openWork(w) {
  router.push(workRoute(w))
}

function voteLabel(w) {
  if (isLocked.value) return phaseLabel.value
  if (votedWorkId.value === w.id) return t('reader.activity.voted')
  if (!state.value || !state.value.canVote) {
    return phase.value === 'ended' ? t('reader.activity.voteClosed') : t('reader.activity.voteNotOpen')
  }
  return t('reader.activity.vote')
}

function flash(msg) {
  notice.value = msg || ''
}

async function loadState() {
  if (!auth.isLoggedIn()) {
    state.value = null
    return
  }
  try {
    state.value = await api.memberActivityState(Number(props.id))
  } catch (e) {
    state.value = null
  }
}

async function load() {
  loading.value = true
  notFound.value = false
  try {
    detail.value = await api.pubActivity(Number(props.id))
    nowTs.value = Date.now()
    if (activity.value && activity.value.title) document.title = activity.value.title
  } catch (e) {
    notFound.value = true
    detail.value = null
  } finally {
    loading.value = false
  }
  await loadState()
}

watch(
  () => myWork.value,
  (w) => {
    if (w) {
      Object.assign(form, {
        title: w.title || '',
        cover: w.cover || '',
        link: w.link || '',
        content: w.content || '',
      })
    }
  },
  { immediate: true }
)

async function signup() {
  flash('')
  busy.value = 'signup'
  try {
    await api.activitySignup(Number(props.id))
    await load()
  } catch (e) {
    flash(e.message || t('reader.activity.actionFailed'))
  } finally {
    busy.value = ''
  }
}

async function cancelSignup() {
  if (!confirm(t('reader.activity.confirmCancel'))) return
  flash('')
  busy.value = 'cancel'
  try {
    await api.activityCancelSignup(Number(props.id))
    await load()
  } catch (e) {
    flash(e.message || t('reader.activity.actionFailed'))
  } finally {
    busy.value = ''
  }
}

async function saveWork() {
  flash('')
  if (!form.title.trim()) {
    flash(t('reader.activity.needTitle'))
    return
  }
  busy.value = 'save'
  try {
    const saved = await api.activityWorkSave({
      activityId: Number(props.id),
      title: form.title.trim(),
      cover: form.cover.trim(),
      link: form.link.trim(),
      content: form.content,
    })
    // 提交成功后进入作品落地页,方便直接查看/分享完整作品
    router.push(workRoute(saved))
  } catch (e) {
    flash(e.message || t('reader.activity.saveFailed'))
  } finally {
    busy.value = ''
  }
}

async function removeWork() {
  if (!confirm(t('reader.activity.confirmRemoveWork'))) return
  flash('')
  busy.value = 'remove'
  try {
    await api.activityWorkRemove(Number(props.id))
    form.title = ''
    form.cover = ''
    form.link = ''
    form.content = ''
    await load()
  } catch (e) {
    flash(e.message || t('reader.activity.actionFailed'))
  } finally {
    busy.value = ''
  }
}

async function vote(w) {
  flash('')
  busy.value = 'vote-' + w.id
  try {
    await api.activityVote(Number(props.id), w.id)
    await load()
  } catch (e) {
    flash(e.message || t('reader.activity.actionFailed'))
  } finally {
    busy.value = ''
  }
}

async function onCover(ev) {
  const file = ev.target.files && ev.target.files[0]
  if (!file) return
  uploading.value = true
  flash('')
  try {
    form.cover = await uploadImage(file)
  } catch (e) {
    flash(e.message || t('reader.activity.uploadFailed'))
  } finally {
    uploading.value = false
    ev.target.value = ''
  }
}

onMounted(async () => {
  if (!auth.checked) await auth.fetchMe()
  await load()
  clock = setInterval(() => { nowTs.value = Date.now() }, 30000)
})

onUnmounted(() => {
  if (clock) clearInterval(clock)
})
</script>

<template>
  <router-link to="/activities" class="back-link">{{ $t('reader.activity.back') }}</router-link>

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <div v-else-if="notFound" class="empty">{{ $t('reader.activity.notFound') }}</div>

  <template v-else>
    <article class="article activity-detail">
      <div class="activity-head">
        <span class="phase-pill" :class="`phase-${phase}`">{{ phaseLabel }}</span>
        <span class="mode-tag">{{ isSimple ? $t('reader.activity.modeSimple') : $t('reader.activity.modeWork') }}</span>
        <span v-if="isLocked" class="status-stamp">{{ phaseLabel }}</span>
      </div>
      <h1 class="article-title">{{ activity.title }}</h1>
      <p v-if="activity.summary" class="muted">{{ activity.summary }}</p>

      <div v-if="startInfo" class="activity-when">
        <div class="when-cal">
          <span class="when-day">{{ startInfo.day }}</span>
          <span class="when-year">{{ startInfo.ym }}</span>
        </div>
        <div class="when-info">
          <div class="when-line">
            <span class="when-label">{{ $t('reader.activity.whenLabel') }}</span>
            <b>{{ fmtDate(activity.startTime, true) }} · {{ startInfo.weekday }}</b>
          </div>
          <div v-if="isSimple" class="when-line">
            <span class="when-label">{{ $t('reader.activity.whenEnd') }}</span>
            <b>{{ fmtDate(activityEnd, true) }}</b>
          </div>
          <div v-if="activity.location" class="when-line">
            <span class="when-label">{{ $t('reader.activity.location') }}</span>
            <b>{{ activity.location }}</b>
          </div>
        </div>
      </div>

      <div
        v-if="stages.length && !isLocked"
        class="phase-flow"
        :style="{ gridTemplateColumns: `repeat(${stages.length}, minmax(0, 1fr))` }"
      >
        <div v-for="s in stages" :key="s.key" class="phase-step" :class="stageState(s)">
          <div class="phase-track"><span class="phase-fill" :style="{ width: stageFill(s) + '%' }"></span></div>
          <div class="phase-step-name">{{ stageLabel(s.key) }}</div>
          <div class="phase-step-dates">{{ fmtDate(s.start, true) }}<br />→ {{ fmtDate(s.end, true) }}</div>
        </div>
      </div>

      <div v-if="activity.cover" class="activity-cover">
        <img :src="activity.cover" :alt="activity.title" />
      </div>
      <div class="meta-row">
        <span>{{ $t('reader.activity.signupCount', { n: detail.signupCount }) }}</span>
        <span v-if="!isSimple">{{ $t('reader.activity.workCount', { n: works.length }) }}</span>
      </div>
      <hr />
      <div class="article-content" v-html="contentHtml"></div>
    </article>

    <section class="activity-panel">
      <h2>{{ $t('reader.activity.signupTitle') }}</h2>
      <p class="muted panel-hint">{{ isSimple ? $t('reader.activity.signupHintSimple') : $t('reader.activity.signupHint') }}</p>
      <template v-if="signedUp">
        <div class="inline-actions">
          <span class="status-badge">{{ $t('reader.activity.signupDone') }}</span>
          <button
            v-if="state && state.canCancel"
            class="btn small ghost"
            :disabled="busy === 'cancel'"
            @click="cancelSignup"
          >
            {{ $t('reader.activity.cancelSignup') }}
          </button>
        </div>
      </template>
      <p v-if="isLocked" class="muted">{{ phaseLabel }}</p>
      <p v-else-if="signupState === 'upcoming'" class="muted">{{ $t('reader.activity.signupUpcoming') }}</p>
      <p v-else-if="signupState === 'closed'" class="muted">{{ $t('reader.activity.signupClosed') }}</p>
      <template v-else-if="!auth.isLoggedIn()">
        <router-link class="btn primary" :to="loginLink">{{ $t('reader.activity.loginToSignup') }}</router-link>
      </template>
      <template v-else-if="state && state.canSignup">
        <button class="btn primary" :disabled="busy === 'signup'" @click="signup">
          {{ $t('reader.activity.signup') }}
        </button>
      </template>
      <p v-else class="muted">{{ $t('reader.activity.signupClosed') }}</p>
      <p v-if="notice" class="notice">{{ notice }}</p>
    </section>

    <section v-if="!isSimple" class="activity-panel">
      <h2>{{ $t('reader.activity.worksTitle') }}</h2>
      <p v-if="!works.length" class="muted panel-hint">
        {{ signedUp ? $t('reader.activity.worksEmptySignedUp') : $t('reader.activity.worksEmpty') }}
      </p>
      <div v-else class="work-grid">
        <article
          v-for="w in works"
          :key="w.id"
          class="work-card"
          :class="{ winner: winnerId === w.id }"
          role="link"
          tabindex="0"
          @click="openWork(w)"
          @keyup.enter="openWork(w)"
        >
          <div v-if="w.cover" class="work-cover">
            <img :src="w.cover" :alt="w.title" loading="lazy" />
          </div>
          <div class="work-body">
            <div class="work-top">
              <h3><router-link :to="workRoute(w)" @click.stop>{{ w.title }}</router-link></h3>
              <span class="votes">{{ $t('reader.activity.voteCount', { n: w.votes }) }}</span>
            </div>
            <div class="work-author">
              <img v-if="w.author.headImageUri" :src="w.author.headImageUri" alt="" class="work-avatar" />
              <span v-else class="work-avatar fallback">{{ (w.author.nickName || '?').slice(0, 1) }}</span>
              <span>{{ w.author.nickName || $t('reader.members.unnamed') }}</span>
            </div>
            <p v-if="w.content" class="work-content">{{ w.content }}</p>
            <div class="work-links" @click.stop>
              <router-link :to="workRoute(w)" class="work-link">{{ $t('reader.activity.viewWorkDetail') }} →</router-link>
              <a v-if="w.link" :href="w.link" target="_blank" rel="noopener" class="work-link">
                {{ $t('reader.activity.openWork') }} ↗
              </a>
            </div>
            <div class="work-actions" @click.stop>
              <span v-if="winnerId === w.id" class="winner-badge">🏆 {{ $t('reader.activity.winner') }}</span>
              <span v-else-if="isOwn(w)" class="own-mark">{{ $t('reader.activity.ownWork') }}</span>
              <span v-else></span>
              <router-link v-if="!auth.isLoggedIn() && phase === 'vote'" class="btn small" :to="loginLink">
                {{ $t('reader.activity.loginToVote') }}
              </router-link>
              <span v-else-if="!auth.isLoggedIn()" class="muted own-mark">
                {{ isLocked ? phaseLabel : (phase === 'ended' ? $t('reader.activity.voteClosed') : $t('reader.activity.voteNotOpen')) }}
              </span>
              <button
                v-else-if="!isOwn(w)"
                class="btn small"
                :disabled="!state || !state.canVote || votedWorkId === w.id || busy === 'vote-' + w.id"
                @click="vote(w)"
              >
                {{ voteLabel(w) }}
              </button>
              <span v-else class="muted own-mark">{{ $t('reader.activity.cantVoteOwn') }}</span>
            </div>
          </div>
        </article>
      </div>
      <p v-if="phase === 'vote'" class="muted panel-hint">{{ $t('reader.activity.voteHint') }}</p>
    </section>

    <section v-if="!isSimple && !isLocked && auth.isLoggedIn() && (signedUp || (state && state.canSignup))" class="activity-panel">
      <template v-if="signedUp">
        <h2>{{ myWork ? $t('reader.activity.submitEditTitle') : $t('reader.activity.submitTitle') }}</h2>
        <p class="muted panel-hint">{{ $t('reader.activity.submitHint') }}</p>

        <template v-if="state && state.canSubmitWork">
          <div class="field">
            <label>{{ $t('reader.activity.workTitle') }}</label>
            <input v-model="form.title" class="input" maxlength="100" :placeholder="$t('reader.activity.workTitlePh')" />
          </div>
          <div class="field">
            <label>{{ $t('reader.activity.workCover') }}</label>
            <div class="cover-row">
              <input v-model="form.cover" class="input" maxlength="500" :placeholder="$t('reader.activity.workCoverPh')" />
              <label class="btn small upload-btn">
                {{ uploading ? $t('reader.activity.uploading') : $t('reader.activity.upload') }}
                <input type="file" accept="image/*" hidden @change="onCover" />
              </label>
            </div>
            <img v-if="form.cover" :src="form.cover" alt="" class="cover-preview" />
          </div>
          <div class="field">
            <label>{{ $t('reader.activity.workLink') }}</label>
            <input v-model="form.link" class="input" maxlength="500" :placeholder="$t('reader.activity.workLinkPh')" />
          </div>
          <div class="field">
            <label>{{ $t('reader.activity.workContent') }}</label>
            <textarea
              v-model="form.content"
              class="input"
              rows="5"
              maxlength="5000"
              :placeholder="$t('reader.activity.workContentPh')"
            ></textarea>
          </div>
          <div class="inline-actions">
            <button class="btn primary" :disabled="busy === 'save'" @click="saveWork">
              {{ myWork ? $t('reader.activity.updateWork') : $t('reader.activity.saveWork') }}
            </button>
            <button
              v-if="myWork && state.canRemoveWork"
              class="btn small ghost"
              :disabled="busy === 'remove'"
              @click="removeWork"
            >
              {{ $t('reader.activity.removeWork') }}
            </button>
          </div>
        </template>

        <template v-else>
          <p class="muted">{{ $t('reader.activity.submitClosed') }}</p>
          <p v-if="myWork" class="own-work-note">
            {{ $t('reader.activity.workLocked') }}「<router-link :to="workRoute(myWork)">{{ myWork.title }}</router-link>」
          </p>
        </template>
      </template>
      <template v-else>
        <h2>{{ $t('reader.activity.submitTitle') }}</h2>
        <p class="muted panel-hint">{{ $t('reader.activity.submitNeedSignup') }}</p>
      </template>
    </section>
  </template>
</template>

<style scoped>
.activity-head { display: flex; align-items: center; gap: 10px; margin-bottom: 12px; flex-wrap: wrap; }
.status-stamp {
  margin-left: auto;
  transform: rotate(8deg);
  padding: 5px 12px;
  border: 3px solid #e5484d;
  border-radius: 6px;
  color: #e5484d;
  font-size: 20px;
  font-weight: 900;
  letter-spacing: 3px;
  line-height: 1.1;
  white-space: nowrap;
  background: rgba(229, 72, 77, .08);
  box-shadow: inset 0 0 0 1px rgba(229, 72, 77, .35);
}
.phase-pill {
  display: inline-block; font-size: 12px; font-weight: 700; letter-spacing: .04em;
  padding: 4px 12px; border-radius: 999px; border: 1px solid var(--border-strong);
  color: var(--fg-soft); background: var(--card);
}
.phase-signup { color: var(--accent); border-color: var(--accent); }
.phase-submit { color: var(--accent-2); border-color: var(--accent-2); }
.phase-vote { color: #fff; background: var(--accent); border-color: var(--accent); }
.phase-ongoing { color: #fff; background: var(--accent-2); border-color: var(--accent-2); }
.phase-ended { opacity: .7; }
.mode-tag {
  font-size: 11px; color: var(--muted); border: 1px dashed var(--border-strong);
  border-radius: 999px; padding: 2px 9px;
}
.activity-when {
  display: flex; align-items: center; gap: 16px; flex-wrap: wrap;
  margin: 18px 0 14px; padding: 14px 18px;
  background: var(--card); border: 1px solid var(--border); border-radius: 14px;
}
.when-cal {
  display: flex; flex-direction: column; align-items: center; justify-content: center;
  min-width: 66px; padding: 7px 10px; border-radius: 12px;
  background: linear-gradient(135deg, var(--accent), var(--accent-2)); color: #fff;
}
.when-day { font-size: 26px; font-weight: 900; line-height: 1.05; }
.when-year { font-size: 11px; opacity: .92; }
.when-info { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.when-line { display: flex; gap: 10px; font-size: 14px; color: var(--fg-soft); }
.when-label { color: var(--muted); min-width: 62px; flex: 0 0 auto; }
.phase-flow { display: grid; gap: 12px; margin: 0 0 6px; }
.phase-step { min-width: 0; }
.phase-track { height: 6px; border-radius: 999px; background: rgba(130,130,200,.16); overflow: hidden; }
.phase-fill {
  display: block; height: 100%; border-radius: 999px;
  background: linear-gradient(90deg, var(--accent), var(--accent-2));
  transition: width .3s ease;
}
.phase-step-name { margin-top: 8px; font-size: 13px; font-weight: 700; color: var(--muted); }
.phase-step-dates { font-size: 11px; color: var(--muted); line-height: 1.5; }
.phase-step.active .phase-step-name { color: var(--accent); }
.phase-step.done .phase-step-name { color: var(--fg-soft); }
.phase-step.pending { opacity: .62; }
.activity-cover img {
  width: 100%; max-height: 420px; object-fit: cover; border-radius: 14px; margin: 18px 0 10px;
}
.meta-row { display: flex; flex-wrap: wrap; gap: 16px; font-size: 13px; color: var(--muted); margin-top: 10px; }
.activity-panel {
  margin-top: 26px; background: var(--card); border: 1px solid var(--border);
  border-radius: var(--radius); padding: 24px 28px; box-shadow: var(--shadow);
}
.activity-panel h2 { margin: 0 0 8px; font-size: 20px; }
.panel-hint { margin-top: 0; }
.inline-actions { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.status-badge {
  display: inline-block; padding: 5px 14px; border-radius: 999px; font-size: 13px;
  color: var(--accent); border: 1px solid var(--accent); background: rgba(130,130,200,.10);
}
.notice { color: var(--accent); font-size: 13px; margin: 12px 0 0; }
.work-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 14px; margin-top: 16px; }
.work-card {
  display: flex; flex-direction: column; border: 1px solid var(--border);
  border-radius: 14px; overflow: hidden; background: var(--bg-soft, var(--card));
  cursor: pointer;
}
.work-card.winner { border-color: var(--accent); box-shadow: 0 0 0 1px var(--accent), var(--shadow); }
.work-cover img { width: 100%; height: 150px; object-fit: cover; display: block; }
.work-body { display: flex; flex-direction: column; gap: 8px; padding: 14px 16px; flex: 1; }
.work-top { display: flex; justify-content: space-between; gap: 10px; align-items: baseline; }
.work-top h3 { margin: 0; font-size: 16px; line-height: 1.35; }
.work-top h3 a { color: inherit; text-decoration: none; }
.work-top h3 a:hover { color: var(--accent); }
.work-links { display: flex; gap: 12px; flex-wrap: wrap; }
.votes { color: var(--accent); font-weight: 700; white-space: nowrap; font-size: 13px; }
.work-author { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--muted); }
.work-avatar { width: 26px; height: 26px; border-radius: 50%; object-fit: cover; }
.work-avatar.fallback {
  display: inline-flex; align-items: center; justify-content: center;
  background: rgba(130,130,200,.18); color: var(--accent); font-size: 12px; font-weight: 700;
}
.work-content {
  margin: 0; color: var(--fg-soft); font-size: 14px; line-height: 1.55;
  white-space: pre-wrap; word-break: break-word; max-height: 120px; overflow: auto;
}
.work-link { font-size: 13px; color: var(--accent); }
.work-actions {
  margin-top: auto; padding-top: 10px; display: flex; justify-content: space-between;
  align-items: center; gap: 8px; flex-wrap: wrap;
}
.winner-badge { color: var(--accent); font-weight: 700; font-size: 13px; }
.own-mark { font-size: 12px; color: var(--muted); }
.cover-row { display: flex; gap: 8px; align-items: center; }
.upload-btn { display: inline-flex; align-items: center; cursor: pointer; white-space: nowrap; }
.cover-preview { margin-top: 10px; max-width: 220px; border-radius: 8px; display: block; }
.own-work-note { color: var(--fg-soft); font-size: 14px; margin: 6px 0 0; }

@media (max-width: 640px) {
  .activity-when { gap: 12px; padding: 12px 14px; }
  .when-label { min-width: 56px; }
  .phase-flow { grid-template-columns: 1fr !important; gap: 14px; }
}
</style>
