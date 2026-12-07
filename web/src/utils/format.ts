import type { Order } from '../types'

export function formatDateTime(value: string): string {
  if (!value) return '-'
  return value.replace('T', ' ').slice(0, 16)
}

export function formatMoney(value: number): string {
  return `¥${Number(value || 0).toFixed(2)}`
}

export const ORDER_STATUS: Record<number, { text: string; type: 'primary' | 'success' | 'info' | 'warning' | 'danger' }> = {
  1: { text: '已预订', type: 'warning' },
  2: { text: '已支付', type: 'success' },
  3: { text: '已取消', type: 'info' },
  4: { text: '已完成', type: 'primary' },
}

export function orderTypeText(order: Order): string {
  return order.order_type === 2 ? '景点门票' : '机票'
}