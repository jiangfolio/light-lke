/**
 * 分片上传：init → part_url → PUT → complete；失败时 abort。
 * apiBase 形如 /api/v1；http 需已注入 Authorization。
 */

export type UploadHttp = {
  post: (url: string, data?: any) => Promise<any>
}

export type MultipartUploadOptions = {
  http: UploadHttp
  apiBase: string
  file: Blob
  originalName: string
  contentType?: string
  bizType?: string
  bizId?: string
  onProgress?: (doneParts: number, totalParts: number) => void
}

export type MultipartUploadResult = {
  id: string
  object_key: string
  size: string
  merkle_sha256?: string
  chunk_count?: string
  url?: string
}

/** 计算 ArrayBuffer 的 SHA-256 十六进制摘要。 */
export async function sha256Hex(buf: ArrayBuffer): Promise<string> {
  const hash = await crypto.subtle.digest('SHA-256', buf)
  return [...new Uint8Array(hash)].map((b) => b.toString(16).padStart(2, '0')).join('')
}

/**
 * 按服务端 chunk_size 分片上传文件，返回 complete 的 data。
 */
export async function uploadMultipartFile(
  opts: MultipartUploadOptions,
): Promise<MultipartUploadResult> {
  const {
    http,
    apiBase,
    file,
    originalName,
    contentType = 'application/octet-stream',
    bizType,
    bizId,
    onProgress,
  } = opts
  const base = apiBase.replace(/\/$/, '')

  // 1. 初始化会话
  const init = await http.post(`${base}/file/upload/init`, {
    original_name: originalName,
    content_type: contentType,
    biz_type: bizType || undefined,
    biz_id: bizId || undefined,
  })
  const objectKey = String(init.object_key || '')
  const uploadId = String(init.upload_id || '')
  const chunkSize = Math.max(1, Number(init.chunk_size || 5 * 1024 * 1024))
  const maxParts = Math.max(1, Number(init.max_parts || 10000))
  if (!objectKey || !uploadId) {
    throw new Error('初始化上传失败')
  }
  if (file.size > chunkSize * maxParts) {
    throw new Error('文件过大，超过上传上限')
  }

  const parts: Array<{ part_number: string; size: string; sha256: string; etag: string }> = []
  try {
    // 2. 逐片 PUT
    const totalParts = Math.max(1, Math.ceil(file.size / chunkSize))
    for (let i = 0; i < totalParts; i++) {
      const start = i * chunkSize
      const end = Math.min(file.size, start + chunkSize)
      const blob = file.slice(start, end)
      const buf = await blob.arrayBuffer()
      const hash = await sha256Hex(buf)
      const partNumber = String(i + 1)
      const size = String(buf.byteLength)
      const urlResp = await http.post(`${base}/file/upload/part/url`, {
        object_key: objectKey,
        upload_id: uploadId,
        part_number: partNumber,
        size,
        chunk_sha256: hash,
      })
      const headers: Record<string, string> = {
        ...(urlResp.headers || {}),
        'Content-Length': size,
      }
      const uploadUrl = String(urlResp.upload_url || '')
      const putResp = await fetch(uploadUrl, { method: 'PUT', headers, body: buf })
      if (!putResp.ok) {
        throw new Error(`分片 ${partNumber} 上传失败（HTTP ${putResp.status}）`)
      }
      let etag = (putResp.headers.get('etag') || '').replace(/"/g, '')
      if (!etag) {
        try {
          const body = await putResp.clone().json()
          etag = body?.data?.sha256 || body?.data?.etag || hash
        } catch {
          etag = hash
        }
      }
      parts.push({ part_number: partNumber, size, sha256: hash, etag })
      onProgress?.(i + 1, totalParts)
    }

    // 3. complete
    const done = await http.post(`${base}/file/upload/complete`, {
      object_key: objectKey,
      upload_id: uploadId,
      parts,
    })
    return {
      id: String(done.id || ''),
      object_key: String(done.object_key || objectKey),
      size: String(done.size || file.size),
      merkle_sha256: done.merkle_sha256,
      chunk_count: done.chunk_count,
      url: done.url,
    }
  } catch (e) {
    // 4. 失败 abort
    try {
      await http.post(`${base}/file/upload/abort`, {
        object_key: objectKey,
        upload_id: uploadId,
      })
    } catch {
      /* ignore */
    }
    throw e
  }
}
