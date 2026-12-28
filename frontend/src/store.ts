import { computed, reactive, ref, watch } from 'vue'
import * as api from '../bindings/md-notes/notesservice.js'
import type { Prefs } from '../bindings/md-notes/internal/settings/models.js'
import type { Node } from '../bindings/md-notes/internal/notes/models.js'
import { basename, dirname, isWithin } from './lib/paths'
import { render, type Rendered } from './lib/markdown'

export type { Node }

export interface OpenDoc {
  id: number
  /** Empty until the first successful save. */
  path: string
  draftDir: string
  draftNumber: number
  autosaveTimer?: number
  saving: Promise<void> | null
  saveError: string
  conflict: boolean
  /** Text as edited; always uses \n. */
  text: string
  /** Text as last loaded or saved. */
  savedText: string
  version: string
  crlf: boolean
}

const AUTOSAVE_INTERVAL = 30_000
const RENDER_DELAY = 120
const MAX_RECENT = 30

export const state = reactive({
  loaded: false,
  ready: false,
  notesDir: '',
  tree: [] as Node[],
  truncated: false,
  tabs: [] as OpenDoc[],
  doc: null as OpenDoc | null,
  /** Bumped whenever the editor must take over doc.text. */
  docEpoch: 0,
  /** Zero-based line of the editor's cursor. */
  cursorLine: 0,
  toast: '',
})

export const prefs = reactive({
  theme: 'system',
  viewMode: 'split',
  sidebarWidth: 270,
  sideTab: 'files',
  editorRatio: 0.5,
  recent: [] as string[],
  expanded: [] as string[],
})

export const rendered = ref<Rendered>({ html: '', headings: [] })

export const modified = (doc: OpenDoc) => doc.text !== doc.savedText
const dirty = computed(() => state.tabs.some((doc) => doc.saving || modified(doc)))

export const allFiles = computed(() => {
  const out: string[] = []
  const walk = (nodes: Node[]) => {
    for (const n of nodes) n.isDir ? walk(n.children as Node[]) : out.push(n.path)
  }
  walk(state.tree)
  return out
})

export function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e)
}

let toastTimer = 0
export function toast(message: string) {
  state.toast = message
  clearTimeout(toastTimer)
  toastTimer = window.setTimeout(() => (state.toast = ''), 5000)
}

/** Runs an action and shows its failure to the user. */
export async function attempt<T>(action: () => Promise<T>): Promise<T | undefined> {
  try {
    return await action()
  } catch (e) {
    toast(errorText(e))
  }
}

// ---- startup and preferences ----

export async function start() {
  applyState(await api.GetState())
  state.loaded = true
  // Registered only now, so that loading does not write the file back.
  let timer = 0
  watch(prefs, () => {
    clearTimeout(timer)
    timer = window.setTimeout(() => attempt(() => api.SavePrefs({ ...prefs })), 300)
  })
  if (state.ready) await enterNotesDir()
}

function applyState(s: Awaited<ReturnType<typeof api.GetState>>) {
  state.ready = s.ready
  state.notesDir = s.settings.notesDir
  const p: Prefs = s.settings.prefs
  Object.assign(prefs, p, { recent: p.recent ?? [], expanded: p.expanded ?? [] })
}

async function enterNotesDir() {
  await attempt(refreshTree)
  const last = prefs.recent.find((p) => allFiles.value.includes(p))
  if (last) await openDoc(last)
}

export async function changeNotesDir(dir: string) {
  const switching = state.ready
  if (switching) {
    const pending = await flushAll()
    if (pending) throw new Error(`请先保存或关闭「${tabTitle(pending)}」，再切换目录`)
  }
  // Written now, because the switch resets part of the stored preferences.
  await api.SavePrefs({ ...prefs })
  applyState(await api.SetNotesDir(dir))
  // Drafts written before the first folder was chosen belong to that folder.
  if (!switching && state.tabs.length) {
    await attempt(refreshTree)
    return
  }
  state.tabs = []
  activate(null)
  await enterNotesDir()
}

// ---- tree ----

export async function refreshTree() {
  const tree = await api.Tree()
  state.tree = (tree.nodes ?? []) as Node[]
  state.truncated = tree.truncated
}

export function setExpanded(path: string, open: boolean) {
  const rest = prefs.expanded.filter((p) => p !== path)
  prefs.expanded = open ? [...rest, path] : rest
}

/** Expands all folders above path. */
export function reveal(path: string) {
  for (let dir = dirname(path); dir; dir = dirname(dir)) {
    if (!prefs.expanded.includes(dir)) setExpanded(dir, true)
  }
}

