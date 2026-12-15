import api from '@/api'
import { compressImage, MAX_IMAGE_BYTES } from './imageCompress'

// 生成七牛对象 key:pathTo + yyyyMM/时间戳-随机.ext
function buildKey(name, pathTo) {
  const dot = name.lastIndexOf('.')
  const ext = dot >= 0 ? name.slice(dot) : ''
  const rand = Math.random().toString(36).slice(2, 10)
  const d = new Date()
  const ym = `${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}`
  return `${pathTo || ''}${ym}/${Date.now()}-${rand}${ext}`
}

// 直传七牛:按票据与对象 key 上传,返回文件访问 URL
async function putFile(cfg, key, file, onProgress) {
  const fd = new FormData()
  fd.append('token', cfg.token)
  fd.append('key', key)
  fd.append('file', file)

  await new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', `https://${cfg.uploadHost}/`)
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable && onProgress) onProgress(e.loaded / e.total)
    }
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve()
      else reject(new Error('上传失败(HTTP ' + xhr.status + ')'))
    }
    xhr.onerror = () => reject(new Error('上传失败(网络错误)'))
    xhr.send(fd)
  })

  return (cfg.domain || '') + key
}

/**
 * 浏览器直传七牛。成功返回可访问 URL。
 * 失败会抛错,调用方可回退到后端转发上传。
 */
export async function directUpload(file, onProgress) {
  const cfg = await api.uploadToken()
  if (!cfg || !cfg.token || !cfg.uploadHost) {
    throw new Error('七牛直传未配置')
  }
  const key = buildKey(file.name, cfg.pathTo)
  return putFile(cfg, key, file, onProgress)
}

/**
 * 优先直传七牛,失败回退到后端转发上传(本地磁盘/七牛均可)。
 * 超过 1MB 的图片会先在前端压缩,压缩不到 1MB 以内则直接报错,不发请求。
 */
export async function uploadImage(file, onProgress) {
  const out = await compressImage(file)
  if (out.size > MAX_IMAGE_BYTES) {
    throw new Error('图片压缩后仍超过 1MB,请换一张更小的图片')
  }
  try {
    return await directUpload(out, onProgress)
  } catch (e) {
    return await api.upload(out, out.name)
  }
}

/**
 * 上传音频(翻唱等):七牛直传,不走站内后端,避免大文件占用隧道带宽。
 * 票据限定 works/audio/ 前缀与 50MB 上限。
 */
export async function uploadAudio(file, onProgress) {
  if (!file) throw new Error('请选择音频文件')
  const cfg = await api.uploadToken('audio')
  if (!cfg || !cfg.token || !cfg.uploadHost) {
    throw new Error('音频上传需要先配置七牛云存储')
  }
  if (cfg.maxBytes && file.size > cfg.maxBytes) {
    throw new Error(`音频不能超过 ${Math.round(cfg.maxBytes / 1024 / 1024)}MB`)
  }
  const key = buildKey(file.name, cfg.prefix || 'works/audio/')
  return putFile(cfg, key, file, onProgress)
}
