<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { marked } from 'marked'
import api from '@/api'
import { fmtDate } from '@/utils/format'
import WaveDivider from '@/components/WaveDivider.vue'

const { t } = useI18n()
const router = useRouter()
const list = ref([])
const loading = ref(true)
const now = ref(Date.now())
let clock = null

const UPCOMING_PHASES = ['upcoming', 'waiting']
const ONGOING_PHASES = ['signup', 'submit', 'vote', 'ongoing']
const upcoming = computed(() =>
  list.value
    .filter((a) => UPCOMING_PHASES.includes(a.phase))
    .sort((a, b) => new Date(a.startTime) - new Date(b.startTime))
)
const ongoing = computed(() =>
  list.value
    .filter((a) => ONGOING_PHASES.includes(a.phase))
    .sort((a, b) => nextEnd(a) - nextEnd(b))
)
const past = computed(() =>
  list.value
    .filter((a) => ['ended', 'flaked', 'postponed'].includes(a.phase))
    .sort((a, b) => new Date(b.startTime) - new Date(a.startTime))
)

function nextEnd(a) {
  const stages = a.stages || []
  const n = now.value
  for (const s of stages) {
    const end = new Date(s.end).getTime()
    if (end >= n) return end
  }
  return Infinity
}

const PHASE_KEYS = {
  upcoming: 'phaseUpcoming',
  signup: 'phaseSignup',
  submit: 'phaseSubmit',
  vote: 'phaseVote',
  waiting: 'phaseWaiting',
  ongoing: 'phaseOngoing',
  ended: 'phaseEnded',
  flaked: 'phaseFlaked',
  postponed: 'phasePostponed',
}
const STAGE_KEYS = { signup: 'stageSignup', submit: 'stageSubmit', vote: 'stageVote', event: 'stageEvent' }

function phaseLabel(p) {
  return t('reader.activity.' + (PHASE_KEYS[p] || 'phaseEnded'))
}

function stageLabel(key) {
  return t('reader.activity.' + (STAGE_KEYS[key] || 'stageSignup'))
}

function isLocked(a) {
  return a.phase === 'flaked' || a.phase === 'postponed'
}

function openActivity(a) {
  router.push(`/activity/${a.id}`)
}

function stageState(s) {
  const n = now.value
  const start = new Date(s.start).getTime()
  const end = new Date(s.end).getTime()
  if (n < start) return 'pending'
  if (n <= end) return 'active'
  return 'done'
}

function stageFill(s) {
  const n = now.value
  const start = new Date(s.start).getTime()
  const end = new Date(s.end).getTime()
  if (n <= start) return 0
  if (end <= start) return n >= end ? 100 : 0
  if (n >= end) return 100
  return Math.round(((n - start) / (end - start)) * 100)
}

// 时间轴左右两列:按顺序交替放进左/右列,右列整体下移形成拉链式错位
function splitColumns(items) {
  const left = []
  const right = []
  items.forEach((a, i) => (i % 2 ? right : left).push(a))
  return [left, right]
}
const upcomingCols = computed(() => splitColumns(upcoming.value))
const ongoingCols = computed(() => splitColumns(ongoing.value))
const pastCols = computed(() => splitColumns(past.value))

// 卡片只放正文预览,过长时截断并渐隐,完整内容进详情页
function isLongContent(a) {
  return (a.content || '').length > 200
}

function contentHtml(a) {
  if (!a.content) return ''
  // 活动正文按 Markdown 渲染(仅管理员可编辑)
  return marked.parse(a.content)
}

onMounted(async () => {
  try {
    list.value = (await api.pubActivities()) || []
  } catch (e) {
    list.value = []
  } finally {
    loading.value = false
  }
  clock = setInterval(() => { now.value = Date.now() }, 30000)
})

onUnmounted(() => {
  if (clock) clearInterval(clock)
})
</script>