export async function createDir(dir: string, name: string): Promise<string> {
  const path = await api.CreateDir(dir, name)
  await refreshTree()
  reveal(path)
  return path
}

export async function renameItem(path: string, name: string): Promise<string> {
  const affected = state.tabs.filter((doc) => isWithin(doc.path, path))
  if (await flushAll(affected)) throw new Error('文档还没有保存成功，暂时不能重命名')
  const next = await api.Rename(path, name)
  const move = (p: string) => (isWithin(p, path) ? next + p.slice(path.length) : p)
  for (const doc of state.tabs) {
    doc.path = move(doc.path)
    doc.draftDir = move(doc.draftDir)
  }
  prefs.recent = prefs.recent.map(move)
  prefs.expanded = prefs.expanded.map(move)
  renderNow()
  await refreshTree()
  return next
}

export async function trashItem(path: string) {
  const affected = state.tabs.filter((doc) => isWithin(doc.path, path))
  if (await flushAll(affected)) throw new Error('文档还没有保存成功，暂时不能删除')
  await api.Trash(path)
  for (const doc of state.tabs) {
    if (isWithin(doc.draftDir, path)) doc.draftDir = ''
  }
  for (const doc of affected) removeTab(doc)
  prefs.recent = prefs.recent.filter((p) => !isWithin(p, path))
  prefs.expanded = prefs.expanded.filter((p) => !isWithin(p, path))
  await refreshTree()
}

// ---- tabs ----

let openSeq = 0
let nextId = 0
let drafts = 0
let renderTimer = 0

export function tabTitle(doc: OpenDoc) {
  if (!doc.path) return `未命名 ${doc.draftNumber}`
  const name = basename(doc.path)
  // Every folder has a README, so only its folder tells which one this is.
  const dir = /^readme\.md$/i.test(name) && basename(dirname(doc.path))
  return dir ? `${dir}/${name}` : name
}

/** Resolve links in a draft relative to the folder it will be saved in. */
export function notePath(doc: OpenDoc) {
  return doc.path || (doc.draftDir ? doc.draftDir + '/' : '') + tabTitle(doc)
}

function addTab(dir: string, file?: Awaited<ReturnType<typeof api.Read>>) {
  const text = file?.content.replace(/\r\n?/g, '\n') ?? ''
  const doc: OpenDoc = {
    id: ++nextId, path: file?.path ?? '', draftDir: dir, draftNumber: file ? 0 : ++drafts,
    text, savedText: text, version: file?.version ?? '', crlf: !!file?.content.includes('\r\n'),
    saving: null, saveError: '', conflict: false,
  }
  state.tabs.push(doc)
  activate(doc)
}

export function newDraft(dir: string) {
  addTab(dir)
  if (prefs.viewMode === 'preview') prefs.viewMode = 'split'
}

function remember(path: string) {
  prefs.recent = [path, ...prefs.recent.filter((p) => p !== path)].slice(0, MAX_RECENT)
  reveal(path)
}

function activate(doc: OpenDoc | null) {
  openSeq++
  if (state.doc === doc) return
  state.doc = doc
  state.docEpoch++
  renderNow()
  if (doc?.path) remember(doc.path)
}

export function selectTab(doc: OpenDoc) {
  activate(doc)
  if (doc.path) void syncTab(doc)
}

export function removeTab(doc: OpenDoc) {
  const i = state.tabs.indexOf(doc)
  if (i < 0) return
  stopAutosave(doc)
  state.tabs.splice(i, 1)
  if (state.doc === doc) {
    const next = state.tabs[i] ?? state.tabs[i - 1]
    if (next) selectTab(next)
    else activate(null)
  }
}

export async function openDoc(path: string): Promise<boolean> {
  const existing = state.tabs.find((doc) => doc.path === path)
  if (existing) {
    selectTab(existing)
    return true
  }
  const seq = ++openSeq
  const loaded = await attempt(() => api.Read(path))
  if (!loaded || seq !== openSeq) return false
  addTab('', loaded)
  return true
}

export function edit(text: string) {
  const doc = state.doc
  if (!doc) return
  doc.text = text
  clearTimeout(renderTimer)
  renderTimer = window.setTimeout(renderNow, RENDER_DELAY)
  updateAutosave(doc)
}

function renderNow() {
  clearTimeout(renderTimer)
  rendered.value = state.doc ? render(state.doc.text, notePath(state.doc)) : { html: '', headings: [] }
}

