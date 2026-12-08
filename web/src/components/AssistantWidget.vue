<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  chatStream,
  confirmAction,
  deleteDocument,
  listDocuments,
  uploadDocument,
  type ActionCard,
  type Citation,
} from '../api/agent'
import { useUserStore } from '../stores/user'
import { mdToHtml } from '../utils/markdown'

interface Msg {
  role: 'user' | 'assistant'
  content: string
  thinking?: boolean
  tools?: string[]
  cites?: Citation[]
  actions?: ActionCard[]
}

const TOOL_LABELS: Record<string, string> = {
  search_travel_knowledge: '检索客服知识库',
  travel_search: '搜索景点/资讯',
  list_scenery: '景点列表',
  get_scenery: '景点详情',
  list_flights: '查询航班',
  get_news: '查看资讯',
  list_my_orders: '我的订单',
  get_my_order: '订单详情',
  request_create_order: '准备下单',
  request_cancel_order: '准备取消订单',
  request_submit_feedback: '准备提交反馈',
}

const store = useUserStore()
const open = ref(false)
const draft = ref('')
const sending = ref(false)
const sessionId = ref<number | null>(null)
const messages = ref<Msg[]>([])
const listRef = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const docsOpen = ref(false)
const docs = ref<Array<{ id: number; filename: string; chunk_count: number }>>([])
const uploading = ref(false)

const isAdmin = computed(() => Number((store.user as any)?.role || 0) === 1)
const loggedIn = computed(() => !!store.token)

const quickQuestions = [
  '有哪些景点可以预订？',
  '去九寨沟的机票还有吗？',
  '下单后可以取消吗？',
  '帮我看看我的订单',
]

// 会话与消息本地暂存：刷新页面后还能接上上次对话
const STORE_KEY = 'puanjing_assistant_v1'
const STORE_MAX = 40
const expandedCite = ref('')

function saveLocal() {
  if (!loggedIn.value) return
  try {
    const keep = messages.value
      .filter((m) => m.content || (m.tools && m.tools.length) || (m.actions && m.actions.length))
      .slice(-STORE_MAX)
    localStorage.setItem(
      STORE_KEY,
      JSON.stringify({
        sessionId: sessionId.value,
        messages: keep,
        uid: (store.user as any)?.id ?? null,
        at: Date.now(),
      }),
    )
  } catch {
    /* 隐私模式或超额时忽略 */
  }
}

let saveTimer: number | undefined
watch(
  messages,
  () => {
    if (saveTimer) window.clearTimeout(saveTimer)
    saveTimer = window.setTimeout(saveLocal, 600)
  },
  { deep: true },
)

onMounted(() => {
  try {
    const raw = localStorage.getItem(STORE_KEY)
    if (!raw) return
    const data = JSON.parse(raw)
    if (!data?.at || Date.now() - data.at > 7 * 24 * 3600 * 1000) {
      localStorage.removeItem(STORE_KEY)
      return
    }
    // 同一浏览器换账号时不要把上一个人的对话带过来
    if (data.uid != null && store.user?.id != null && Number(data.uid) !== Number(store.user.id)) {
      localStorage.removeItem(STORE_KEY)
      return
    }
    if (Array.isArray(data.messages) && data.messages.length) {
      messages.value = data.messages.map((m: Msg) => ({ ...m, thinking: false }))
      sessionId.value = data.sessionId ?? null
    }
  } catch {
    /* 忽略损坏缓存 */
  }
})

function scrollBottom() {
  nextTick(() => {
    const el = listRef.value
    if (el) el.scrollTop = el.scrollHeight
  })
}

function renderMd(text: string) {
  return mdToHtml(text || '')
}

function greeting(): string {
  return loggedIn.value
    ? '你好，我是璞安景旅行助手。可以帮你查景点、查机票、看订单，也能回答退改和出行问题。'
    : '请先登录后再使用助手（下单、查订单需要你的账号）。'
}

