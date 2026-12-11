<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '@/api'
import { uploadImage } from '@/utils/upload'
import { fmtDate } from '@/utils/format'

const { t } = useI18n()
const list = ref([])
const loading = ref(false)
const editing = ref(false)
const saving = ref(false)
const uploading = ref(false)
const err = ref('')
const form = reactive({ id: 0, title: '', description: '', visibility: 'member', images: [], tagIds: [] })
const tagsList = ref([])

function toggleTag(id) {
  const i = form.tagIds.indexOf(id)
  if (i >= 0) form.tagIds.splice(i, 1)
  else form.tagIds.push(id)
}

function visLabel(v) {
  if (v === 'public') return t('memberGallery.visibilityPublic')
  if (v === 'private') return t('memberGallery.visibilityPrivate')
  return t('memberGallery.visibilityMember')
}

async function load() {
  loading.value = true
  try {
    list.value = (await api.memberGalleries()) || []
  } catch (e) {
    list.value = []
    err.value = e.message || t('memberGallery.loadFailed')
  } finally {
    loading.value = false
  }
}

function startCreate() {
  Object.assign(form, { id: 0, title: '', description: '', visibility: 'member', images: [], tagIds: [] })
  err.value = ''
  editing.value = true
}

async function startEdit(g) {
  if (g.articleId) {
    err.value = t('memberGallery.linkedReadonly')
    return
  }
  err.value = ''
  try {
    const row = await api.memberGalleryEdit(g.id)
    Object.assign(form, {
      id: row.id,
      title: row.title || '',
      description: row.description || '',
      visibility: row.visibility || 'member',
      images: (row.images || []).map((i) => (typeof i === 'string' ? i : i.url)),
      tagIds: (row.tags || []).map((t) => t.id),
    })
    editing.value = true
  } catch (e) {
    err.value = e.message || t('memberGallery.loadFailed')
  }
}

function cancel() {
  editing.value = false
  err.value = ''
}

async function onFiles(ev) {
  const files = Array.from(ev.target.files || [])
  ev.target.value = ''
  if (!files.length) return
  uploading.value = true
  err.value = ''
  try {
    for (const file of files) {
      const url = await uploadImage(file)
      if (url) form.images.push(url)
    }
  } catch (e) {
    err.value = e.message || t('memberGallery.uploadFailed')
  } finally {
    uploading.value = false
  }
}

function removeImage(i) { form.images.splice(i, 1) }
function move(i, d) {
  const j = i + d
  if (j < 0 || j >= form.images.length) return
  const [x] = form.images.splice(i, 1)
  form.images.splice(j, 0, x)
}

async function save() {
  err.value = ''
  if (!form.title.trim()) { err.value = t('memberGallery.needTitle'); return }
  if (!form.images.length) { err.value = t('memberGallery.needImages'); return }
  saving.value = true
  try {
    await api.memberGallerySave({
      id: form.id,
      title: form.title,
      description: form.description,
      visibility: form.visibility,
      images: JSON.stringify(form.images),
      tagIds: form.tagIds.join(','),
    })
    editing.value = false
    await load()
  } catch (e) {
    err.value = e.message || t('memberGallery.saveFailed')
  } finally {
    saving.value = false
  }
}

async function remove(g) {
  if (!confirm(t('memberGallery.confirmDel', { title: g.title }))) return
  try {
    await api.memberGalleryRemove(g.id)
    await load()
  } catch (e) {
    alert(e.message || t('memberGallery.delFailed'))
  }
}

onMounted(async () => {
  load()
  try {
    tagsList.value = (await api.memberTags()) || []
  } catch (e) {
    tagsList.value = []
  }
})
</script>