// ---- saving ----

function stopAutosave(doc: OpenDoc) {
  if (doc.autosaveTimer === undefined) return
  window.clearInterval(doc.autosaveTimer)
  doc.autosaveTimer = undefined
}

// Each modified file keeps its own schedule across keystrokes and tab switches.
function updateAutosave(doc: OpenDoc) {
  if (!doc.path || doc.conflict || !modified(doc)) {
    stopAutosave(doc)
    return
  }
  if (doc.autosaveTimer !== undefined) return
  doc.autosaveTimer = window.setInterval(() => {
    // Write a single snapshot. Edits made during the write wait for the next tick.
    if (!doc.saving) doc.saving = save(doc, false)
  }, AUTOSAVE_INTERVAL)
}

export async function saveDraft(doc: OpenDoc, name: string) {
  if (doc.path || !state.tabs.includes(doc)) return
  const file = await api.CreateFile(doc.draftDir, name, doc.text)
  doc.path = file.path
  doc.version = file.version
  doc.savedText = file.content
  doc.draftDir = ''
  remember(file.path)
  renderNow()
  // A failed tree refresh must never ask the user to create the file again.
  await attempt(refreshTree)
  if (modified(doc)) await flush(doc)
}

/** Manual saves and close operations wait until every edit has been written. */
export async function flush(doc = state.doc): Promise<boolean> {
  if (!doc) return true
  if (!doc.path) return !modified(doc)
  while (doc.saving || modified(doc)) {
    if (doc.conflict && !doc.saving) return false
    doc.saving ??= save(doc, false)
    await doc.saving
    if (doc.saveError || doc.conflict) return false
  }
  return true
}

/** Return the first tab requiring user input after all pending writes finish. */
export async function flushAll(tabs = state.tabs) {
  const snapshot = [...tabs]
  await Promise.all(snapshot.map((doc) => flush(doc)))
  return snapshot.find((doc) => modified(doc) || doc.saving)
}

async function save(doc: OpenDoc, force: boolean) {
  const text = doc.text
  try {
    const res = await api.Save(doc.path, doc.crlf ? text.replace(/\n/g, '\r\n') : text, force ? '' : doc.version)
    doc.saveError = ''
    doc.conflict = res.conflict
    if (!res.conflict) {
      doc.version = res.version
      doc.savedText = text
    }
  } catch (e) {
    doc.saveError = errorText(e)
  } finally {
    doc.saving = null
    updateAutosave(doc)
  }
}

export async function overwriteDisk() {
  const doc = state.doc
  if (!doc || doc.saving) return
  doc.saving = save(doc, true)
  await flush(doc)
}

function reload(doc: OpenDoc, file: Awaited<ReturnType<typeof api.Read>>) {
  stopAutosave(doc)
  doc.text = doc.savedText = file.content.replace(/\r\n?/g, '\n')
  doc.crlf = file.content.includes('\r\n')
  doc.version = file.version
  doc.conflict = false
  doc.saveError = ''
  state.docEpoch++
  renderNow()
}

export async function takeDisk() {
  const doc = state.doc
  if (!doc?.path || doc.saving) return
  const text = doc.text
  const file = await attempt(() => api.Read(doc.path))
  if (file && state.doc === doc && doc.text === text) reload(doc, file)
}

async function syncTab(doc: OpenDoc) {
  if (!doc.path || modified(doc) || doc.saving) return
  const { path, version } = doc
  const unchanged = () => state.doc === doc && doc.path === path && doc.version === version && !modified(doc) && !doc.saving
  try {
    const file = await api.Read(path)
    if (file.version !== version && unchanged()) reload(doc, file)
  } catch {
    if (unchanged() && !state.truncated && !allFiles.value.includes(path)) {
      removeTab(doc)
      toast(`${basename(path)} 已被移动或删除`)
    }
  }
}

export async function syncFromDisk() {
  if (!state.ready) return
  await attempt(refreshTree)
  if (state.doc) await syncTab(state.doc)
}

watch(dirty, (d) => void api.SetDirty(d), { flush: 'sync' })

// ---- theme ----

const darkQuery = matchMedia('(prefers-color-scheme: dark)')
function applyTheme() {
  const dark = prefs.theme === 'dark' || (prefs.theme === 'system' && darkQuery.matches)
  document.documentElement.dataset.theme = dark ? 'dark' : 'light'
}
darkQuery.addEventListener('change', applyTheme)
watch(() => prefs.theme, applyTheme, { immediate: true })
