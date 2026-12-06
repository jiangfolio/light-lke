import { http } from '@/lib/http'

export function fetchCaptcha() {
  return http.get('/api/v1/auth/captcha') as Promise<any>
}

export function fetchPublicKey() {
  return http.get('/api/v1/auth/public/key') as Promise<any>
}

export function login(data: any) {
  return http.post('/api/v1/auth/login', data) as Promise<any>
}

export function sendEmailLoginCode(data: any) {
  return http.post('/api/v1/auth/email/send/code', data) as Promise<any>
}

export function forgotSendCode(data: any) {
  return http.post('/api/v1/auth/password/forgot/send/code', data) as Promise<any>
}

export function forgotReset(data: any) {
  return http.post('/api/v1/auth/password/forgot/reset', data) as Promise<any>
}

/** 自助注册：password 需先经公钥 SM2 加密 */
export function register(data: any) {
  return http.post('/api/v1/auth/register', data) as Promise<any>
}

export function logout() {
  return http.post('/api/v1/auth/logout') as Promise<any>
}

/** 自助改密：old_password/new_password 需先经公钥 SM2 加密 */
export function changePassword(data: any) {
  return http.post('/api/v1/auth/password/change', data) as Promise<any>
}

export function bindEmailSend(data: any) {
  return http.post('/api/v1/auth/email/bind/send/code', data) as Promise<any>
}

export function bindEmailConfirm(data: any) {
  return http.post('/api/v1/auth/email/bind/confirm', data) as Promise<any>
}
