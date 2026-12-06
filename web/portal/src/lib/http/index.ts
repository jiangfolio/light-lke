import { createHttpClient } from './createClient'
import { setupInterceptors } from './interceptors'

/** 门户 HTTP 客户端：公开页 401 不强制跳登录 */
export const http = createHttpClient(
  {},
  {
    setup: (client) =>
      setupInterceptors(client, {
        isPublicPath: (path) =>
          path === '/' ||
          path === '/home' ||
          path.startsWith('/login') ||
          path.startsWith('/register'),
      }),
  },
)

export { createHttpClient, type CreateHttpClientOptions } from './createClient'
export { setupInterceptors, type HttpInterceptorOptions } from './interceptors'
