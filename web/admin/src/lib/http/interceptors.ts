import type { AxiosInstance, AxiosResponse, InternalAxiosRequestConfig } from 'axios'

const TOKEN_KEY = 'token'

/** 与 common/response.Body 对齐：三字段常驻，失败时 data 为 null */
type ApiBody = {
  code: number
  message: string
  data: unknown
}

export type HttpInterceptorOptions = {
  /** 返回 true 表示公开页，401 时不强制跳转登录 */
  isPublicPath?: (pathname: string) => boolean
}

/** 默认仅登录页视为公开 */
function defaultIsPublicPath(pathname: string) {
  return pathname.startsWith('/login')
}

/**
 * 挂载统一请求/响应拦截：注入 token、解包 code/data、处理 401。
 */
export function setupInterceptors(
  client: AxiosInstance,
  options: HttpInterceptorOptions = {},
) {
  const isPublicPath = options.isPublicPath ?? defaultIsPublicPath

  client.interceptors.request.use((config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem(TOKEN_KEY)
    if (token) {
      // 后端 Auth 拒绝 Bearer 前缀，直接传原始 token
      config.headers.Authorization = token
    }
    return config
  })

  client.interceptors.response.use(
    (response: AxiosResponse) => {
      const body = response.data as ApiBody
      // 非统一包络（如文件流）原样返回
      if (body == null || typeof body !== 'object' || !('code' in body)) {
        return response.data
      }
      if (body.code === 200) {
        return body.data
      }
      if (body.code === 401) {
        localStorage.removeItem(TOKEN_KEY)
        if (typeof window !== 'undefined') {
          const path = window.location.pathname
          if (!isPublicPath(path)) {
            window.location.href = `/login?redirect=${encodeURIComponent(path + window.location.search)}`
          }
        }
      }
      return Promise.reject({ code: body.code, message: body.message })
    },
    (error) => {
      const message = error?.message || '网络异常'
      return Promise.reject({ code: -1, message })
    },
  )
}
