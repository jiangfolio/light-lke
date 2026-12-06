import axios, { type AxiosInstance, type CreateAxiosDefaults } from 'axios'

export type CreateHttpClientOptions = {
  /** 由业务侧挂载拦截器（鉴权、解包、401 等） */
  setup?: (client: AxiosInstance) => void
}

/** 创建 Axios 实例；不含任何产品业务约定。 */
export function createHttpClient(
  axiosConfig: CreateAxiosDefaults = {},
  options: CreateHttpClientOptions = {},
): AxiosInstance {
  const client = axios.create({
    timeout: 30000,
    ...axiosConfig,
  })
  options.setup?.(client)
  return client
}
