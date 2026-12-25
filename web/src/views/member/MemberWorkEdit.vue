<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { useAuthStore } from '@/stores/auth'
import { uploadImage, uploadAudio } from '@/utils/qiniu'

const props = defineProps({ id: { type: [String, Number], default: 0 } })
const router = useRouter()
const { t } = useI18n()
const auth = useAuthStore()

const isEdit = computed(() => Number(props.id) > 0)
const loading = ref(false)
const saving = ref(false)
const members = ref([])
const audioUploading = ref(false)
const audioProgress = ref(0)
const imageUploading = ref(false)
const coverUploading = ref(false)
const msg = ref('')

const f = reactive({
  id: 0,
  title: '',
  type: 'images',
  description: '',
  cover: '',
  audioUrl: '',
  videoUrl: '',
  images: [],
  guarantorId: 0,
  status: '',
})

const myId = computed(() => (auth.user && auth.user.id) || 0)
const otherMembers = computed(() => members.value.filter((m) => m.id !== myId.value))

const TYPES = [
  { value: 'audio', key: 'work.typeAudio', icon: '🎵' },
  { value: 'video', key: 'work.typeVideo', icon: '🎬' },
  { value: 'images', key: 'work.typeImages', icon: '🖼' },
]

function coverPreview() {
  return f.cover || (f.images.length ? f.images[0] : '')
}

async function load() {
  try {
    members.value = (await api.pubMembers()) || []
  } catch (e) {
    members.value = []
  }
  if (!isEdit.value) return
  loading.value = true
  try {
    const data = await api.memberWorkEdit(props.id)
    const w = (data && data.work) || {}
    f.id = w.id || Number(props.id)
    f.title = w.title || ''
    f.type = w.type || 'images'
    f.description = w.description || ''
    f.cover = w.cover || ''
    f.audioUrl = w.audioUrl || ''
    f.videoUrl = w.videoUrl || ''
    f.images = Array.isArray(w.images) ? [...w.images] : []
    f.guarantorId = w.guarantorId || 0
    f.status = w.status || 'pending'
  } catch (e) {
    msg.value = e.message || t('common.loadFailed')
  } finally {
    loading.value = false
  }
}

async function onAudioFile(ev) {
  const file = ev.target.files && ev.target.files[0]
  ev.target.value = ''
  if (!file) return
  audioUploading.value = true
  audioProgress.value = 0
  msg.value = ''
  try {
    f.audioUrl = await uploadAudio(file, (p) => { audioProgress.value = Math.round(p * 100) })
  } catch (e) {
    msg.value = e.message || t('article.uploadFailed')
  } finally {
    audioUploading.value = false
  }
}

async function onCoverFile(ev) {
  const file = ev.target.files && ev.target.files[0]
  ev.target.value = ''
  if (!file) return
  coverUploading.value = true
  msg.value = ''
  try {
    f.cover = await uploadImage(file)
  } catch (e) {
    msg.value = e.message || t('article.uploadFailed')
  } finally {
    coverUploading.value = false
  }
}

async function onImageFiles(ev) {
  const files = Array.from(ev.target.files || [])
  ev.target.value = ''
  if (!files.length) return
  imageUploading.value = true
  msg.value = ''
  try {
    for (const file of files) {
      if (f.images.length >= 30) break
      const url = await uploadImage(file)
      if (url) f.images.push(url)
    }
  } catch (e) {
    msg.value = e.message || t('article.uploadFailed')
  } finally {
    imageUploading.value = false
  }
}

function removeImage(i) {
  f.images.splice(i, 1)
}