function toggle() {
  open.value = !open.value
  if (open.value && !messages.value.length) {
    messages.value.push({ role: 'assistant', content: greeting() })
  }
  scrollBottom()
}

function newChat() {
  sessionId.value = null
  expandedCite.value = ''
  messages.value = [
    { role: 'assistant', content: '新对话开始。想查什么景点或航班？' },
  ]
  localStorage.removeItem(STORE_KEY)
}

function toggleCite(key: string) {
  expandedCite.value = expandedCite.value === key ? '' : key
}

watch(
  () => store.token,
  (t) => {
    if (!t) {
      messages.value = []
      sessionId.value = null
      expandedCite.value = ''
      try {
        localStorage.removeItem(STORE_KEY)
      } catch {
        /* ignore */
      }
    }
  },
)

async function send(text?: string) {
  const content = (text ?? draft.value).trim()
  if (!content || sending.value) return
  if (!loggedIn.value) {
    ElMessage.warning('请先登录')
    return
  }
  draft.value = ''
  messages.value.push({ role: 'user', content })
  messages.value.push({ role: 'assistant', content: '', tools: [], cites: [], actions: [] })
  let idx = messages.value.length - 1
  sending.value = true
  scrollBottom()

  const ensure = () => {
    const cur = messages.value[idx]
    if (cur.thinking) {
      messages.value.push({ role: 'assistant', content: '', tools: [], cites: [], actions: [] })
      idx = messages.value.length - 1
    }
    return messages.value[idx]
  }

  await chatStream(content, sessionId.value, {
    onToken: (t) => {
      ensure().content += t
      scrollBottom()
    },
    onTool: (name) => {
      messages.value[idx].thinking = true
      messages.value.push({ role: 'assistant', content: '', tools: [], cites: [], actions: [] })
      idx = messages.value.length - 1
      const proc = messages.value[idx - 1]
      proc.tools!.push(TOOL_LABELS[name] || name)
      scrollBottom()
    },
    onAction: (a) => {
      ensure().actions!.push({ ...a, status: 'pending' })
      scrollBottom()
    },
    onCitation: (items) => {
      const m = ensure()
      items.forEach((c) => {
        if (!m.cites!.some((x) => x.title === c.title && x.chunk === c.chunk)) m.cites!.push(c)
      })
      scrollBottom()
    },
    onSession: (id) => {
      sessionId.value = id
    },
    onDone: (reply) => {
      const m = messages.value[idx]
      if (!m.content && reply) m.content = reply
      if (!m.content && !(m.actions || []).length) m.content = '（没有返回内容，请换个说法再试）'
      scrollBottom()
    },
    onError: (msg) => {
      messages.value[idx].content = `助手暂时不可用：${msg}`
    },
  })
  sending.value = false
  scrollBottom()
}

async function onConfirm(action: ActionCard, approve: boolean) {
  if (action.status !== 'pending') return
  try {
    const res = await confirmAction(action.ticket_id, approve)
    if (res?.ok) {
      action.status = approve ? 'confirmed' : 'rejected'
      if (approve && res.result) {
        const r = res.result
        messages.value.push({
          role: 'assistant',
          content: r.order_no
            ? `已为你下单：订单号 ${r.order_no}，可在「我的订单」查看。`
            : '已提交。',
        })
      }
    } else {
      ElMessage.error(res?.message || '操作失败')
    }
  } catch (e: any) {
    ElMessage.error(e?.message || '确认失败')
  }
  scrollBottom()
}

function triggerUpload() {
  fileInput.value?.click()
}

async function openDocs() {
  docsOpen.value = true
  const data = await listDocuments()
  docs.value = data || []
}

