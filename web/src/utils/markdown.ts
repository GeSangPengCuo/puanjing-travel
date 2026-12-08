// 轻量 Markdown -> HTML（Vue 端渲染助手回复用），先转义再套语法
function escapeHtml(text: string): string {
  return String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

function inline(text: string): string {
  return text
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '$1')
}

export function mdToHtml(md: string): string {
  if (!md) return ''
  const lines = escapeHtml(md).replace(/\r\n/g, '\n').split('\n')
  const out: string[] = []
  for (const raw of lines) {
    const line = raw.trim()
    if (!line) {
      out.push('<div class="md-gap"></div>')
      continue
    }
    if (/^(-{3,}|\*{3,}|_{3,})$/.test(line)) {
      out.push('<hr class="md-hr" />')
      continue
    }
    const h = line.match(/^(#{1,5})\s+(.*)$/)
    if (h) {
      out.push(`<div class="md-h">${inline(h[2])}</div>`)
      continue
    }
    const q = line.match(/^&gt;\s?(.*)$/)
    if (q) {
      out.push(`<div class="md-q">${inline(q[1])}</div>`)
      continue
    }
    const ul = line.match(/^[-*•]\s+(.*)$/)
    if (ul) {
      out.push(`<div class="md-li">• ${inline(ul[1])}</div>`)
      continue
    }
    const ol = line.match(/^(\d+)[.、)]\s+(.*)$/)
    if (ol) {
      out.push(`<div class="md-li">${ol[1]}. ${inline(ol[2])}</div>`)
      continue
    }
    out.push(`<div class="md-p">${inline(line)}</div>`)
  }
  return out.join('')
}