async function save(selfApprove = false) {
  msg.value = ''
  if (!f.title.trim()) { msg.value = t('work.needTitle'); return }
  if (f.type === 'audio' && !f.audioUrl) { msg.value = t('work.needAudio'); return }
  if (f.type === 'video' && !f.videoUrl.trim()) { msg.value = t('work.needVideo'); return }
  if (f.type === 'images' && !f.images.length) { msg.value = t('work.needImages'); return }
  const gid = selfApprove ? myId.value : Number(f.guarantorId || 0)
  saving.value = true
  try {
    await api.memberWorkSave({
      id: f.id || 0,
      title: f.title,
      type: f.type,
      description: f.description,
      cover: f.cover,
      audioUrl: f.type === 'audio' ? f.audioUrl : '',
      videoUrl: f.type === 'video' ? f.videoUrl.trim() : '',
      images: JSON.stringify(f.type === 'images' ? f.images : []),
      guarantorId: gid,
      selfApprove: selfApprove ? '1' : '0',
    })
    if (selfApprove) {
      alert(t('work.savedSelf'))
    } else if (gid > 0) {
      alert(t('work.savedGuarantor'))
    } else {
      alert(t('work.savedAdmin'))
    }
    router.push({ name: 'member-works' })
  } catch (e) {
    msg.value = e.message || t('common.saveFailed')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="work-edit">
    <div class="section-head">
      <h2>{{ isEdit ? $t('work.editTitle') : $t('work.write') }}</h2>
      <router-link class="btn" to="/member/works">{{ $t('common.back') }}</router-link>
    </div>

    <div class="panel">
      <div v-if="loading" class="empty">{{ $t('common.loading') }}</div>
      <template v-else>
      <p v-if="f.status === 'approved' && isEdit" class="notice-hint">{{ $t('work.resubmitHint') }}</p>

      <div class="field">
        <label>{{ $t('work.type') }}</label>
        <div class="type-picker">
          <label v-for="tp in TYPES" :key="tp.value" class="type-option" :class="{ on: f.type === tp.value }">
            <input v-model="f.type" type="radio" name="work-type" :value="tp.value" />
            <span class="type-icon">{{ tp.icon }}</span>
            <span>{{ $t(tp.key) }}</span>
          </label>
        </div>
      </div>

      <div class="field">
        <label>{{ $t('work.title') }}</label>
        <input v-model="f.title" class="input" maxlength="200" :placeholder="$t('work.titlePh')" />
      </div>

      <div class="field">
        <label>{{ $t('work.description') }}</label>
        <textarea v-model="f.description" class="input" rows="4" maxlength="5000" :placeholder="$t('work.descriptionPh')"></textarea>
      </div>

      <div v-if="f.type === 'audio'" class="field">
        <label>{{ $t('work.audioFile') }}</label>
        <div class="upload-row">
          <label class="btn small">
            {{ audioUploading ? $t('work.uploading') : $t('work.chooseAudio') }}
            <input type="file" accept="audio/*" hidden :disabled="audioUploading" @change="onAudioFile" />
          </label>
          <span v-if="audioUploading" class="muted">{{ audioProgress }}%</span>
          <span v-else-if="f.audioUrl" class="muted">{{ $t('work.audioReady') }}</span>
        </div>
        <audio v-if="f.audioUrl" controls preload="metadata" :src="f.audioUrl" class="audio-preview"></audio>
      </div>

      <div v-if="f.type === 'video'" class="field">
        <label>{{ $t('work.videoUrl') }}</label>
        <input v-model="f.videoUrl" class="input" placeholder="https://www.bilibili.com/video/BV..." />
        <span class="muted">{{ $t('work.videoHint') }}</span>
      </div>

      <div v-if="f.type === 'images'" class="field">
        <label>{{ $t('work.images') }}</label>
        <div class="upload-row">
          <label class="btn small">
            {{ imageUploading ? $t('work.uploading') : $t('work.addImages') }}
            <input type="file" accept="image/*" multiple hidden :disabled="imageUploading" @change="onImageFiles" />
          </label>
          <span class="muted">{{ f.images.length }} / 30</span>
        </div>
        <div v-if="f.images.length" class="image-thumbs">
          <div v-for="(u, i) in f.images" :key="u + i" class="image-thumb">
            <img :src="u" alt="" />
            <button type="button" @click="removeImage(i)">×</button>
          </div>
        </div>
      </div>

      <div class="field">
        <label>{{ $t('work.cover') }}</label>
        <div class="upload-row">
          <label class="btn small">
            {{ coverUploading ? $t('work.uploading') : $t('work.chooseCover') }}
            <input type="file" accept="image/*" hidden :disabled="coverUploading" @change="onCoverFile" />
          </label>
          <button v-if="f.cover" type="button" class="btn small ghost" @click="f.cover = ''">{{ $t('work.removeCover') }}</button>
        </div>
        <img v-if="coverPreview()" :src="coverPreview()" alt="" class="cover-preview" />
      </div>

      <div class="field">
        <label>{{ $t('work.guarantor') }}</label>
        <select v-model.number="f.guarantorId" class="input">
          <option :value="0">{{ $t('work.guarantorNone') }}</option>
          <option v-if="myId > 0" :value="myId">{{ $t('work.guarantorSelf') }}</option>
          <option v-for="m in otherMembers" :key="m.id" :value="m.id">{{ m.nickName || ('#' + m.id) }}</option>
        </select>
        <span class="muted">{{ $t('work.guarantorHint') }}</span>
      </div>

      <p v-if="msg" class="error-text">{{ msg }}</p>

      <div class="actions">
        <button class="btn primary" :disabled="saving" @click="save(myId > 0 && Number(f.guarantorId) === myId)">
          {{ saving ? $t('common.loading') : (myId > 0 && Number(f.guarantorId) === myId ? $t('work.selfApproveBtn') : $t('work.save')) }}
        </button>
        <button v-if="myId > 0 && Number(f.guarantorId) !== myId" type="button" class="btn" :disabled="saving" @click="save(true)">
          {{ $t('work.selfApproveBtn') }}
        </button>
      </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.notice-hint {
  margin: 0 0 16px; padding: 10px 14px; border-radius: 8px; font-size: 13px;
  color: #b26a00; background: rgba(208, 136, 0, .12); border: 1px solid rgba(208, 136, 0, .25);
}
.type-picker { display: flex; gap: 12px; flex-wrap: wrap; }
.type-option {
  display: flex; align-items: center; gap: 8px; padding: 10px 16px; border-radius: 10px;
  border: 1px solid var(--border); cursor: pointer; color: var(--fg-soft); background: var(--card);
}
.type-option.on { border-color: var(--accent); color: var(--accent); background: rgba(130,130,200,.10); }
.type-option input { display: none; }
.type-icon { font-size: 18px; }
.upload-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.audio-preview { width: 100%; margin-top: 10px; }
.image-thumbs { display: grid; grid-template-columns: repeat(auto-fill, minmax(90px, 1fr)); gap: 8px; margin-top: 10px; }
.image-thumb { position: relative; aspect-ratio: 1 / 1; border-radius: 8px; overflow: hidden; border: 1px solid var(--border); }
.image-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.image-thumb button {
  position: absolute; top: 3px; right: 3px; width: 20px; height: 20px; line-height: 18px;
  border: none; border-radius: 50%; background: rgba(0,0,0,.6); color: #fff; cursor: pointer;
}
.cover-preview { margin-top: 10px; width: 160px; height: 120px; object-fit: cover; border-radius: 8px; border: 1px solid var(--border); }
.error-text { color: #d9534f; font-size: 13px; margin: 4px 0 12px; }
.actions { margin-top: 6px; display: flex; gap: 10px; flex-wrap: wrap; }
.muted { color: var(--muted); font-size: 13px; }
</style>
