import { Modal } from 'antdv-next'
import { createVNode, ref } from 'vue'

import { fetchPublicKey, reauth } from '@/api/system/auth'
import { encryptPassword } from '@/lib/auth/sm2'

/**
 * 敏感操作前弹出密码确认，返回可写入请求头的 X-Reauth-Ticket。
 */
export function ensureReauthTicket(): Promise<string> {
  return new Promise((resolve, reject) => {
    const password = ref('')
    Modal.confirm({
      title: '敏感操作确认',
      content: createVNode('div', { style: 'margin-top:12px' }, [
        createVNode('p', { style: 'margin:0 0 8px;color:#64748b' }, '请输入当前登录密码以继续'),
        createVNode('input', {
          type: 'password',
          placeholder: '当前密码',
          style:
            'width:100%;height:36px;padding:0 10px;border:1px solid #d9d9d9;border-radius:var(--app-border-radius, 0)',
          onInput: (e: any) => {
            password.value = String(e?.target?.value || '')
          },
        }),
      ]),
      okText: '确认',
      cancelText: '取消',
      async onOk() {
        if (!password.value) {
          return Promise.reject(new Error('请输入密码'))
        }
        const { public_key } = await fetchPublicKey()
        const cipher = encryptPassword(password.value, public_key)
        const data = await reauth({ password: cipher })
        const ticket = data?.reauth_ticket || data?.data?.reauth_ticket
        if (!ticket) {
          return Promise.reject(new Error('二次确认失败'))
        }
        resolve(String(ticket))
      },
      onCancel() {
        reject(new Error('已取消'))
      },
    })
  })
}

export function reauthHeaders(ticket: string): Record<string, string> {
  return { 'X-Reauth-Ticket': ticket }
}
