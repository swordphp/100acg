<script setup>
import { reactive, ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { marked } from 'marked'
import { QuillEditor } from '@vueup/vue-quill'
import '@vueup/vue-quill/dist/vue-quill.snow.css'
import api from '@/api'
import { uploadImage } from '@/utils/upload'

const props = defineProps({ id: { type: [String, Number], default: 0 } })
const { t } = useI18n()
const router = useRouter()

const isEdit = computed(() => Number(props.id) > 0)
const loading = ref(false)
const saving = ref(false)
const err = ref('')
const tagsList = ref([])
const mode = ref('markdown')
const quillRef = ref(null)
const quillToolbar = [
  [{ header: [1, 2, 3, false] }],
  ['bold', 'italic', 'underline', 'strike'],
  [{ list: 'ordered' }, { list: 'bullet' }],
  ['blockquote', 'code-block'],
  ['link'],
  ['clean'],
]

const f = reactive({ id: 0, title: '', uri: '', content: '', describe: '', tagIds: [], allowComment: 1, visibility: 'member' })
const preview = computed(() => marked.parse(f.content || ''))

async function load() {
  loading.value = true
  try {
    if (isEdit.value) {
      const data = await api.memberArticleEdit(props.id)
      const info = data.articleInfo || {}
      f.id = info.id || Number(props.id)
      f.title = info.title || ''
      f.uri = info.uri || ''
      f.content = info.content || ''
      f.describe = info.brief || ''
      f.allowComment = info.allowComment === 0 ? 0 : 1
      f.visibility = ['public', 'member', 'private'].includes(info.visibility) ? info.visibility : 'member'
      mode.value = info.contentType === 'html' ? 'rich' : 'markdown'
      tagsList.value = data.tagsList || []
      f.tagIds = (data.relationTagsIds ? String(data.relationTagsIds).split(',') : [])
        .map((x) => Number(x)).filter((x) => x > 0)
    } else {
      tagsList.value = (await api.memberTags()) || []
    }
  } catch (e) {
    err.value = e.message || t('memberArea.loadFailed')
  } finally {
    loading.value = false
  }
}

function toggleTag(id) {
  const i = f.tagIds.indexOf(id)
  if (i >= 0) f.tagIds.splice(i, 1)
  else f.tagIds.push(id)
}

function switchMode(target) {
  if (target === mode.value) return
  if (target === 'rich') {
    f.content = marked.parse(f.content || '')
    mode.value = 'rich'
  } else {
    if (!confirm(t('memberEdit.switchWarn'))) return
    mode.value = 'markdown'
  }
}

async function save(pub) {
  if (!f.title.trim()) {
    err.value = t('memberEdit.needTitle')
    return
  }
  saving.value = true
  err.value = ''
  try {
    await api.memberArticleSave({
      id: f.id || 0,
      title: f.title,
      uri: f.uri,
      content: f.content,
      contentType: mode.value === 'rich' ? 'html' : 'markdown',
      describe: f.describe,
      tags: f.tagIds.map((x) => Number(x)).filter((x) => x > 0).join(','),
      pubStatus: pub != null ? pub : 1,
      albumId: -1,
      allowComment: f.allowComment,
      visibility: f.visibility,
    })
    router.push('/member')
  } catch (e) {
    err.value = e.message || t('memberEdit.saveFailed')
  } finally {
    saving.value = false
  }
}

async function onUpload(ev) {
  const file = ev.target.files && ev.target.files[0]
  if (!file) return
  try {
    const url = await uploadImage(file)
    if (mode.value === 'rich' && quillRef.value) {
      const q = quillRef.value.getQuill()
      const r = q.getSelection(true)
      q.insertEmbed(r.index, 'image', url)
      q.setSelection(r.index + 1)
    } else {
      f.content += `\n![${file.name}](${url})\n`
    }
  } catch (e) {
    err.value = e.message || t('memberEdit.uploadFailed')
  } finally {
    ev.target.value = ''
  }
}

onMounted(load)
</script>

<template>
  <router-link to="/member" class="back-link">{{ $t('memberEdit.back') }}</router-link>
  <div class="editor-wrap" v-loading="loading">
    <h2 style="margin-top:0">{{ isEdit ? $t('memberEdit.editTitle') : $t('memberEdit.createTitle') }}</h2>

    <div class="field">
      <label>{{ $t('memberEdit.title') }}</label>
      <input v-model="f.title" class="input" :placeholder="$t('memberEdit.titlePh')" />
    </div>
    <div class="field">
      <label>{{ $t('memberEdit.uri') }}</label>
      <input v-model="f.uri" class="input" :placeholder="$t('memberEdit.uriPh')" />
    </div>

    <div class="field">
      <label>{{ $t('memberEdit.body') }}</label>
      <div class="editor-toolbar">
        <div class="seg">
          <button type="button" :class="{ on: mode === 'markdown' }" @click="switchMode('markdown')">Markdown</button>
          <button type="button" :class="{ on: mode === 'rich' }" @click="switchMode('rich')">{{ $t('memberEdit.rich') }}</button>
        </div>
        <label class="btn small" style="cursor:pointer">
          {{ $t('memberEdit.insertImage') }}
          <input type="file" accept="image/*" hidden @change="onUpload" />
        </label>
      </div>
      <div v-if="mode === 'markdown'" class="md-split">
        <textarea v-model="f.content" class="input" style="min-height:380px" :placeholder="$t('memberEdit.mdHint')"></textarea>
        <div class="md-preview article-content" v-html="preview"></div>
      </div>
      <QuillEditor
        v-else
        ref="quillRef"
        v-model:content="f.content"
        content-type="html"
        theme="snow"
        :toolbar="quillToolbar"
        class="rich-editor"
      />
    </div>

    <div class="field">
      <label>{{ $t('memberEdit.brief') }}</label>
      <textarea v-model="f.describe" class="input" style="min-height:70px"></textarea>
    </div>

    <div class="field">
      <label>{{ $t('memberEdit.gallery') }}</label>
      <p class="muted" style="margin:0;font-size:13px">
        {{ $t('memberEdit.galleryMovedHint') }}
        <router-link to="/member/galleries">{{ $t('memberGallery.title') }} »</router-link>
      </p>
    </div>

    <div class="field">
      <label>{{ $t('memberEdit.visibility') }}</label>
      <select v-model="f.visibility" class="input">
        <option value="member">{{ $t('memberEdit.visibilityMember') }}</option>
        <option value="public">{{ $t('memberEdit.visibilityPublic') }}</option>
        <option value="private">{{ $t('memberEdit.visibilityPrivate') }}</option>
      </select>
      <span class="muted" style="font-size:13px">{{ $t('memberEdit.visibilityHint') }}</span>
    </div>

    <div class="field">
      <label style="display:flex;align-items:center;gap:8px;cursor:pointer">
        <input v-model="f.allowComment" type="checkbox" :true-value="1" :false-value="0" />
        {{ $t('memberEdit.allowComment') }}
      </label>
      <span class="muted" style="font-size:13px">{{ $t('memberEdit.allowCommentHint') }}</span>
    </div>

    <div class="field">
      <label>{{ $t('memberEdit.tags') }}</label>
      <div v-if="tagsList.length" class="tag-pills">
        <button
          v-for="tag in tagsList"
          :key="tag.id"
          type="button"
          class="tag-pill"
          :class="{ on: f.tagIds.includes(tag.id) }"
          @click="toggleTag(tag.id)"
        >
          {{ tag.tagName }}
        </button>
      </div>
      <span v-else class="muted" style="font-size:13px">{{ $t('memberEdit.noTags') }}</span>
    </div>

    <p v-if="err" class="muted" style="color:#ff5c7a">{{ err }}</p>
    <div style="display:flex;gap:10px;justify-content:flex-end">
      <button class="btn" :disabled="saving" @click="save(0)">{{ $t('memberEdit.saveDraft') }}</button>
      <button class="btn primary" :disabled="saving" @click="save(1)">{{ saving ? $t('memberEdit.saving') : $t('memberEdit.publish') }}</button>
    </div>
  </div>
</template>

<style scoped>
:global(.rich-editor) {
  width: 100%;
  min-height: 420px;
  background: #fff;
  border-radius: 12px;
}
:global(.rich-editor .ql-editor) { min-height: 420px; font-size: 15px; }
.tag-pills { display: flex; flex-wrap: wrap; gap: 8px; }
.tag-pill {
  padding: 5px 14px; border-radius: 999px; border: 1px solid var(--border);
  background: var(--card); color: var(--fg-soft); font-size: 13px; line-height: 1.5;
  cursor: pointer; transition: border-color .15s ease, color .15s ease, background .15s ease;
}
.tag-pill:hover { border-color: var(--accent); color: var(--accent); }
.tag-pill.on { background: var(--accent); border-color: var(--accent); color: #fff; }
</style>
