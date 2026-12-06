import { createHttpClient } from './createClient'
import { setupInterceptors } from './interceptors'

/** 默认 HTTP 客户端：无服务前缀，路径写在各 src/api/** 请求文件中 */
export const http = createHttpClient({}, { setup: (client) => setupInterceptors(client) })

export { createHttpClient, type CreateHttpClientOptions } from './createClient'
export { setupInterceptors, type HttpInterceptorOptions } from './interceptors'
