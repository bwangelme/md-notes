<script setup lang="ts">
import '@fontsource-variable/jetbrains-mono'
import '@fontsource-variable/jetbrains-mono/wght-italic.css'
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
@font-face {
  font-family: "Source Han Serif CN";
  src: url("../assets/SourceHanSerifCN-VF.woff2") format("woff2");
  font-style: normal;
  font-weight: 200 900;
  font-display: swap;
}

/* contain keeps positioned HTML inside a note from covering the app. */
.preview {
  height: 100%;
  overflow: auto;
  outline: none;
  contain: strict;
  user-select: text;
  -webkit-user-select: text;
  cursor: auto;
  background: var(--preview-bg);
  color: var(--preview-text);
}

/* Reading palette adapted from Pico.css v1.5.2 (MIT). */
.preview {
  --preview-bg: #fff;
  --preview-text: #415462;
  --preview-heading: #1b2832;
  --preview-muted: #596b78;
  --preview-line: #e1e6eb;
  --preview-subtle: #f6f8f9;
  --preview-code: #edf0f3;
  --preview-link: #087b9e;
  --preview-link-hover: #08617c;
}

:global(:root[data-theme="dark"] .preview) {
  --preview-bg: #11191f;
  --preview-text: #bbc6ce;
  --preview-heading: #edf0f3;
  --preview-muted: #a2afb9;
  --preview-line: #2b3b47;
  --preview-subtle: #141e26;
  --preview-code: #18232c;
  --preview-link: #53c3e7;
  --preview-link-hover: #8adbf5;
}

.prose {
  max-width: 780px;
  margin: 0 auto;
  padding: 24px clamp(16px, 5%, 44px) 40vh;
  font-family: "Source Han Serif CN", var(--font-serif);
  font-size: 16px;
  font-weight: 400;
  line-height: 1.8;
  overflow-wrap: anywhere;
}

.prose :deep(:is(h1, h2, h3, h4, h5, h6)) {
  margin: 1.5em 0 .6em;
  scroll-margin-block-start: 20px;
  color: var(--preview-heading);
  font-weight: 600;
  line-height: 1.3;
}
.prose :deep(h1) { font-size: 2em; }
.prose :deep(h2) { font-size: 1.65em; }
.prose :deep(h3) { font-size: 1.35em; }
.prose :deep(h4) { font-size: 1.15em; }
.prose :deep(h5) { font-size: 1em; }
.prose :deep(h6) { font-size: .95em; color: var(--preview-muted); }

.prose :deep(:is(p, ul, ol, blockquote, pre, table)) { margin: 0 0 1.25em; }
.prose > :deep(:first-child) { margin-top: 0; }
.prose :deep(p:not(li p, blockquote p, td p, th p)) { text-indent: 2em; }

.prose :deep(:is(ul, ol)) { padding-inline-start: 1.65em; }
.prose :deep(li + li) { margin-block-start: .25em; }
.prose :deep(li > :is(ul, ol)) { margin: .25em 0 0; }
.prose :deep(li.task) { list-style: none; position: relative; }
.prose :deep(li.task)::before {
  content: '';
  position: absolute;
  inset-inline-start: -1.45em;
  top: .44em;
  width: .95em;
  height: .95em;
  box-sizing: border-box;
  border: 1.5px solid var(--preview-muted);
  border-radius: 4px;
}
.prose :deep(li.task.done)::before {
  content: '✓';
  border-color: var(--preview-link);
  background: var(--preview-link);
  color: var(--preview-bg);
  line-height: .85;
  text-align: center;
}
.prose :deep(li.task.done) { color: var(--preview-muted); }

.prose :deep(a) {
  color: var(--preview-link);
  text-decoration: underline;
  text-underline-offset: .18em;
  text-decoration-thickness: 1px;
}
.prose :deep(a:is(:hover, :focus-visible)) { color: var(--preview-link-hover); }

.prose :deep(:is(code, kbd)) {
  padding: .15em .35em;
  border-radius: 4px;
  background: var(--preview-code);
  font-family: "JetBrains Mono Variable", var(--font-mono);
  font-size: .875em;
}
.prose :deep(pre) {
  padding: .85em 1em;
  border: 1px solid var(--preview-line);
  border-radius: 6px;
  background: var(--preview-code);
  overflow-x: auto;
  font-family: "JetBrains Mono Variable", var(--font-mono);
  line-height: 1.6;
}
.prose :deep(pre code) { padding: 0; background: none; }

.prose :deep(blockquote) {
  padding: .6em 1em;
  border-inline-start: 4px solid var(--preview-line);
  background: var(--preview-subtle);
  color: var(--preview-muted);
}
.prose :deep(blockquote > :last-child) { margin-bottom: 0; }

.prose :deep(table) {
  display: block;
  width: max-content;
  max-width: 100%;
  overflow-x: auto;
  overflow-wrap: normal;
  border-collapse: collapse;
  font-size: .9em;
}
.prose :deep(:is(th, td)) { padding: .5em .85em; border-bottom: 1px solid var(--preview-line); }
.prose :deep(th) { border-bottom-width: 2px; color: var(--preview-heading); text-align: start; }
.prose :deep(tbody tr:nth-child(odd)) { background: var(--preview-subtle); }
.prose :deep(hr) { margin: 1.75em 0; border: 0; border-top: 1px solid var(--preview-line); }
.prose :deep(img) { max-width: 100%; height: auto; border-radius: 6px; }
</style>