<template>
  <section class="timeline-hero">
    <h1 class="timeline-title">{{ $t('reader.activities.title') }}</h1>
    <p class="timeline-sub">{{ $t('reader.activities.sub') }}</p>
  </section>

  <WaveDivider />

  <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
  <template v-else>
    <div class="timeline-groups">
    <section v-if="upcoming.length" class="timeline-group group-upcoming">
      <h2 class="timeline-group-title">{{ $t('reader.activities.upcoming') }}</h2>
      <div class="timeline">
        <div
          v-for="(col, ci) in upcomingCols"
          :key="ci"
          class="timeline-col"
          :class="{ right: ci === 1 }"
        >
          <article
            v-for="(a, i) in col"
            :key="a.id"
            class="timeline-item upcoming"
            :style="{ '--order': i * 2 + ci }"
          >
            <div
              class="timeline-card tape"
              role="link"
              tabindex="0"
              @click="openActivity(a)"
              @keyup.enter="openActivity(a)"
            >
              <span v-if="isLocked(a)" class="status-stamp">{{ phaseLabel(a.phase) }}</span>
              <div class="timeline-top">
                <span class="timeline-date">{{ $t('reader.activity.whenLabel') }} · {{ fmtDate(a.startTime, true) }}</span>
                <span v-if="!isLocked(a)" class="phase-pill" :class="'phase-' + a.phase">{{ phaseLabel(a.phase) }}</span>
              </div>
              <div v-if="a.mode === 'simple'" class="timeline-mode">{{ $t('reader.activities.modeSimple') }}</div>
              <div v-if="!isLocked(a) && a.stages && a.stages.length" class="timeline-flow">
                <div class="mini-track">
                  <span v-for="s in a.stages" :key="s.key" class="mini-seg">
                    <i :style="{ width: stageFill(s) + '%' }"></i>
                  </span>
                </div>
                <div class="mini-stages">
                  <span v-for="s in a.stages" :key="s.key" class="mini-stage" :class="stageState(s)">
                    {{ stageLabel(s.key) }} {{ fmtDate(s.end) }}
                  </span>
                </div>
              </div>
              <div v-if="a.cover" class="polaroid timeline-cover">
                <img :src="a.cover" :alt="a.title" loading="lazy" />
              </div>
              <h3>{{ a.title }}</h3>
              <div v-if="a.location" class="timeline-meta">📍 {{ a.location }}</div>
              <p v-if="a.summary" class="timeline-summary">{{ a.summary }}</p>
              <div v-if="a.content" class="timeline-content" :class="{ clamped: isLongContent(a) }" v-html="contentHtml(a)"></div>
              <router-link class="btn small ghost timeline-more" :to="`/activity/${a.id}`" @click.stop>
                {{ $t('reader.activities.more') }}
              </router-link>
            </div>
          </article>
        </div>
      </div>
    </section>

    <section v-if="ongoing.length" class="timeline-group group-ongoing">
      <h2 class="timeline-group-title">{{ $t('reader.activities.ongoing') }}</h2>
      <div class="timeline">
        <div
          v-for="(col, ci) in ongoingCols"
          :key="ci"
          class="timeline-col"
          :class="{ right: ci === 1 }"
        >
          <article
            v-for="(a, i) in col"
            :key="a.id"
            class="timeline-item ongoing"
            :style="{ '--order': i * 2 + ci }"
          >
            <div
              class="timeline-card tape"
              role="link"
              tabindex="0"
              @click="openActivity(a)"
              @keyup.enter="openActivity(a)"
            >
              <span v-if="isLocked(a)" class="status-stamp">{{ phaseLabel(a.phase) }}</span>
              <div class="timeline-top">
                <span class="timeline-date">{{ $t('reader.activity.whenLabel') }} · {{ fmtDate(a.startTime, true) }}</span>
                <span v-if="!isLocked(a)" class="phase-pill" :class="'phase-' + a.phase">{{ phaseLabel(a.phase) }}</span>
              </div>
              <div v-if="a.mode === 'simple'" class="timeline-mode">{{ $t('reader.activities.modeSimple') }}</div>
              <div v-if="!isLocked(a) && a.stages && a.stages.length" class="timeline-flow">
                <div class="mini-track">
                  <span v-for="s in a.stages" :key="s.key" class="mini-seg">
                    <i :style="{ width: stageFill(s) + '%' }"></i>
                  </span>
                </div>
                <div class="mini-stages">
                  <span v-for="s in a.stages" :key="s.key" class="mini-stage" :class="stageState(s)">
                    {{ stageLabel(s.key) }} {{ fmtDate(s.end) }}
                  </span>
                </div>
              </div>
              <div v-if="a.cover" class="polaroid timeline-cover">
                <img :src="a.cover" :alt="a.title" loading="lazy" />
              </div>
              <h3>{{ a.title }}</h3>
              <div v-if="a.location" class="timeline-meta">📍 {{ a.location }}</div>
              <p v-if="a.summary" class="timeline-summary">{{ a.summary }}</p>
              <div v-if="a.content" class="timeline-content" :class="{ clamped: isLongContent(a) }" v-html="contentHtml(a)"></div>
              <router-link class="btn small ghost timeline-more" :to="`/activity/${a.id}`" @click.stop>
                {{ $t('reader.activities.more') }}
              </router-link>
            </div>
          </article>
        </div>
      </div>
    </section>

    <section v-if="past.length" class="timeline-group group-past">
      <h2 class="timeline-group-title">{{ $t('reader.activities.past') }}</h2>
      <div class="timeline">
        <div
          v-for="(col, ci) in pastCols"
          :key="ci"
          class="timeline-col"
          :class="{ right: ci === 1 }"
        >
          <article
            v-for="(a, i) in col"
            :key="a.id"
            class="timeline-item"
            :style="{ '--order': i * 2 + ci }"
          >
            <div
              class="timeline-card tape"
              role="link"
              tabindex="0"
              @click="openActivity(a)"
              @keyup.enter="openActivity(a)"
            >
              <span v-if="isLocked(a)" class="status-stamp">{{ phaseLabel(a.phase) }}</span>
              <div class="timeline-top">
                <span class="timeline-date">{{ $t('reader.activity.whenLabel') }} · {{ fmtDate(a.startTime, true) }}</span>
                <span v-if="!isLocked(a)" class="phase-pill" :class="'phase-' + a.phase">{{ phaseLabel(a.phase) }}</span>
              </div>
              <div v-if="a.mode === 'simple'" class="timeline-mode">{{ $t('reader.activities.modeSimple') }}</div>
              <div v-if="!isLocked(a) && a.stages && a.stages.length" class="timeline-flow">
                <div class="mini-track">
                  <span v-for="s in a.stages" :key="s.key" class="mini-seg">
                    <i :style="{ width: stageFill(s) + '%' }"></i>
                  </span>
                </div>
                <div class="mini-stages">
                  <span v-for="s in a.stages" :key="s.key" class="mini-stage" :class="stageState(s)">
                    {{ stageLabel(s.key) }} {{ fmtDate(s.end) }}
                  </span>
                </div>
              </div>
              <div v-if="a.cover" class="polaroid timeline-cover">
                <img :src="a.cover" :alt="a.title" loading="lazy" />
              </div>
              <h3>{{ a.title }}</h3>
              <div v-if="a.location" class="timeline-meta">📍 {{ a.location }}</div>
              <p v-if="a.summary" class="timeline-summary">{{ a.summary }}</p>
              <div v-if="a.content" class="timeline-content" :class="{ clamped: isLongContent(a) }" v-html="contentHtml(a)"></div>
              <router-link class="btn small ghost timeline-more" :to="`/activity/${a.id}`" @click.stop>
                {{ $t('reader.activities.more') }}
              </router-link>
            </div>
          </article>
        </div>
      </div>
    </section>

    <p v-if="!upcoming.length && !ongoing.length && !past.length" class="empty group-empty">
      {{ $t('reader.activities.empty') }}
    </p>
    </div>
  </template>
