import { getToken } from '@/lib/auth-token'
import { http } from '@/lib/http'

export function createChatSession() {
  return http.post('/api/v1/chat/session/create') as Promise<any>
}

export function pageChatSessions(page: number, pageSize: number) {
  return http.get('/api/v1/chat/session/page', {
    params: { page: String(page), page_size: String(pageSize) },
  }) as Promise<any>
}

export function renameChatSession(id: string, title: string) {
  return http.post('/api/v1/chat/session/rename', { id, title }) as Promise<any>
}

export function deleteChatSession(id: string) {
  return http.post('/api/v1/chat/session/delete', { id }) as Promise<any>
}

export function pageChatMessages(sessionId: string, page: number, pageSize: number) {
  return http.get('/api/v1/chat/message/page', {
    params: {
      session_id: sessionId,
      page: String(page),
      page_size: String(pageSize),
    },
  }) as Promise<any>
}

export type ChatCitation = {
  id?: string
  ref?: string
  scope?: string
  kb_id?: string
  kb_name?: string
  doc_id?: string
  file_id?: string
  file_name?: string
  session_id?: string
  snippet?: string
  score?: number
}

/** SSE 流式对话；onDelta/onDone/onError/onSources 由调用方处理。 */
export async function streamChatCompletions(opts: {
  sessionId?: string
  message: string
  fileIds?: string[]
  /** 重新生成：复用该用户消息 ID，后端删除其后消息且不再新建用户轮次 */
  reuseUserMsgId?: string
  signal?: AbortSignal
  onDelta: (content: string) => void
  onSources?: (items: ChatCitation[]) => void
  onDone: (data: { session_id: string; message_id: string; user_msg_id?: string }) => void
  onError: (message: string, data?: { session_id?: string }) => void
}) {
  const token = getToken()
  const resp = await fetch('/api/v1/chat/completions', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: token } : {}),
    },
    body: JSON.stringify({
      session_id: opts.sessionId || undefined,
      message: opts.message,
      file_ids: opts.reuseUserMsgId ? [] : opts.fileIds || [],
      reuse_user_msg_id: opts.reuseUserMsgId || undefined,
    }),
    signal: opts.signal,
  })
  if (!resp.ok || !resp.body) {
    opts.onError('请求失败')
    return
  }

  const reader = resp.body.getReader()
  const decoder = new TextDecoder('utf-8')
  let buffer = ''
  let eventName = 'message'

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const parts = buffer.split('\n')
    buffer = parts.pop() || ''
    for (const line of parts) {
      const trimmed = line.replace(/\r$/, '')
      if (!trimmed) {
        eventName = 'message'
        continue
      }
      if (trimmed.startsWith('event:')) {
        eventName = trimmed.slice(6).trim()
        continue
      }
      if (!trimmed.startsWith('data:')) continue
      const raw = trimmed.slice(5).trim()
      let data: any
      try {
        data = JSON.parse(raw)
      } catch {
        continue
      }
      if (eventName === 'delta' && data?.content) {
        opts.onDelta(String(data.content))
      } else if (eventName === 'sources') {
        const items = Array.isArray(data?.items) ? (data.items as ChatCitation[]) : []
        opts.onSources?.(items)
      } else if (eventName === 'done') {
        opts.onDone({
          session_id: String(data.session_id || ''),
          message_id: String(data.message_id || ''),
          user_msg_id: data.user_msg_id ? String(data.user_msg_id) : undefined,
        })
      } else if (eventName === 'error') {
        opts.onError(String(data?.message || '生成失败'), {
          session_id: data?.session_id ? String(data.session_id) : undefined,
        })
      }
    }
  }
}
