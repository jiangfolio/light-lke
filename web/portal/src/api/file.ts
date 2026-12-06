import { http } from '@/lib/http'

export function initFileUpload(data: {
  original_name: string
  content_type?: string
  biz_type?: string
  biz_id?: string
}) {
  return http.post('/api/v1/file/upload/init', data) as Promise<any>
}

export function getFileUploadPartUrl(data: {
  object_key: string
  upload_id: string
  part_number: string
  size?: string
  chunk_sha256?: string
}) {
  return http.post('/api/v1/file/upload/part/url', data) as Promise<any>
}

export function completeFileUpload(data: {
  object_key: string
  upload_id: string
  parts: Array<{ part_number: string; size?: string; sha256?: string; etag?: string }>
}) {
  return http.post('/api/v1/file/upload/complete', data) as Promise<any>
}

export function abortFileUpload(data: { object_key: string; upload_id: string }) {
  return http.post('/api/v1/file/upload/abort', data) as Promise<any>
}

/** 取可访问下载地址（私有桶为预签名；公开桶为公开 URL）。 */
export function getFileDownloadUrl(id: string) {
  return http.get('/api/v1/file/download_url', { params: { id } }) as Promise<{
    download_url?: string
    expires_at?: string
  }>
}
