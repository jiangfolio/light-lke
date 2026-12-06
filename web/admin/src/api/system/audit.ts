import { http } from '@/lib/http'
import { ensureReauthTicket, reauthHeaders } from '@/lib/reauth'

export function pageAuditLogin(params: any) {
  return http.get('/api/v1/audit/login/page', { params }) as Promise<any>
}

export function pageAuditOper(params: any) {
  return http.get('/api/v1/audit/oper/page', { params }) as Promise<any>
}

/** 下载审计 CSV（blob）；导出属敏感操作，需二次确认票据。 */
async function downloadAuditCsv(url: string, params: Record<string, any>, filename: string) {
  const ticket = await ensureReauthTicket()
  const data = (await http.get(url, {
    params,
    responseType: 'blob',
    headers: reauthHeaders(ticket),
  })) as Blob
  const blob = data instanceof Blob ? data : new Blob([data], { type: 'text/csv;charset=utf-8' })
  // 业务错误可能被当成 blob，尝试识别 JSON
  if (blob.type && blob.type.includes('application/json')) {
    const text = await blob.text()
    try {
      const body = JSON.parse(text)
      return Promise.reject({ code: body.code, message: body.message || '导出失败' })
    } catch {
      return Promise.reject({ code: -1, message: '导出失败' })
    }
  }
  const link = document.createElement('a')
  const href = URL.createObjectURL(blob)
  link.href = href
  link.download = filename
  link.click()
  URL.revokeObjectURL(href)
}

export function exportAuditLogin(params: any) {
  return downloadAuditCsv('/api/v1/audit/login/export', params, 'login_audit.csv')
}

export function exportAuditOper(params: any) {
  return downloadAuditCsv('/api/v1/audit/oper/export', params, 'oper_audit.csv')
}

/** 我的登录日志：用户名由后端取自登录态，无需传参 */
export function pageMyAuditLogin(params: any) {
  return http.get('/api/v1/audit/my/login/page', { params }) as Promise<any>
}

/** 我的操作日志：用户名由后端取自登录态，无需传参 */
export function pageMyAuditOper(params: any) {
  return http.get('/api/v1/audit/my/oper/page', { params }) as Promise<any>
}
