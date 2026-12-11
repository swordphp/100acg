<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { uploadImage } from '@/utils/upload'
import { fmtDate } from '@/utils/format'

const { t } = useI18n()
const galleries = ref([])
const tagsList = ref([])
const loading = ref(false)
const dialog = ref(false)
const saving = ref(false)
const uploading = ref(false)
const urlInput = ref('')
const form = reactive({ id: 0, title: '', description: '', visibility: 'member', articleId: 0, images: [], tagIds: [] })

function visLabel(v) {
  if (v === 'public') return t('article.visibilityPublic')
  if (v === 'private') return t('article.visibilityPrivate')
  return t('article.visibilityMember')
}
function visType(v) {
  if (v === 'public') return 'success'
  if (v === 'private') return 'danger'
  return 'warning'
}

async function load() {
  loading.value = true
  try {
    const [rows, tags] = await Promise.all([api.adminGalleries(), api.adminTags()])
    galleries.value = rows || []
    tagsList.value = tags || []
  } catch (e) {
    ElMessage.error(e.message || t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { id: 0, title: '', description: '', visibility: 'member', articleId: 0, images: [], tagIds: [] })
  urlInput.value = ''
  dialog.value = true
}

function openEdit(row) {
  Object.assign(form, {
    id: row.id,
    title: row.title || '',
    description: row.description || '',
    visibility: row.visibility || 'member',
    articleId: row.articleId || 0,
    images: (row.images || []).map((i) => (typeof i === 'string' ? i : i.url)),
    tagIds: (row.tags || []).map((t) => t.id),
  })
  urlInput.value = ''
  dialog.value = true
}

async function onFiles(ev) {
  const files = Array.from(ev.target.files || [])
  ev.target.value = ''
  if (!files.length) return
  uploading.value = true
  try {
    for (const f of files) {
      const url = await uploadImage(f)
      if (url) form.images.push(url)
    }
  } catch (e) {
    ElMessage.error(e.message || t('gallery.uploadFailed'))
  } finally {
    uploading.value = false
  }
}

function addUrl() {
  const u = urlInput.value.trim()
  if (!u) return
  form.images.push(u)
  urlInput.value = ''
}
function removeImage(i) { form.images.splice(i, 1) }
function move(i, d) {
  const j = i + d
  if (j < 0 || j >= form.images.length) return
  const [x] = form.images.splice(i, 1)
  form.images.splice(j, 0, x)
}

async function submit() {
  if (!form.title.trim()) { ElMessage.warning(t('gallery.needTitle')); return }
  if (!form.images.length) { ElMessage.warning(t('gallery.needImages')); return }
  saving.value = true
  try {
    await api.adminGallerySave({
      id: form.id,
      title: form.title,
      description: form.description,
      visibility: form.visibility,
      articleId: form.articleId || 0,
      images: JSON.stringify(form.images),
      tagIds: form.tagIds.join(','),
    })
    ElMessage.success(t('common.saved'))
    dialog.value = false
    load()
  } catch (e) {
    ElMessage.error(e.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(t('gallery.confirmDel', { title: row.title }), t('common.confirmTitle'), { type: 'warning' })
  } catch (e) { return }
  try {
    await api.adminGalleryRemove(row.id)
    ElMessage.success(t('common.deleted'))
    load()
  } catch (e) {
    ElMessage.error(e.message || t('common.delFailed'))
  }
}

onMounted(load)
</script>

<template>
  <div class="bar">
    <h2 class="page-title">{{ $t('gallery.listTitle') }}</h2>
    <el-button type="primary" @click="openCreate">{{ $t('gallery.create') }}</el-button>
  </div>

  <el-table :data="galleries" v-loading="loading" border stripe>
    <el-table-column prop="id" :label="$t('common.id')" width="70" />
    <el-table-column prop="title" :label="$t('gallery.title')" min-width="200" />
    <el-table-column :label="$t('gallery.imageCount')" width="100">
      <template #default="{ row }">{{ (row.images || []).length }}</template>
    </el-table-column>
    <el-table-column :label="$t('article.visibility')" width="120">
      <template #default="{ row }">
        <el-tag :type="visType(row.visibility)" size="small">{{ visLabel(row.visibility) }}</el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('gallery.tags')" min-width="160">
      <template #default="{ row }">
        <el-tag v-for="tag in (row.tags || [])" :key="tag.id" size="small" style="margin:0 6px 4px 0">{{ tag.tagName }}</el-tag>
        <span v-if="!(row.tags || []).length" class="muted">—</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('gallery.linkedArticle')" width="150">
      <template #default="{ row }">
        <router-link v-if="row.articleId" :to="{ name: 'admin-article-edit', params: { id: row.articleId } }">
          #{{ row.articleId }}
        </router-link>
        <span v-else class="muted">{{ $t('gallery.standalone') }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('common.updateTime')" width="170">
      <template #default="{ row }">{{ fmtDate(row.updateTime, true) }}</template>
    </el-table-column>
    <el-table-column :label="$t('common.operate')" width="150" fixed="right">
      <template #default="{ row }">
        <el-button link type="primary" @click="openEdit(row)">{{ $t('common.edit') }}</el-button>
        <el-button link type="danger" @click="remove(row)">{{ $t('common.del') }}</el-button>
      </template>
    </el-table-column>
  </el-table>

  <el-dialog v-model="dialog" :title="form.id ? $t('gallery.editTitle') : $t('gallery.createTitle')" width="620px">
    <el-form label-width="90px">
      <el-form-item :label="$t('gallery.title')">
        <el-input v-model="form.title" :placeholder="$t('gallery.titlePh')" />
      </el-form-item>
      <el-form-item :label="$t('gallery.description')">
        <el-input v-model="form.description" type="textarea" :rows="2" :placeholder="$t('gallery.descriptionPh')" />
      </el-form-item>
      <el-form-item :label="$t('article.visibility')">
        <el-select v-model="form.visibility" :disabled="form.articleId > 0" style="width:180px">
          <el-option :label="$t('article.visibilityPublic')" value="public" />
          <el-option :label="$t('article.visibilityMember')" value="member" />
          <el-option :label="$t('article.visibilityPrivate')" value="private" />
        </el-select>
        <span v-if="form.articleId > 0" class="muted" style="margin-left:10px">{{ $t('gallery.visibilityFollowsArticle') }}</span>
      </el-form-item>
      <el-form-item v-if="form.articleId === 0" :label="$t('gallery.tags')">
        <el-select v-model="form.tagIds" multiple filterable clearable style="width:100%" :placeholder="$t('gallery.tagsPh')">
          <el-option v-for="tag in tagsList" :key="tag.id" :label="tag.tagName" :value="tag.id" />
        </el-select>
      </el-form-item>
      <el-form-item v-else :label="$t('gallery.tags')">
        <span class="muted">{{ $t('gallery.tagsFollowArticle') }}</span>
      </el-form-item>
      <el-form-item :label="$t('gallery.images')">
        <div class="images-editor">
          <div class="images-actions">
            <label class="btn-upload">
              {{ uploading ? $t('gallery.uploading') : $t('gallery.upload') }}
              <input type="file" accept="image/*" multiple hidden :disabled="uploading" @change="onFiles" />
            </label>
            <el-input v-model="urlInput" :placeholder="$t('gallery.urlPh')" style="width:300px" @keyup.enter="addUrl" />
            <el-button @click="addUrl">{{ $t('gallery.addUrl') }}</el-button>
          </div>
          <div v-if="form.images.length" class="thumbs">
            <div v-for="(u, i) in form.images" :key="u + i" class="thumb">
              <img :src="u" alt="" />
              <div class="thumb-ops">
                <button type="button" title="←" @click="move(i, -1)">‹</button>
                <button type="button" title="→" @click="move(i, 1)">›</button>
                <button type="button" class="del" @click="removeImage(i)">×</button>
              </div>
            </div>
          </div>
          <p v-else class="muted">{{ $t('gallery.noImages') }}</p>
          <p class="muted" style="font-size:12px">{{ $t('gallery.imageHint') }}</p>
        </div>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialog = false">{{ $t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ $t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.bar { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.page-title { margin: 0; font-size: 20px; }
.images-editor { width: 100%; }
.images-actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.btn-upload {
  display: inline-flex; align-items: center; height: 32px; padding: 0 14px;
  border: 1px solid #dcdfe6; border-radius: 4px; cursor: pointer; background: #fff; font-size: 14px;
}
.btn-upload:hover { color: #409eff; border-color: #409eff; }
.thumbs { display: grid; grid-template-columns: repeat(auto-fill, minmax(90px, 1fr)); gap: 10px; margin-top: 12px; }
.thumb { position: relative; aspect-ratio: 1 / 1; border-radius: 6px; overflow: hidden; border: 1px solid #e4e7ed; }
.thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.thumb-ops {
  position: absolute; inset: auto 0 0 0; display: flex; justify-content: space-between;
  background: rgba(0, 0, 0, 0.55); padding: 2px 4px; opacity: 0; transition: opacity .15s;
}
.thumb:hover .thumb-ops { opacity: 1; }
.thumb-ops button {
  border: none; background: transparent; color: #fff; cursor: pointer; font-size: 16px; line-height: 1; padding: 2px 5px;
}
.thumb-ops .del { color: #ff8a9b; }
.muted { color: #999; font-size: 13px; }
</style>
