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

function xhrSend(method, url, body, headers, onProgress) {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open(method, url)
    Object.entries(headers || {}).forEach(([k, v]) => xhr.setRequestHeader(k, v))
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable && onProgress) onProgress(e.loaded / e.total)
    }
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve()
      else reject(new Error('上传失败(HTTP ' + xhr.status + ')'))
    }
    xhr.onerror = () => reject(new Error('上传失败(网络错误)'))
    xhr.send(body)
  })
}

/**
 * 浏览器直传对象存储:
 *   - r2:   服务端返回预签名 PUT 地址,直接 PUT 文件;
 *   - qiniu: 服务端返回上传票据,FormData 直传。
 * 失败会抛错,调用方可回退到后端转发上传。
 */
export async function directUpload(file, onProgress) {
  const cfg = await api.uploadToken(file.name)

  if (cfg && cfg.driver === 'r2' && cfg.uploadUrl && cfg.fields) {
    // S3 POST 表单直传:字段由服务端策略签名,并限制文件大小
    const fd = new FormData()
    Object.entries(cfg.fields).forEach(([k, v]) => fd.append(k, v))
    fd.append('file', file)
    await xhrSend('POST', cfg.uploadUrl, fd, null, onProgress)
    return cfg.url
  }

  if (!cfg || !cfg.token || !cfg.uploadHost) {
    throw new Error('云端直传未配置')
  }
  const key = buildKey(file.name, cfg.pathTo)
  const fd = new FormData()
  fd.append('token', cfg.token)
  fd.append('key', key)
  fd.append('file', file)

  await xhrSend('POST', `https://${cfg.uploadHost}/`, fd, null, onProgress)
  return (cfg.domain || '') + key
}

/**
 * 优先直传对象存储,失败回退到后端转发上传(本地磁盘/云端均可)。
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