<template>
  <router-link to="/member" class="back-link">{{ $t('memberGallery.back') }}</router-link>

  <div class="panel">
    <div class="section-head" style="margin-bottom:12px">
      <h2 style="margin:0">{{ $t('memberGallery.title') }}</h2>
      <button v-if="!editing" class="btn small primary" @click="startCreate">{{ $t('memberGallery.create') }}</button>
    </div>
    <p v-if="!editing" class="muted" style="margin-top:0">{{ $t('memberGallery.hint') }}</p>
    <p v-if="err" class="muted" style="color:#ff5c7a">{{ err }}</p>

    <template v-if="editing">
      <div class="field">
        <label>{{ $t('memberGallery.name') }}</label>
        <input v-model="form.title" class="input" maxlength="120" :placeholder="$t('memberGallery.namePh')" />
      </div>
      <div class="field">
        <label>{{ $t('memberGallery.desc') }}</label>
        <textarea v-model="form.description" class="input" style="min-height:70px" maxlength="500" :placeholder="$t('memberGallery.descPh')"></textarea>
      </div>
      <div class="field">
        <label>{{ $t('memberGallery.visibility') }}</label>
        <select v-model="form.visibility" class="input">
          <option value="member">{{ $t('memberGallery.visibilityMember') }}</option>
          <option value="public">{{ $t('memberGallery.visibilityPublic') }}</option>
          <option value="private">{{ $t('memberGallery.visibilityPrivate') }}</option>
        </select>
        <span class="muted" style="font-size:13px">{{ $t('memberGallery.visibilityHint') }}</span>
      </div>
      <div class="field">
        <label>{{ $t('memberGallery.images') }}</label>
        <label class="btn small" style="cursor:pointer;width:max-content">
          {{ uploading ? $t('memberGallery.uploading') : $t('memberGallery.addImages') }}
          <input type="file" accept="image/*" multiple hidden :disabled="uploading" @change="onFiles" />
        </label>
        <span class="muted" style="font-size:13px">{{ $t('memberGallery.imageHint') }}</span>
        <div v-if="form.images.length" class="mg-thumbs">
          <div v-for="(u, i) in form.images" :key="u + i" class="mg-thumb">
            <img :src="u" alt="" />
            <div class="mg-ops">
              <button type="button" @click="move(i, -1)">‹</button>
              <button type="button" @click="move(i, 1)">›</button>
              <button type="button" class="del" @click="removeImage(i)">×</button>
            </div>
          </div>
        </div>
        <p v-else class="muted" style="font-size:13px">{{ $t('memberGallery.noImages') }}</p>
      </div>
      <div class="field">
        <label>{{ $t('memberGallery.tags') }}</label>
        <div v-if="tagsList.length" class="tag-pills">
          <button
            v-for="tag in tagsList"
            :key="tag.id"
            type="button"
            class="tag-pill"
            :class="{ on: form.tagIds.includes(tag.id) }"
            @click="toggleTag(tag.id)"
          >
            {{ tag.tagName }}
          </button>
        </div>
        <span v-else class="muted" style="font-size:13px">{{ $t('memberGallery.noTags') }}</span>
      </div>
      <div style="display:flex;gap:10px;justify-content:flex-end">
        <button class="btn" @click="cancel">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="save">
          {{ saving ? $t('memberGallery.saving') : $t('common.save') }}
        </button>
      </div>
    </template>

    <template v-else>
      <div v-if="loading" class="muted">{{ $t('common.loading') }}</div>
      <template v-else>
        <div v-for="g in list" :key="g.id" class="list-row">
          <div class="grow">
            <router-link v-if="!g.articleId" :to="`/gallery/${g.id}`"><b>{{ g.title }}</b></router-link>
            <b v-else>{{ g.title }}</b>
            <div class="muted" style="font-size:13px">
              {{ fmtDate(g.updateTime, true) }} · {{ $t('memberGallery.count', { n: (g.images || []).length }) }}
              <span class="badge" style="margin-left:8px">{{ visLabel(g.visibility) }}</span>
              <span v-for="tag in (g.tags || [])" :key="tag.id" class="badge" style="margin-left:6px">{{ tag.tagName }}</span>
              <span v-if="g.articleId" class="badge" style="margin-left:8px">{{ $t('memberGallery.linkedArticle', { id: g.articleId }) }}</span>
            </div>
          </div>
          <button v-if="!g.articleId" class="btn small" @click="startEdit(g)">{{ $t('common.edit') }}</button>
          <router-link v-else :to="`/member/edit/${g.articleId}`" class="btn small">{{ $t('memberGallery.editInArticle') }}</router-link>
          <button v-if="!g.articleId" class="btn small ghost" @click="remove(g)">{{ $t('common.del') }}</button>
        </div>
        <p v-if="!list.length" class="empty">{{ $t('memberGallery.empty') }}</p>
      </template>
    </template>
  </div>
</template>

<style scoped>
.mg-thumbs { display: grid; grid-template-columns: repeat(auto-fill, minmax(84px, 1fr)); gap: 8px; margin-top: 10px; }
.mg-thumb { position: relative; aspect-ratio: 1 / 1; border-radius: 8px; overflow: hidden; border: 1px solid var(--border); }
.mg-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.mg-ops {
  position: absolute; inset: auto 0 0 0; display: flex; justify-content: space-between;
  background: rgba(0, 0, 0, 0.55); opacity: 0; transition: opacity 0.15s; padding: 2px 4px;
}
.mg-thumb:hover .mg-ops { opacity: 1; }
.mg-ops button {
  border: none; background: transparent; color: #fff; cursor: pointer;
  font-size: 16px; line-height: 1; padding: 2px 5px;
}
.mg-ops .del { color: #ff8a9b; }
.tag-pills { display: flex; flex-wrap: wrap; gap: 8px; }
.tag-pill {
  padding: 5px 14px; border-radius: 999px; border: 1px solid var(--border);
  background: var(--card); color: var(--fg-soft); font-size: 13px; line-height: 1.5;
  cursor: pointer; transition: border-color .15s ease, color .15s ease, background .15s ease;
}
.tag-pill:hover { border-color: var(--accent); color: var(--accent); }
.tag-pill.on { background: var(--accent); border-color: var(--accent); color: #fff; }
</style>