</template>

<style scoped>
.timeline-card { cursor: pointer; }
.status-stamp {
  position: absolute;
  top: 12px;
  right: 14px;
  z-index: 3;
  transform: rotate(8deg);
  padding: 6px 12px;
  border: 3px solid #e5484d;
  border-radius: 6px;
  color: #e5484d;
  font-size: 22px;
  font-weight: 900;
  letter-spacing: 3px;
  line-height: 1.1;
  white-space: nowrap;
  background: rgba(229, 72, 77, .08);
  box-shadow: inset 0 0 0 1px rgba(229, 72, 77, .35);
  pointer-events: none;
}
.timeline-more { margin-top: 10px; }
.timeline-groups { display: flex; flex-direction: column; }
.group-ongoing { order: 1; }
.group-upcoming { order: 2; }
.group-past { order: 3; }
.group-empty { order: 4; }
.timeline-groups .timeline-group { margin-top: 26px; }
.timeline-top { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-bottom: 8px; }
.timeline-top .timeline-date { margin-bottom: 0; color: var(--fg-soft); font-weight: 700; }
.phase-pill {
  font-size: 11px; padding: 2px 9px; border-radius: 999px;
  border: 1px solid var(--border-strong); color: var(--fg-soft); white-space: nowrap;
}
.phase-signup { color: var(--accent); border-color: var(--accent); }
.phase-submit { color: var(--accent-2); border-color: var(--accent-2); }
.phase-vote { color: #fff; background: var(--accent); border-color: var(--accent); }
.phase-ongoing { color: #fff; background: var(--accent-2); border-color: var(--accent-2); }
.phase-ended { opacity: .65; }
.timeline-mode {
  display: inline-block; font-size: 11px; color: var(--muted);
  border: 1px dashed var(--border-strong); border-radius: 999px;
  padding: 1px 8px; margin-bottom: 8px;
}
.timeline-flow { margin: 0 0 10px; }
.mini-track { display: flex; gap: 3px; height: 5px; }
.mini-seg { flex: 1; border-radius: 999px; background: rgba(130,130,200,.16); overflow: hidden; }
.mini-seg i {
  display: block; height: 100%; border-radius: 999px;
  background: linear-gradient(90deg, var(--accent), var(--accent-2));
}
.mini-stages { display: flex; flex-wrap: wrap; gap: 4px 12px; margin-top: 6px; font-size: 11px; color: var(--muted); }
.mini-stage.done { opacity: .55; }
.mini-stage.active { color: var(--accent); font-weight: 700; }
.timeline-item.ongoing .timeline-card {
  box-shadow: 0 0 0 1px var(--accent-2), var(--shadow-hover);
}
</style>
