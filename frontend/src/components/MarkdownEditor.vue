<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { EditorState, Prec, type Extension } from '@codemirror/state'
import { EditorView, drawSelection, highlightActiveLine, highlightSpecialChars, keymap, placeholder } from '@codemirror/view'
import { defaultKeymap, history, historyKeymap, indentWithTab, isolateHistory } from '@codemirror/commands'
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { markdown, markdownKeymap, markdownLanguage } from '@codemirror/lang-markdown'
import { highlightSelectionMatches, search, searchKeymap } from '@codemirror/search'
import { tags as t } from '@lezer/highlight'
import { editorKeys } from '../lib/editorKeys'
import { edit, state as app, type OpenDoc } from '../store'

const emit = defineEmits<{ scroll: [line: number] }>()
const host = ref<HTMLElement>()
let view: EditorView | undefined
let quietUntil = 0

const theme = EditorView.theme({
  '&': { height: '100%', color: 'var(--text)', backgroundColor: 'transparent', fontSize: '14.5px' },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '1.75', overflow: 'auto' },
  '.cm-content': { padding: '20px 0 40vh', caretColor: 'var(--accent)' },
  '.cm-line': { padding: '0 28px' },
  '.cm-cursor': { borderLeftColor: 'var(--accent)', borderLeftWidth: '2px' },
  '.cm-activeLine': { backgroundColor: 'transparent' },
  '&.cm-focused .cm-activeLine': { backgroundColor: 'color-mix(in srgb, var(--bg-side) 70%, transparent)' },
  '.cm-selectionBackground, &.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground': { background: 'var(--accent-soft)' },
  '.cm-selectionMatch': { backgroundColor: 'var(--accent-soft)' },
  '.cm-searchMatch': { backgroundColor: 'var(--accent-soft)', outline: '1px solid var(--accent)' },
  '.cm-searchMatch-selected': { backgroundColor: 'var(--accent)', color: '#141413' },
  '.cm-placeholder': { color: 'var(--text-3)' },
  '.cm-panels': { backgroundColor: 'var(--bg-side)', color: 'var(--text)', borderColor: 'var(--border)' },
  '.cm-panel.cm-search': { padding: '8px 28px 8px 12px', fontFamily: 'var(--font-ui)' },
  '.cm-panel.cm-search label': { fontSize: '13px' },
  '.cm-textfield': { border: '1px solid var(--border-strong)', borderRadius: '6px', backgroundColor: 'var(--bg)', padding: '3px 8px', fontSize: '13px' },
  '.cm-button': { border: '1px solid var(--border-strong)', borderRadius: '6px', backgroundColor: 'var(--bg)', backgroundImage: 'none', padding: '3px 10px', fontSize: '13px' },
})

const highlight = HighlightStyle.define([
  { tag: t.heading, color: 'var(--text)', fontWeight: '700' },
  { tag: t.heading1, fontSize: '1.3em' },
  { tag: t.heading2, fontSize: '1.15em' },
  { tag: [t.processingInstruction, t.contentSeparator, t.labelName], color: 'var(--accent-text)', fontWeight: '400' },
  { tag: t.strong, fontWeight: '700' },
  { tag: t.emphasis, fontStyle: 'italic' },
  { tag: t.strikethrough, textDecoration: 'line-through' },
  { tag: t.link, color: 'var(--accent-text)' },
  { tag: t.url, color: 'var(--text-3)' },
  { tag: t.monospace, color: 'var(--syn-string)' },
  { tag: t.quote, color: 'var(--text-2)' },
  { tag: [t.comment, t.meta], color: 'var(--syn-comment)' },
])

const phrases = EditorState.phrases.of({
  Find: '查找', Replace: '替换为', next: '下一个', previous: '上一个', all: '全选',
  'match case': '区分大小写', regexp: '正则', 'by word': '全词匹配', replace: '替换', 'replace all': '全部替换', close: '关闭',
})

