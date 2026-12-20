import type { ApiEnvelope } from '../types'

const API_BASE = import.meta.env.VITE_API_BASE_URL || ''

export class ApiError extends Error {
  code: number
  statusCode: number

  constructor(message: string, code: number, statusCode: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.statusCode = statusCode
  }
}

interface RequestOptions {
  url: string
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  data?: Record<string, unknown>
  token?: string
}

export function request<T>(options: RequestOptions): Promise<T> {
  return new Promise((resolve, reject) => {
    uni.request({
      url: API_BASE + options.url,
      method: options.method ?? 'GET',
      data: options.data,
      header: {
        'Content-Type': 'application/json',
        ...(options.token ? { Authorization: `Bearer ${options.token}` } : {}),
      },
      success: (res) => {
        const status = res.statusCode
        const body = res.data as ApiEnvelope<T> | undefined
        if (status >= 200 && status < 300 && body && body.code === 0) {
          resolve(body.data)
          return
        }
        const message = body?.message || '请求失败，请稍后重试'
        reject(new ApiError(message, body?.code ?? -1, status))
      },
      fail: () => {
        reject(new ApiError('网络异常，请检查网络后重试', -1, 0))
      },
    })
  })
}