async function onFilePick(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (file.size > 8 * 1024 * 1024) {
    ElMessage.warning('文件超过 8MB，请拆分后再传')
    return
  }
  uploading.value = true
  try {
    const res = await uploadDocument(file)
    if (res.code === 0) {
      ElMessage.success(`已入库 ${res.data.chunks} 段，全站用户都可被助手引用`)
      const data = await listDocuments()
      docs.value = data || []
    } else {
      ElMessage.error(res.detail || respMsg(res) || '上传失败')
    }
  } catch (e: any) {
    ElMessage.error(e?.message || '上传失败')
  } finally {
    uploading.value = false
  }
}

function respMsg(res: any): string {
  return res?.msg || res?.message || ''
}

async function removeDoc(id: number) {
  const res = await deleteDocument(id)
  if (res.code === 0) {
    docs.value = docs.value.filter((d) => d.id !== id)
  } else {
    ElMessage.error('删除失败')
  }
}
</script>

<template>
  <div class="assistant-root">
    <transition name="panel">
      <section v-if="open" class="panel">
        <header class="panel-head">
          <div class="head-title">
            <span class="dot"></span>
            <span>璞安景旅行助手</span>
          </div>
          <div class="head-actions">
            <button class="mini" type="button" @click="newChat">新对话</button>
            <button v-if="isAdmin" class="mini" type="button" @click="openDocs">知识库</button>
            <button class="mini ghost" type="button" @click="open = false">收起</button>
          </div>
        </header>

        <div ref="listRef" class="panel-body">
          <div
            v-for="(m, i) in messages"
            :key="i"
            :class="['msg', m.role, m.thinking ? 'is-thinking' : '']"
          >
            <div class="bubble">
              <div v-if="m.content" class="md" v-html="renderMd(m.content)"></div>

              <div v-if="m.tools && m.tools.length" class="tool-row">
                <span v-for="(t, k) in m.tools" :key="k" class="tool-chip">🔍 {{ t }}</span>
              </div>

              <div v-if="m.cites && m.cites.length" class="cite-box">
                <div class="cite-title">📎 引用来源</div>
                <div class="cite-list">
                  <span
                    v-for="(c, k) in m.cites"
                    :key="k"
                    class="cite-item"
                    :class="{ active: expandedCite === `${i}-${k}` }"
                    @click="toggleCite(`${i}-${k}`)"
                  >
                    {{ c.title }} · 第{{ c.chunk }}段
                  </span>
                </div>
                <div
                  v-if="m.cites.some((_, k) => expandedCite === `${i}-${k}`)"
                  class="cite-snippet"
                >
                  {{ m.cites.find((_, k) => expandedCite === `${i}-${k}`)?.snippet }}
                </div>
              </div>

              <div v-for="(a, j) in (m.actions || [])" :key="j" class="action-card">
                <div class="action-summary">📝 {{ a.summary }}</div>
                <div v-if="a.status === 'pending'" class="action-btns">
                  <el-button type="primary" size="small" @click="onConfirm(a, true)">确认提交</el-button>
                  <el-button size="small" @click="onConfirm(a, false)">取消</el-button>
                </div>
                <div v-else-if="a.status === 'confirmed'" class="action-done">✅ 已提交</div>
                <div v-else class="action-done muted">已取消</div>
              </div>
            </div>
          </div>

          <div v-if="sending && messages[messages.length - 1]?.content === ''" class="typing">
            正在思考…
          </div>
        </div>

        <div v-if="!sending && messages.length <= 2" class="quick-row">
          <span v-for="q in quickQuestions" :key="q" class="quick-chip" @click="send(q)">{{ q }}</span>
        </div>

        <footer class="panel-foot">
          <textarea
            v-model="draft"
            class="chat-input"
            rows="1"
            placeholder="问景点、航班、退改政策…"
            @keydown.enter.exact.prevent="send()"
          ></textarea>
          <button class="send-btn" type="button" :disabled="sending" @click="send()">
            {{ sending ? '生成中' : '发送' }}
          </button>
        </footer>
      </section>
    </transition>

    <button class="fab" type="button" @click="toggle">
      <span v-if="!open">✈️ 助手</span>
      <span v-else>×</span>
    </button>

    <el-dialog v-model="docsOpen" title="客服知识库（全站共享）" width="420px" style="max-width: 92vw">
      <p class="docs-tip">
        上传退改政策、FAQ、目的地介绍等 txt/md 文本，助手回答时会引用并给出出处。
      </p>
      <input
        ref="fileInput"
        type="file"
        accept=".txt,.md"
        style="display: none"
        @change="onFilePick"
      />
      <el-button type="primary" :loading="uploading" @click="triggerUpload">
        选择文件上传
      </el-button>
      <div class="doc-list">
        <div v-for="d in docs" :key="d.id" class="doc-item">
          <div class="doc-name">{{ d.filename }}</div>
          <div class="doc-meta">{{ d.chunk_count }} 段</div>
          <el-button link type="danger" @click="removeDoc(d.id)">删除</el-button>
        </div>
        <div v-if="!docs.length" class="doc-empty">还没有上传任何资料</div>
      </div>
    </el-dialog>
  </div>
