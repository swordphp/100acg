// 上传前的前端压缩:超过 1MB 的图片用 canvas 重新编码,控制体积与尺寸。
// 目的:减少七牛存储与 CDN 流量,也避免超大图拖慢首页和相册页。

export const MAX_IMAGE_BYTES = 1024 * 1024
const MAX_DIMENSION = 2560 // 压缩时最长边不超过该值
const COMPRESSIBLE_TYPES = ['image/jpeg', 'image/jpg', 'image/png', 'image/webp', 'image/bmp']

let webpEncodable = null

function canEncodeWebp() {
  if (webpEncodable !== null) return Promise.resolve(webpEncodable)
  return new Promise((resolve) => {
    try {
      const canvas = document.createElement('canvas')
      canvas.width = 1
      canvas.height = 1
      canvas.toBlob((blob) => {
        webpEncodable = !!(blob && blob.type === 'image/webp')
        resolve(webpEncodable)
      }, 'image/webp', 0.8)
    } catch (e) {
      webpEncodable = false
      resolve(false)
    }
  })
}

function decodeImage(file) {
  if (typeof createImageBitmap === 'function') {
    return createImageBitmap(file, { imageOrientation: 'from-image' }).catch(() => decodeWithImg(file))
  }
  return decodeWithImg(file)
}

function decodeWithImg(file) {
  return new Promise((resolve, reject) => {
    const img = new Image()
    const url = URL.createObjectURL(file)
    img.onload = () => {
      URL.revokeObjectURL(url)
      resolve(img)
    }
    img.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('图片解码失败,请换一张试试'))
    }
    img.src = url
  })
}

function releaseImage(img) {
  if (img && typeof img.close === 'function') img.close()
}

function canvasToBlob(canvas, type, quality) {
  return new Promise((resolve, reject) => {
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error('图片压缩失败,请换一张试试'))),
      type,
      quality
    )
  })
}

const EXT_BY_TYPE = { 'image/jpeg': 'jpg', 'image/png': 'png', 'image/webp': 'webp' }

function renameFile(file, blob) {
  const ext = EXT_BY_TYPE[blob.type] || 'jpg'
  const base = (file.name || 'image').replace(/\.[^.]+$/, '') || 'image'
  return new File([blob], `${base}.${ext}`, {
    type: blob.type || 'image/jpeg',
    lastModified: Date.now(),
  })
}

/**
 * 压缩图片到 1MB 以内。
 * - 原图已不超过 1MB:原样返回,不做二次编码
 * - JPG / PNG / WebP / BMP:按最长边 2560 缩放并逐步降质量
 * - GIF / SVG 等无法用 canvas 安全重编码的格式:超过 1MB 直接报错
 */
export async function compressImage(file) {
  if (!file || typeof file.size !== 'number' || file.size <= MAX_IMAGE_BYTES) return file

  const type = (file.type || '').toLowerCase()
  if (!COMPRESSIBLE_TYPES.includes(type)) {
    throw new Error(`「${file.name}」超过 1MB,请先压缩成 JPG / PNG / WebP 再上传`)
  }

  const img = await decodeImage(file)
  const width = img.width || img.naturalWidth
  const height = img.height || img.naturalHeight
  if (!width || !height) {
    releaseImage(img)
    throw new Error('图片读取失败,请换一张试试')
  }

  const webp = await canEncodeWebp()
  let outType
  if (type === 'image/png' || type === 'image/webp') {
    outType = webp ? 'image/webp' : 'image/png'
  } else {
    outType = webp ? 'image/webp' : 'image/jpeg'
  }

  let scale = Math.min(1, MAX_DIMENSION / Math.max(width, height))

  try {
    for (let round = 0; round < 5; round++) {
      const w = Math.max(1, Math.round(width * scale))
      const h = Math.max(1, Math.round(height * scale))
      const canvas = document.createElement('canvas')
      canvas.width = w
      canvas.height = h
      canvas.getContext('2d').drawImage(img, 0, 0, w, h)

      // PNG 编码不支持质量参数,靠逐级缩小尺寸压下来
      const qualities = outType === 'image/png' ? [undefined] : [0.85, 0.7, 0.55]
      for (const quality of qualities) {
        const blob = await canvasToBlob(canvas, outType, quality)
        if (blob.type && blob.type !== outType) outType = blob.type
        if (blob.size <= MAX_IMAGE_BYTES) return renameFile(file, blob)
        if (outType === 'image/png') break
      }
      scale *= 0.75
    }
  } finally {
    releaseImage(img)
  }

  throw new Error('图片压缩后仍超过 1MB,请换一张更小的图片')
}
