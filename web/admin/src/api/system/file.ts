import { http } from '@/lib/http'

export function pageFile(params: any) {
  return http.get('/api/v1/file/page', { params }) as Promise<any>
}

export function getFileDetail(id: string, source: string) {
  return http.get('/api/v1/file/detail', { params: { id, source } }) as Promise<any>
}

export function deleteFile(ids: string[], source: string) {
  return http.post('/api/v1/file/delete', { ids, source }) as Promise<any>
}

export function getFileDownloadUrl(id: string, source: string) {
  return http.get('/api/v1/file/download/url', { params: { id, source } }) as Promise<any>
}

/** 初始化分片上传会话（落库 sys_file 会话，object_key 由服务端生成）。 */
export function initFileUpload(data: {
  original_name: string
  content_type?: string
  biz_type?: string
  biz_id?: string
}) {
  return http.post('/api/v1/file/upload/init', data) as Promise<any>
}

/** 获取分片 PUT 地址与请求头。 */
export function getFileUploadPartUrl(data: {
  object_key: string
  upload_id: string
  part_number: string
  size?: string
  chunk_sha256?: string
}) {
  return http.post('/api/v1/file/upload/part/url', data) as Promise<any>
}

/** 合并分片并落库文件元数据。 */
export function completeFileUpload(data: {
  object_key: string
  upload_id: string
  parts: Array<{ part_number: string; size?: string; sha256?: string; etag?: string }>
}) {
  return http.post('/api/v1/file/upload/complete', data) as Promise<any>
}

/** 中止上传会话并清理临时对象。 */
export function abortFileUpload(data: { object_key: string; upload_id: string }) {
  return http.post('/api/v1/file/upload/abort', data) as Promise<any>
}