const extensions: Extension = [
  history(),
  drawSelection(),
  highlightSpecialChars(),
  highlightActiveLine(),
  highlightSelectionMatches(),
  search({ top: true }),
  EditorView.lineWrapping,
  EditorView.contentAttributes.of({ 'aria-label': 'Markdown 编辑区', autocorrect: 'off', autocapitalize: 'off', spellcheck: 'false' }),
  EditorState.tabSize.of(4),
  placeholder('开始写点什么…'),
  phrases,
  markdown({ base: markdownLanguage }),
  syntaxHighlighting(highlight),
  theme,
  Prec.highest(keymap.of(editorKeys)),
  keymap.of([...markdownKeymap, ...searchKeymap, ...historyKeymap, ...defaultKeymap, indentWithTab]),
  EditorView.updateListener.of((u) => {
    if (u.docChanged) edit(u.state.doc.toString())
    if (u.docChanged || u.selectionSet) app.cursorLine = u.state.doc.lineAt(u.state.selection.main.head).number - 1
  }),
]

// Cache immutable editor states by tab, so undo, selection and scroll survive
// switching tabs and naming a draft. Closing a tab releases its history.
const sessions = new WeakMap<OpenDoc, { state: EditorState; top: number }>()
let shown: OpenDoc | null = null

function loadDoc() {
  if (!view) return
  const doc = app.doc
  const same = doc && doc === shown
  if (shown && !same) sessions.set(shown, { state: view.state, top: view.scrollDOM.scrollTop })
  const cached = doc && !same ? sessions.get(doc) : undefined
  const text = doc?.text ?? ''
  // An external reload invalidates undo but keeps the cursor near the old position.
  const pos = same ? Math.min(view.state.selection.main.head, text.length) : 0
  const top = same ? view.scrollDOM.scrollTop : cached?.top ?? 0
  shown = doc
  view.setState(cached?.state ?? EditorState.create({ doc: text, extensions, selection: { anchor: pos } }))
  if (doc) sessions.delete(doc)
  view.scrollDOM.scrollTop = top
  app.cursorLine = view.state.doc.lineAt(view.state.selection.main.head).number - 1
}

/** Keep the old index available through the editor's ordinary Undo command. */
function replaceDocument(text: string) {
  if (!view || !shown || shown !== app.doc) throw new Error('当前标签页已切换，请重试')
  if (text === shown.text) return
  view.dispatch({
    changes: { from: 0, to: view.state.doc.length, insert: text },
    selection: { anchor: 0 },
    annotations: isolateHistory.of('full'),
    userEvent: 'input.diaryIndex',
    scrollIntoView: true,
  })
}

function onScroll() {
  if (view && performance.now() > quietUntil) emit('scroll', topLine())
}

/** Zero-based source line at the top edge, with the fraction scrolled past. */
function topLine(): number {
  const y = view!.scrollDOM.scrollTop - view!.documentPadding.top
  const block = view!.lineBlockAtHeight(Math.max(0, y))
  const part = block.height ? Math.min(1, Math.max(0, (y - block.top) / block.height)) : 0
  return view!.state.doc.lineAt(block.from).number - 1 + part
}

function scrollToLine(line: number) {
  if (!view) return
  const n = Math.max(0, Math.min(view.state.doc.lines - 1, Math.floor(line)))
  const block = view.lineBlockAt(view.state.doc.line(n + 1).from)
  quietUntil = performance.now() + 150
  view.scrollDOM.scrollTop = line <= 0 ? 0 : view.documentPadding.top + block.top + (line - n) * block.height
}

function jump(line: number) {
  if (!view) return
  const at = view.state.doc.line(Math.min(line + 1, view.state.doc.lines))
  view.dispatch({ selection: { anchor: at.to }, effects: EditorView.scrollIntoView(at.from, { y: 'start', yMargin: 20 }) })
  view.focus()
}

onMounted(() => {
  view = new EditorView({ parent: host.value! })
  view.scrollDOM.addEventListener('scroll', onScroll, { passive: true })
  loadDoc()
})
onBeforeUnmount(() => view?.destroy())
watch(() => app.docEpoch, loadDoc, { flush: 'sync' })

defineExpose({ focus: () => view?.focus(), jump, replaceDocument, scrollToLine, topLine: () => (view ? topLine() : 0) })
</script>

<template>
  <div ref="host" class="editor" />
</template>

<style scoped>
.editor { height: 100%; min-width: 0; user-select: text; -webkit-user-select: text; cursor: text; }
</style>
