import { request } from './http'
import type {
  Feedback,
  Flight,
  LoginData,
  News,
  Order,
  OrderCreatePayload,
  PageResult,
  Scenery,
  SearchData,
} from '../types'

export const authApi = {
  register: (data: { username: string; password: string; phone: string }) =>
    request<{ id: number }>({ url: '/auth/register', method: 'post', data }),
  login: (data: { username: string; password: string }) =>
    request<LoginData>({ url: '/auth/login', method: 'post', data }),
}

export const sceneryApi = {
  list: (page = 1, size = 8) =>
    request<PageResult<Scenery>>({ url: '/scenery', method: 'get', params: { page, size } }),
  detail: (id: number) =>
    request<Scenery>({ url: '/scenery/detail', method: 'get', params: { id } }),
}

export const newsApi = {
  list: (page = 1, size = 8) =>
    request<PageResult<News>>({ url: '/news', method: 'get', params: { page, size } }),
  detail: (id: number) =>
    request<News>({ url: '/news/detail', method: 'get', params: { id } }),
}

export const flightApi = {
  list: (route = '', page = 1, size = 10) =>
    request<PageResult<Flight>>({ url: '/flights', method: 'get', params: { route, page, size } }),
}

export const searchApi = {
  search: (kw: string) => request<SearchData>({ url: '/search', method: 'get', params: { kw } }),
}

export const feedbackApi = {
  list: (page = 1, size = 10) =>
    request<PageResult<Feedback>>({ url: '/feedback', method: 'get', params: { page, size } }),
  submit: (data: { nickname: string; content: string }) =>
    request<{ id: number }>({ url: '/feedback', method: 'post', data }),
}

export const orderApi = {
  create: (data: OrderCreatePayload) =>
    request<{ order_no: string }>({ url: '/orders', method: 'post', data }),
  list: (page = 1, size = 10) =>
    request<PageResult<Order>>({ url: '/orders', method: 'get', params: { page, size } }),
  detail: (id: number) => request<Order>({ url: '/orders/detail', method: 'get', params: { id } }),
  cancel: (id: number) => request<null>({ url: '/orders/cancel', method: 'post', params: { id } }),
}