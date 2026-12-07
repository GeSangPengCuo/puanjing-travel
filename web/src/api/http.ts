import axios, { type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from '../stores/user'

export interface ApiBody<T> {
  code: number
  msg: string
  data: T
}

const apiBase = import.meta.env.VITE_API_BASE || '/api/v1'

const instance = axios.create({
  baseURL: apiBase,
  timeout: 10000,
})

instance.interceptors.request.use((config) => {
  const store = useUserStore()
  if (store.token) {
    config.headers.Authorization = `Bearer ${store.token}`
  }
  return config
})

instance.interceptors.response.use(
  (response) => {
    const body = response.data as ApiBody<unknown>
    if (body.code !== 0) {
      ElMessage.error(body.msg || '请求失败')
      return Promise.reject(new Error(body.msg || '请求失败'))
    }
    return response
  },
  (error) => {
    const status = error.response?.status
    if (status === 401) {
      const store = useUserStore()
      store.clear()
      ElMessage.error('登录已过期，请重新登录')
      window.location.assign(import.meta.env.BASE_URL + 'login')
    } else if (status === 429) {
      ElMessage.error('请求过于频繁，请稍后再试')
    } else {
      ElMessage.error(error.response?.data?.msg || '网络异常，请稍后重试')
    }
    return Promise.reject(error)
  },
)

export async function request<T>(config: AxiosRequestConfig): Promise<ApiBody<T>> {
  const response = await instance.request<ApiBody<T>>(config)
  return response.data
}