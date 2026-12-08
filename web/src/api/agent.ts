// 智能助手 API：统一走 agent-hub（同源 /agent/v1），与业务后端 /api/v1 区分
import { useUserStore } from '../stores/user'

// 注意：nginx 里 /agent/ 是独立反向代理，不能拼在 /travel/ 前缀下（会被 /travel/ 的 alias 吃掉）
function agentBase(): string {
  return import.meta.env.VITE_AGENT_BASE || '/agent/v1'
}

function authHeaders(): Record<string, string> {
  const store = useUserStore()
  return store.token ? { Authorization: `Bearer ${store.token}` } : {}
}

export interface Citation {
  title: string
  chunk: number
  snippet: string
}

export interface ActionCard {
  ticket_id: string
  tool: string
  summary: string
  params?: Record<string, unknown>
  expires_in?: number
  status?: 'pending' | 'confirmed' | 'rejected'
}

export interface StreamHandlers {
  onToken?: (text: string) => void
  onTool?: (name: string, args?: Record<string, unknown>) => void
  onAction?: (action: ActionCard) => void
  onCitation?: (items: Citation[]) => void
  onSession?: (id: number) => void
  onDone?: (reply: string, sessionId?: number) => void
  onError?: (message: string) => void
}

function parseBlock(raw: string): { event: string; data: any } | null {
  let event = 'message'
  const dataLines: string[] = []
  raw.split('\n').forEach((line) => {
    if (line.startsWith('event:')) event = line.slice(6).trim()
    else if (line.startsWith('data:')) dataLines.push(line.slice(5).trim())
  })
  if (!dataLines.length) return null
  try {
    return { event, data: JSON.parse(dataLines.join('\n')) }
  } catch {
    return null
  }
}

// 浏览器端真流式（SSE）
export async function chatStream(
  message: string,
  sessionId: number | null,
  handlers: StreamHandlers,
): Promise<void> {
  const h = handlers
  try {
    const resp = await fetch(`${agentBase()}/chat`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...authHeaders() },
      body: JSON.stringify({ app: 'travel', message, session_id: sessionId || null }),
    })
    if (resp.status === 401) {
      h.onError?.('请先登录后再使用助手')
      return
    }
    if (!resp.ok || !resp.body) {
      h.onError?.(`助手服务返回 ${resp.status}`)
      return
    }
    const reader = resp.body.getReader()
    const decoder = new TextDecoder('utf-8')
    let buffer = ''
    let finalReply = ''
    let sid: number | undefined
    for (;;) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      let idx = buffer.indexOf('\n\n')
      while (idx >= 0) {
        const ev = parseBlock(buffer.slice(0, idx))
        buffer = buffer.slice(idx + 2)
        if (ev) {
          if (ev.event === 'token') h.onToken?.(ev.data.delta || '')
          else if (ev.event === 'tool_call') h.onTool?.(ev.data.name, ev.data.args)
          else if (ev.event === 'action') h.onAction?.(ev.data)
          else if (ev.event === 'citation') h.onCitation?.(ev.data.items || [])
          else if (ev.event === 'session') {
            sid = ev.data.session_id
            h.onSession?.(ev.data.session_id)
          } else if (ev.event === 'done') finalReply = ev.data.reply || ''
          else if (ev.event === 'error') h.onError?.(ev.data.message || '助手处理失败')
        }
        idx = buffer.indexOf('\n\n')
      }
    }
    h.onDone?.(finalReply, sid)
  } catch (e: any) {
    h.onError?.(e?.message || '网络异常')
  }
}

export async function confirmAction(ticketId: string, approve: boolean) {
  const resp = await fetch(`${agentBase()}/actions/confirm`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: JSON.stringify({ ticket_id: ticketId, approve, app: 'travel' }),
  })
  return resp.json()
}

export async function listDocuments() {
  const resp = await fetch(`${agentBase()}/knowledge/documents?app=travel`, {
    headers: authHeaders(),
  })
  const body = await resp.json()
  return body.code === 0 ? body.data : []
}

export async function uploadDocument(file: File) {
  const form = new FormData()
  form.append('file', file)
  form.append('app', 'travel')
  const resp = await fetch(`${agentBase()}/knowledge/upload`, {
    method: 'POST',
    headers: authHeaders(),
    body: form,
  })
  return resp.json()
}

export async function deleteDocument(id: number) {
  const resp = await fetch(`${agentBase()}/knowledge/documents/${id}?app=travel`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  return resp.json()
}

export function agentApiBase() {
  return agentBase()
}