</template>

<style scoped>
.assistant-root {
  position: fixed;
  right: 24px;
  bottom: 32px;
  z-index: 3000;
}
.fab {
  height: 48px;
  padding: 0 20px;
  border-radius: 999px;
  border: none;
  cursor: pointer;
  color: #fff;
  font-size: 15px;
  font-weight: 600;
  background: linear-gradient(135deg, #2f7d5d, #4aa97c);
  box-shadow: 0 8px 24px rgba(47, 125, 93, 0.32);
}
.panel {
  position: absolute;
  right: 0;
  bottom: 60px;
  width: min(384px, calc(100vw - 32px));
  height: min(560px, calc(100vh - 140px));
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 18px 48px rgba(15, 40, 30, 0.2);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  background: linear-gradient(135deg, #2f7d5d, #4aa97c);
  color: #fff;
}
.head-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 14px;
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #b6f0d1;
  box-shadow: 0 0 0 3px rgba(255, 255, 255, 0.18);
}
.head-actions {
  display: flex;
  gap: 6px;
}
.mini {
  border: 1px solid rgba(255, 255, 255, 0.4);
  background: rgba(255, 255, 255, 0.14);
  color: #fff;
  border-radius: 999px;
  font-size: 12px;
  padding: 3px 10px;
  cursor: pointer;
}
.mini.ghost {
  background: transparent;
}
.panel-body {
  flex: 1;
  overflow-y: auto;
  padding: 14px;
  background: #f7faf8;
}
.msg {
  display: flex;
  margin-bottom: 12px;
}
.msg.user {
  justify-content: flex-end;
}
.bubble {
  max-width: 84%;
  padding: 10px 12px;
  border-radius: 12px;
  background: #fff;
  border: 1px solid #e6efe9;
  font-size: 13px;
  line-height: 1.65;
  color: #24312b;
  word-break: break-word;
}
.msg.user .bubble {
  background: #2f7d5d;
  border-color: #2f7d5d;
  color: #fff;
}
.msg.is-thinking .bubble {
  background: #f2f6f3;
  border-style: dashed;
  color: #5a6b62;
}
.md :deep(.md-p) {
  margin: 0 0 6px;
}
.md :deep(.md-h) {
  font-weight: 700;
  margin: 8px 0 4px;
}
.md :deep(.md-q) {
  margin: 4px 0;
  padding-left: 8px;
  border-left: 3px solid #cfe6d9;
  color: #4c6058;
}
.md :deep(.md-li) {
  margin: 2px 0;
}
.md :deep(.md-hr) {
  border: none;
  border-top: 1px dashed #dbe7e0;
  margin: 8px 0;
}
.md :deep(.md-gap) {
  height: 5px;
}
.md :deep(code) {
  background: rgba(0, 0, 0, 0.06);
  border-radius: 3px;
  padding: 0 3px;
}
.tool-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}
.tool-chip {
  font-size: 11px;
  color: #5d7268;
  background: #fff;
  border: 1px solid #e0ebe5;
  border-radius: 999px;
  padding: 2px 8px;
}
.cite-box {
  margin-top: 8px;
  padding-top: 6px;
  border-top: 1px dashed #e0ebe5;
}
.cite-title {
  font-size: 11px;
  color: #6b7d74;
  margin-bottom: 4px;
}
.cite-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.cite-item {
  font-size: 11px;
  color: #2f7d5d;
  background: #eef7f2;
  border: 1px solid #cfe6d9;
  border-radius: 6px;
  padding: 2px 8px;
  cursor: pointer;
  user-select: none;
}
.cite-item:hover,
.cite-item.active {
  background: #dff0e7;
  border-color: #a8d5bf;
}
.cite-snippet {
  margin-top: 6px;
  padding: 8px 10px;
  border-radius: 8px;
  background: #f7faf8;
  border: 1px dashed #d6e5dd;
  font-size: 12px;
  line-height: 1.6;
  color: #4c6058;
  white-space: pre-wrap;
  max-height: 140px;
  overflow-y: auto;
}
.action-card {
  margin-top: 10px;
  padding: 10px;
  border-radius: 10px;
  background: #fef7ee;
  border: 1px solid #f6e1c6;
}
.action-summary {
  font-size: 12.5px;
  color: #8b5a1f;
}
.action-btns {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}
.action-done {
  margin-top: 6px;
  font-size: 12px;
  color: #2f7d5d;
}
.action-done.muted {
  color: #93a29a;
}
.typing {
  font-size: 12px;
  color: #93a29a;
  padding-left: 4px;
}
.quick-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 8px 12px;
  background: #fff;
  border-top: 1px solid #eef3f0;
}
.quick-chip {
  font-size: 12px;
  color: #2f7d5d;
  border: 1px solid #cfe6d9;
  background: #f5fbf8;
  border-radius: 999px;
  padding: 3px 10px;
  cursor: pointer;
}
.panel-foot {
  display: flex;
  gap: 8px;
  align-items: flex-end;
  padding: 10px 12px 12px;
  background: #fff;
  border-top: 1px solid #eef3f0;
}
.chat-input {
  flex: 1;
  min-width: 0;
  box-sizing: border-box;
  resize: none;
  border: 1px solid #dfe9e3;
  border-radius: 10px;
  padding: 8px 10px;
  font-size: 13px;
  line-height: 1.5;
  font-family: inherit;
  outline: none;
  max-height: 84px;
}
.chat-input:focus {
  border-color: #4aa97c;
}
.send-btn {
  height: 34px;
  padding: 0 16px;
  border: none;
  border-radius: 10px;
  background: #2f7d5d;
  color: #fff;
  font-size: 13px;
  cursor: pointer;
}
.send-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.docs-tip {
  font-size: 12.5px;
  color: #6b7d74;
  margin: 0 0 10px;
}
.doc-list {
  margin-top: 12px;
  max-height: 220px;
  overflow-y: auto;
}
.doc-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
  border-bottom: 1px solid #eef3f0;
}
.doc-name {
  flex: 1;
  font-size: 13px;
  color: #24312b;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.doc-meta {
  font-size: 12px;
  color: #93a29a;
}
.doc-empty {
  font-size: 12.5px;
  color: #93a29a;
  text-align: center;
  padding: 16px 0;
}
.panel-enter-active,
.panel-leave-active {
  transition: all 0.18s ease;
}
.panel-enter-from,
.panel-leave-to {
  opacity: 0;
  transform: translateY(10px);
}

@media (max-width: 480px) {
  .assistant-root {
    right: 12px;
    bottom: 14px;
  }
  .fab {
    height: 42px;
    padding: 0 14px;
    font-size: 14px;
  }
  .panel {
    bottom: 52px;
    border-radius: 14px;
  }
  .bubble {
    max-width: 92%;
  }
}
</style>
