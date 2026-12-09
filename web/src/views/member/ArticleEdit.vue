<script setup>
import { reactive, ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { marked } from 'marked'
import { QuillEditor } from '@vueup/vue-quill'
import '@vueup/vue-quill/dist/vue-quill.snow.css'
import api from '@/api'
import { uploadImage } from '@/utils/qiniu'

const props = defineProps({ id: { type: [String, Number], default: 0 } })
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

const f = reactive({ id: 0, title: '', uri: '', content: '', describe: '', tagIds: [] })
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
      mode.value = info.contentType === 'html' ? 'rich' : 'markdown'
      tagsList.value = data.tagsList || []
      f.tagIds = (data.relationTagsIds ? String(data.relationTagsIds).split(',') : [])
        .map((x) => Number(x)).filter((x) => x > 0)
    } else {
      tagsList.value = (await api.memberTags()) || []
    }
  } catch (e) {
    err.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function switchMode(t) {
  if (t === mode.value) return
  if (t === 'rich') {
    f.content = marked.parse(f.content || '')
    mode.value = 'rich'
  } else {
    if (!confirm('切换到 Markdown 后,富文本内容会以 HTML 形式保留,格式可能不再整齐。确定切换?')) return
    mode.value = 'markdown'
  }
}

async function save(pub) {
  if (!f.title.trim()) {
    err.value = '请填写标题'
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
    })
    router.push('/member')
  } catch (e) {
    err.value = e.message || '保存失败'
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
    err.value = e.message || '上传失败'
  } finally {
    ev.target.value = ''
  }
}

onMounted(load)
</script>

<template>
  <router-link to="/member" class="back-link">« 我的空间</router-link>
  <div class="editor-wrap" v-loading="loading">
    <h2 style="margin-top:0">{{ isEdit ? '编辑文章' : '写文章' }}</h2>

    <div class="field">
      <label>标题</label>
      <input v-model="f.title" class="input" placeholder="文章标题" />
    </div>
    <div class="field">
      <label>别名(可选,用于 URL)</label>
      <input v-model="f.uri" class="input" placeholder="可选" />
    </div>

    <div class="field">
      <label>正文</label>
      <div class="editor-toolbar">
        <div class="seg">
          <button type="button" :class="{ on: mode === 'markdown' }" @click="switchMode('markdown')">Markdown</button>
          <button type="button" :class="{ on: mode === 'rich' }" @click="switchMode('rich')">富文本</button>
        </div>
        <label class="btn small" style="cursor:pointer">
          插入图片
          <input type="file" accept="image/*" hidden @change="onUpload" />
        </label>
      </div>
      <div v-if="mode === 'markdown'" class="md-split">
        <textarea v-model="f.content" class="input" style="min-height:380px" placeholder="支持 Markdown"></textarea>
        <div class="md-preview article-content" v-html="preview"></div>
      </div>
      <QuillEditor
        v-else
        ref="quillRef"
        v-model:content="f.content"
        content-type="html"
        theme="snow"
        :toolbar="quillToolbar"
        style="background:#fff;border-radius:12px"
      />
    </div>

    <div class="field">
      <label>简介(可选,留空自动截取正文)</label>
      <textarea v-model="f.describe" class="input" style="min-height:70px"></textarea>
    </div>

    <div class="field">
      <label>标签(按住 Ctrl / Cmd 可多选)</label>
      <select v-model="f.tagIds" class="input" multiple style="min-height:90px">
        <option v-for="t in tagsList" :key="t.id" :value="t.id">{{ t.tagName }}</option>
      </select>
    </div>

    <p v-if="err" class="muted" style="color:#ff5c7a">{{ err }}</p>
    <div style="display:flex;gap:10px;justify-content:flex-end">
      <button class="btn" :disabled="saving" @click="save(0)">存草稿</button>
      <button class="btn primary" :disabled="saving" @click="save(1)">{{ saving ? '保存中…' : '发布' }}</button>
    </div>
  </div>
</template>
