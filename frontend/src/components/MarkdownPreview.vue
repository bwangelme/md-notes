<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import * as api from '../../bindings/md-notes/notesservice.js'
import { slug } from '../lib/markdown'
import { resolveLink } from '../lib/paths'
import { attempt, notePath, rendered, state, toast } from '../store'

const emit = defineEmits<{ scroll: [line: number]; open: [path: string]; rendered: []; leave: [] }>()
const el = ref<HTMLElement>()
let quietUntil = 0

watch(() => rendered.value.html, async () => {
  await nextTick()
  emit('rendered')
})
watch(() => state.doc?.id, () => { if (el.value) el.value.scrollTop = 0 }, { flush: 'post' })

/** Source lines and their offsets in the page, both increasing. */
function anchors(): { line: number; top: number }[] {
  const box = el.value!
  const base = box.getBoundingClientRect().top - box.scrollTop
  const out = [{ line: 0, top: 0 }]
  for (const node of box.querySelectorAll<HTMLElement>('[data-line]')) {
    const line = Number(node.dataset.line)
    const top = node.getBoundingClientRect().top - base
    const last = out[out.length - 1]
    if (line > last.line && top > last.top) out.push({ line, top })
  }
  const lines = (state.doc?.text.split('\n').length ?? 1)
  const last = out[out.length - 1]
  out.push({ line: Math.max(lines, last.line + 1), top: Math.max(box.scrollHeight, last.top + 1) })
  return out
}

function interpolate(points: { line: number; top: number }[], from: 'line' | 'top', value: number): number {
  const to = from === 'line' ? 'top' : 'line'
  let i = points.findIndex((p) => p[from] > value)
  if (i < 0) i = points.length - 1
  if (i === 0) return points[0][to]
  const a = points[i - 1]
  const b = points[i]
  return a[to] + ((value - a[from]) / (b[from] - a[from])) * (b[to] - a[to])
}

// Lines the synced text up slightly below the top edge, like the editor does.
const MARGIN = 20

function scrollToLine(line: number) {
  if (!el.value) return
  quietUntil = performance.now() + 150
  el.value.scrollTop = line <= 0 ? 0 : interpolate(anchors(), 'line', line) - MARGIN
}

function onScroll() {
  if (performance.now() <= quietUntil) return
  const top = el.value!.scrollTop
  emit('scroll', top <= 0 ? 0 : interpolate(anchors(), 'top', top + MARGIN))
}

function onClick(e: MouseEvent) {
  const link = (e.target as Element).closest('a')
  if (!link) return
  // Following it would replace the app itself.
  e.preventDefault()
  const href = link.getAttribute('href')
  if (!href || !state.doc) return
  if (href.startsWith('#')) {
    let id = href.slice(1)
    try { id = decodeURIComponent(id) } catch { /* use it as written */ }
    const target = [...el.value!.querySelectorAll<HTMLElement>('h1,h2,h3,h4,h5,h6')].find((h) => slug(h.textContent ?? '') === id.toLowerCase())
    target?.scrollIntoView({ block: 'start' })
  } else if (/^([a-z][a-z\d+.-]*:|\/\/)/i.test(href)) {
    attempt(() => api.OpenURL(href.startsWith('//') ? 'https:' + href : href))
  } else {
    const path = resolveLink(notePath(state.doc), href)
    if (path && /\.(md|markdown|txt)$/i.test(path)) emit('open', path)
    else if (path && /^diary\/\d{4}-\d{2}-\d{2}$/.test(path)) emit('open', path + '.md')
    else toast('只能打开笔记目录内的文档链接')
  }
}

defineExpose({ scrollToLine, focus: () => el.value?.focus() })
</script>

<template>
  <div ref="el" class="preview" tabindex="-1" aria-label="预览" @scroll.passive="onScroll" @click="onClick" @auxclick.prevent>
    <!-- Sanitized in lib/markdown.ts. -->
    <article class="prose" v-html="rendered.html" />
  </div>
</template>

<style scoped>
/* contain keeps positioned HTML inside a note from covering the app. */
.preview { height: 100%; overflow: auto; outline: none; contain: strict; user-select: text; -webkit-user-select: text; cursor: auto; }
.prose { max-width: 780px; margin: 0 auto; padding: 24px 32px 40vh; font-size: 15.5px; line-height: 1.8; overflow-wrap: break-word; }
.prose :deep(> :first-child) { margin-top: 0; }
.prose :deep(:is(h1, h2, h3, h4, h5, h6)) { margin: 1.6em 0 .6em; font-family: var(--font-serif); font-weight: 500; line-height: 1.35; }
.prose :deep(h1) { font-size: 2em; }
.prose :deep(h2) { font-size: 1.55em; }
.prose :deep(h3) { font-size: 1.25em; }
.prose :deep(:is(h4, h5, h6)) { font-size: 1.05em; font-weight: 600; }
.prose :deep(:is(p, ul, ol, blockquote, pre, table)) { margin: 0 0 1em; }
.prose :deep(:is(ul, ol)) { padding-left: 1.6em; }
.prose :deep(li > :is(ul, ol)) { margin-bottom: 0; }
.prose :deep(li.task) { list-style: none; position: relative; }
.prose :deep(li.task)::before { content: ''; position: absolute; left: -1.45em; top: .45em; width: .95em; height: .95em; border: 1.5px solid var(--border-strong); border-radius: 4px; }
.prose :deep(li.task.done)::before { content: '✓'; border-color: var(--accent); background: var(--accent); color: #141413; font-size: .95em; line-height: .8; text-align: center; box-sizing: border-box; }
.prose :deep(li.task.done) { color: var(--text-3); }
.prose :deep(a) { color: inherit; font-weight: 600; text-decoration: underline; text-underline-offset: 3px; text-decoration-thickness: 1px; cursor: pointer; }
.prose :deep(a:hover) { color: var(--accent-text); }
.prose :deep(code) { padding: .15em .4em; border-radius: 5px; background: var(--bg-code); font: .87em var(--font-mono); }
.prose :deep(pre) { padding: 14px 16px; border: 1px solid var(--border); border-radius: 12px; background: var(--bg-code); overflow-x: auto; line-height: 1.6; }
.prose :deep(pre code) { padding: 0; background: none; }
.prose :deep(blockquote) { padding: 12px 16px; border: 1px solid var(--info-border); border-radius: 12px; background: var(--info-bg); color: var(--info-text); }
.prose :deep(blockquote > :last-child) { margin-bottom: 0; }
.prose :deep(table) { display: block; width: max-content; max-width: 100%; overflow-x: auto; border-collapse: collapse; font-size: .93em; }
.prose :deep(:is(th, td)) { padding: 7px 14px 7px 0; border-bottom: 1px solid var(--border); text-align: left; }
.prose :deep(th) { font-weight: 600; border-color: var(--border-strong); }
.prose :deep(hr) { margin: 2em 0; border: 0; border-top: 1px solid var(--border); }
.prose :deep(img) { max-width: 100%; border-radius: 8px; }
</style>
