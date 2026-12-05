import { http } from '@/lib/http'

/** 知识库分页 */
export function pageBizRagKb(params: any) {
  return http.get('/api/v1/biz/rag/kb/page', { params }) as Promise<any>
}

export function getBizRagKbDetail(id: any) {
  return http.get('/api/v1/biz/rag/kb/detail', { params: { id } }) as Promise<any>
}

export function createBizRagKb(data: { name: string; description?: string; status?: string }) {
  return http.post('/api/v1/biz/rag/kb/create', data) as Promise<any>
}

export function updateBizRagKb(data: any) {
  return http.post('/api/v1/biz/rag/kb/update', data) as Promise<any>
}

export function deleteBizRagKb(id: string) {
  return http.post('/api/v1/biz/rag/kb/delete', { id }) as Promise<any>
}

/** 库内文档分页 */
export function pageBizRagDoc(params: any) {
  return http.get('/api/v1/biz/rag/doc/page', { params }) as Promise<any>
}

/** 文档详情 + 向量分块列表 */
export function getBizRagDocDetail(id: any) {
  return http.get('/api/v1/biz/rag/doc/detail', { params: { id } }) as Promise<{
    doc: any
    chunks: Array<{ id: string; index: string; content: string }>
  }>
}

export function createBizRagDoc(data: { kb_id: string; title: string; file_id: string }) {
  return http.post('/api/v1/biz/rag/doc/create', data) as Promise<any>
}

export function updateBizRagDoc(data: any) {
  return http.post('/api/v1/biz/rag/doc/update', data) as Promise<any>
}

export function deleteBizRagDoc(id: string) {
  return http.post('/api/v1/biz/rag/doc/delete', { id }) as Promise<any>
}

export function reindexBizRagDoc(id: string) {
  return http.post('/api/v1/biz/rag/doc/reindex', { id }) as Promise<any>
}
