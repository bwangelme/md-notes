<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import * as api from '../bindings/md-notes/notesservice.js'
import ConfirmDialog from './components/ConfirmDialog.vue'
import DocumentTabs from './components/DocumentTabs.vue'
import FileTree from './components/FileTree.vue'
import MarkdownEditor from './components/MarkdownEditor.vue'
import MarkdownPreview from './components/MarkdownPreview.vue'
import NameDialog from './components/NameDialog.vue'
import OutlineList from './components/OutlineList.vue'
import QuickOpen from './components/QuickOpen.vue'
import SettingsDialog from './components/SettingsDialog.vue'
import Splitter from './components/Splitter.vue'
import { anyDialogOpen, askConfirm, askName, dialogs } from './lib/dialogs'
import { slug } from './lib/markdown'
import { isExternal, resolveNoteLink } from './lib/paths'
import { hasMod, isComposing, isMac, modLabel } from './lib/platform'
import {
  allFiles, attempt, changeNotesDir, errorText, flush, flushAll, modified, newDraft, notePath, openDoc, overwriteDisk, prefs,
  refreshTree, removeTab, renameItem, rendered, saveDraft, selectTab, start, state, syncFromDisk, tabTitle, takeDisk, toast, type OpenDoc,
} from './store'

const tree = ref<InstanceType<typeof FileTree>>()
const outline = ref<InstanceType<typeof OutlineList>>()
const editor = ref<InstanceType<typeof MarkdownEditor>>()
const preview = ref<InstanceType<typeof MarkdownPreview>>()
const panes = ref<HTMLElement>()

const sideTabs = [['files', '目录'], ['outline', '导航']]
const modes = [['edit', '编辑'], ['split', '双栏'], ['preview', '预览']]
const showEditor = computed(() => prefs.viewMode !== 'preview')
const showPreview = computed(() => prefs.viewMode !== 'edit')

const status = computed(() => {
  const doc = state.doc
  if (!doc?.path) return ''
  if (doc.conflict) return '有冲突'
  if (doc.saveError) return '保存失败'
  if (doc.saving) return '保存中…'
  return modified(doc) ? '未保存' : '已保存'
})

/** Brings a sidebar tab to the front and puts the keyboard focus in it. */
async function showTab(id: string) {
  prefs.sideTab = id
  await nextTick()
  if (id === 'outline') outline.value?.focus()
  else tree.value?.focus()
}

function focusEditor() {
  if (!state.doc) return
  if (showEditor.value) editor.value?.focus()
  else preview.value?.focus()
}

async function open(path: string) {
  dialogs.quickOpen = false
  if (!(await openDoc(path))) return
  await nextTick()
  if (!anyDialogOpen()) focusEditor()
}

async function createDraft(dir: string) {
  newDraft(dir)
  await nextTick()
  focusEditor()
}

async function switchTab(doc: OpenDoc) {
  selectTab(doc)
  await nextTick()
  focusEditor()
}

function switchAdjacentTab(direction: -1 | 1) {
  if (!state.doc) return
  const index = state.tabs.indexOf(state.doc)
  if (index < 0) return
  const neighbor = state.tabs[index + direction]
  if (neighbor) void switchTab(neighbor)
}

async function saveCurrent() {
  const doc = state.doc
  if (!doc) return
  if (doc.path) return flush(doc)
  if (!state.ready) {
    await chooseFirstDir()
    if (!state.ready || state.doc !== doc) return
  }
  askName({
    title: doc.draftDir ? `保存到「${doc.draftDir}」` : '保存文档',
    value: '',
    placeholder: '文档名，不写扩展名时自动加 .md',
    submit: (name) => saveDraft(doc, name),
  })
}

async function closeTab(doc: OpenDoc) {
  if (!(await flush(doc))) {
    const msg = `这篇文档还有未保存的内容。取消后可按 ${modLabel}S 保存。`
    if (!(await askConfirm(`关闭「${tabTitle(doc)}」？`, msg, '放弃更改'))) return
  }
  removeTab(doc)
  await nextTick()
  focusEditor()
}

function jump(line: number) {
  if (showEditor.value) editor.value?.jump(line)
  else preview.value?.focus()
  preview.value?.scrollToLine(line)
}

/** Opens a link of the current document. With create, a missing note is made. */
async function follow(href: string, create = false) {
  const doc = state.doc
  if (!doc) return
  if (isExternal(href)) {
    await attempt(() => api.OpenURL(href.startsWith('//') ? 'https:' + href : href))
    return
  }
  const [target, hash = ''] = href.split('#')
  if (target) {
    const path = resolveNoteLink(notePath(doc), target)
    if (path === null) return toast('只能打开笔记目录内的文档链接')
    const found = await attempt(() => api.LinkTarget(path, create))
    if (!found) return
    if (found.created) {
      await attempt(refreshTree)
      toast(`已新建 ${found.path}`)
    }
    if (state.doc !== doc) return
    await open(found.path)
    if (state.doc?.path !== found.path) return
  } else if (!hash) return toast('这个链接没有目标')
  if (!hash) return
  let id = hash
  try { id = decodeURIComponent(hash) } catch { /* use it as written */ }
  const heading = rendered.value.headings.find((h) => slug(h.text) === id.toLowerCase())
  if (heading) jump(heading.line)
  else toast(`没有找到标题「${id}」`)
}

async function setMode(mode: string) {
  const line = editor.value?.topLine() ?? 0
  prefs.viewMode = mode
  await nextTick()
  preview.value?.scrollToLine(line)
}

async function togglePreview() {
  await setMode(prefs.viewMode === 'preview' ? 'edit' : 'preview')
  focusEditor()
}

// ---- wiki ----

// The index pages had other names before; keep what was written in them.
const oldIndexes = { index: 'index.md', diary: 'diary/diary.md' }

async function adoptOldIndex(page: 'index' | 'diary') {
  await refreshTree()
  const old = oldIndexes[page]
  const readme = page === 'index' ? 'README.md' : 'diary/README.md'
  if (!allFiles.value.includes(old) || allFiles.value.some((p) => p.toLowerCase() === readme.toLowerCase())) return
  await renameItem(old, 'README.md')
  toast(`已将 ${old} 改名为 README.md`)
}

type WikiCommand = 'today' | 'index' | 'diary' | 'generate'
let wikiBusy = false

async function runWikiCommand(command: WikiCommand) {
  if (wikiBusy) return
  wikiBusy = true
  try {
    if (!state.ready) await chooseFirstDir()
    if (!state.ready) return
    const root = state.notesDir
    const epoch = state.docEpoch
    const stillHere = () => state.notesDir === root && state.docEpoch === epoch && !anyDialogOpen()

    let index = ''
    if (command === 'generate') {
      // Include edits still waiting for the 30-second auto-save, even in background tabs.
      const days = state.tabs.filter((doc) => /^diary\/\d{4}-\d{2}-\d{2}\.md$/.test(doc.path))
      const pending = await flushAll(days)
      if (pending) throw new Error(`请先处理「${tabTitle(pending)}」的保存问题，再生成日记索引`)
      if (!stillHere()) return
      index = await api.DiaryIndex()
      if (!stillHere()) return
      if (!index) return toast('没有找到有内容的日记，索引未更改')
    }

    const page = command === 'generate' ? 'diary' : command
    if (page !== 'today') await adoptOldIndex(page)
    if (!stillHere()) return
    const path = await api.EnsureWikiPage(page)
    if (!stillHere()) return
    await attempt(refreshTree)
    if (!stillHere() || !(await openDoc(path))) return
    const doc = state.doc
    if (!doc || doc.path !== path || state.notesDir !== root) return
    if (prefs.viewMode === 'preview' && (command === 'today' || (!doc.text && !index))) prefs.viewMode = 'split'
    await nextTick()
    if (state.doc !== doc || anyDialogOpen()) return
    focusEditor()
    if (command !== 'generate') return

    if (modified(doc) || doc.conflict || doc.saving || doc.saveError) {
      throw new Error('日记索引有未保存的修改，请先保存后再重新生成')
    }
    if (doc.text === index) return toast('日记索引已是最新')
    if (!editor.value) throw new Error('编辑器尚未就绪，请重试')
    editor.value.replaceDocument(index)
    if (await flush(doc)) toast('已重新生成日记索引')
  } catch (e) {
    toast(errorText(e))
  } finally {
    wikiBusy = false
  }
}

// ---- shortcuts ----

function onKeydown(e: KeyboardEvent) {
  if (isComposing(e) || !state.loaded) return
  const mod = hasMod(e)
  const shifted = hasMod(e, true)
  const ctrl = e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey
  const key = e.key.toLowerCase()
  const digit = Number(/^(?:Digit|Numpad)([0-9])$/.exec(e.code)?.[1] ?? key)
  let action: (() => void) | undefined
  if (ctrl && digit === 1) action = () => showTab('files')
  else if (ctrl && digit === 2) action = () => showTab('outline')
  else if (mod && digit >= 1 && digit <= 5) {
    const tab = state.tabs[digit - 1]
    action = () => { if (tab) void switchTab(tab) }
  } else if (mod && key === 'w') {
    action = () => { if (state.doc) void closeTab(state.doc) }
  } else if (shifted && (e.code === 'BracketRight' || key === ']' || key === '}')) action = () => switchAdjacentTab(1)
  else if (shifted && (e.code === 'BracketLeft' || key === '[' || key === '{')) action = () => switchAdjacentTab(-1)
  else if (shifted && key === 'r') action = togglePreview
  else if (mod && key === 'd') action = () => runWikiCommand('today')
  else if (mod && key === 'h') action = () => runWikiCommand('index')
  else if (mod && key === 'i') action = () => runWikiCommand('diary')
  else if (mod && key === 'g' && !(e.target instanceof HTMLInputElement)) action = () => runWikiCommand('generate')
  else if (mod && key === 'p') action = () => (dialogs.quickOpen = true)
  else if (mod && key === 'n') action = () => tree.value ? tree.value.create('file') : createDraft('')
  else if (mod && key === 's') action = saveCurrent
  else if (mod && key === ',') action = () => (dialogs.settings = true)
  if (!action) return
  e.preventDefault()
  e.stopPropagation()
  if (dialogs.quickOpen && key === 'p') dialogs.quickOpen = false
  else if (!anyDialogOpen() && !e.repeat) action()
}

// ---- closing ----

// A background tab can be the one holding unsaved text.
async function finishAndQuit() {
  if (dialogs.name || dialogs.confirm) return
  const pending = await flushAll()
  if (!pending) return api.Quit()
  selectTab(pending)
  const count = state.tabs.filter(modified).length
  const msg = `还有 ${count} 篇文档没有保存。退出会丢失这些更改。取消后可逐篇按 ${modLabel}S 保存。`
  if (await askConfirm('还有内容没有保存', msg, '放弃更改并退出')) api.Quit()
}

onMounted(async () => {
  window.addEventListener('keydown', onKeydown, true)
  window.addEventListener('focus', syncFromDisk)
  Events.On('app:flush', finishAndQuit)
  await attempt(start)
  await nextTick()
  focusEditor()
})

async function chooseFirstDir() {
  try {
    const dir = await api.ChooseDir()
    if (dir) await changeNotesDir(dir)
  } catch (e) {
    toast(errorText(e))
  }
}

// ---- layout ----

const clamp = (v: number, lo: number, hi: number) => Math.max(lo, Math.min(hi, v))
const dragSidebar = (x: number) => (prefs.sidebarWidth = Math.round(clamp(x, 180, Math.min(520, innerWidth - 480))))
function dragEditor(x: number) {
  const r = panes.value!.getBoundingClientRect()
  prefs.editorRatio = clamp((x - r.left) / r.width, 0.2, 0.8)
}
</script>

<template>
  <div v-if="state.loaded && !state.ready && !state.doc" class="welcome">
    <h1>选择存放笔记的目录</h1>
    <p>文档会以普通的 Markdown 文件保存在这个目录里，之后可以在设置中更换。</p>
    <p v-if="state.notesDir">上次使用的目录现在无法访问：{{ state.notesDir }}</p>
    <div class="welcome-actions">
      <button class="btn primary" @click="chooseFirstDir">选择目录…</button>
      <button class="btn" @click="createDraft('')">先写一篇 {{ modLabel }}N</button>
      <button class="btn" @click="dialogs.settings = true">打开设置</button>
    </div>
  </div>

  <div v-else-if="state.ready || state.doc" class="shell" :class="{ mac: isMac }">
    <aside class="side" :style="{ width: prefs.sidebarWidth + 'px' }">
      <div class="drag-strip" />
      <div class="side-tabs" role="tablist" aria-label="侧栏">
        <button
          v-for="([id, label], i) in sideTabs"
          :key="id"
          role="tab"
          :aria-selected="prefs.sideTab === id"
          :title="`${label}（Ctrl+${i + 1}）`"
          @click="showTab(id)"
        >{{ label }}</button>
      </div>
      <div class="side-panels">
        <FileTree v-if="state.ready" ref="tree" v-show="prefs.sideTab !== 'outline'" @draft="createDraft" @open="open" @leave="focusEditor" />
        <div v-else-if="prefs.sideTab !== 'outline'" class="empty">
          <button class="btn" @click="chooseFirstDir">选择笔记目录…</button>
        </div>
        <OutlineList ref="outline" v-show="prefs.sideTab === 'outline'" @jump="jump" @leave="focusEditor" />
      </div>
      <footer class="side-foot">
        <button class="foot-btn" @click="dialogs.settings = true">
          <svg viewBox="0 0 16 16"><path d="M2 4.5h7M12.5 4.5H14M2 11.5h1.5M7 11.5h7" /><circle cx="10.75" cy="4.5" r="1.75" /><circle cx="5.25" cy="11.5" r="1.75" /></svg>
          设置
        </button>
        <button class="foot-btn hint" :title="`快速打开（${modLabel}P）`" @click="dialogs.quickOpen = true">{{ modLabel }}P 搜索</button>
      </footer>
    </aside>
    <Splitter label="调整侧栏宽度" @drag="dragSidebar" @reset="prefs.sidebarWidth = 270" />

    <main class="main">
      <header class="bar">
        <DocumentTabs @select="switchTab" @close="closeTab" />
        <button v-if="state.doc && !state.doc.path" class="save" :title="`保存（${modLabel}S）`" @click="saveCurrent">
          保存 <span>{{ modLabel }}S</span>
        </button>
        <span v-else-if="state.doc" class="status" :class="{ bad: state.doc.conflict || state.doc.saveError }" :title="state.doc.saveError">{{ status }}</span>
        <div class="modes" role="group" aria-label="显示方式">
          <button v-for="[id, label] in modes" :key="id" :aria-pressed="prefs.viewMode === id" @click="setMode(id)">{{ label }}</button>
        </div>
      </header>

      <div v-if="state.doc?.conflict" class="notice" role="alert">
        <span>这个文件已被其他程序修改或删除，你的改动还没有保存。</span>
        <button class="btn" @click="takeDisk">载入磁盘上的版本</button>
        <button class="btn" @click="overwriteDisk">用我的内容覆盖</button>
      </div>
      <div v-else-if="state.doc?.saveError" class="notice" role="alert">
        <span>{{ state.doc.saveError }}</span>
        <button class="btn" @click="flush()">重试</button>
      </div>

      <div v-show="state.doc" ref="panes" class="panes">
        <div v-show="showEditor" class="pane" :style="{ flex: `${showPreview ? prefs.editorRatio : 1} 1 0` }">
          <MarkdownEditor ref="editor" @scroll="showPreview && preview?.scrollToLine($event)" @follow="follow($event, true)" />
        </div>
        <Splitter v-if="showEditor && showPreview" label="调整编辑区和预览区宽度" @drag="dragEditor" @reset="prefs.editorRatio = 0.5" />
        <div v-if="showPreview" class="pane" :style="{ flex: `${showEditor ? 1 - prefs.editorRatio : 1} 1 0` }">
          <MarkdownPreview
            ref="preview"
            @follow="follow($event)"
            @scroll="showEditor && editor?.scrollToLine($event)"
            @rendered="showEditor && preview?.scrollToLine(editor?.topLine() ?? 0)"
          />
        </div>
      </div>
      <div v-if="!state.doc" class="blank">
        <p>从左侧选择一篇文档，或按 <kbd>{{ modLabel }}P</kbd> 搜索。</p>
        <button class="btn primary" @click="tree?.create('file')">新建文档</button>
      </div>
    </main>
  </div>

  <QuickOpen v-if="dialogs.quickOpen" @close="dialogs.quickOpen = false" @open="open" />
  <SettingsDialog v-if="dialogs.settings" @close="dialogs.settings = false" />
  <NameDialog v-if="dialogs.name" />
  <ConfirmDialog v-if="dialogs.confirm" />
  <div v-if="state.toast" class="toast" role="status">{{ state.toast }}</div>
</template>

<style scoped>
.shell { display: flex; height: 100%; }
.side { display: flex; flex-direction: column; flex: none; min-width: 0; background: var(--bg-side); }
.drag-strip { flex: none; height: 6px; }
/* Room for the window buttons, which macOS draws over the page. */
.mac .drag-strip { height: 38px; --wails-draggable: drag; }
.side-panels { flex: 1; min-height: 0; display: flex; flex-direction: column; }
.side-panels > * { flex: 1; }
.side-tabs { flex: none; display: flex; gap: 18px; margin: 0 16px 6px; border-bottom: 1px solid var(--border); }
.side-tabs button { padding: 5px 0 7px; margin-bottom: -1px; border-bottom: 2px solid transparent; color: var(--text-2); }
.side-tabs button:hover { color: var(--text); }
.side-tabs button[aria-selected=true] { border-color: var(--text); color: var(--text); font-weight: 600; }
.side-foot { flex: none; display: flex; justify-content: space-between; padding: 6px 8px; border-top: 1px solid var(--border); }
.foot-btn { display: flex; align-items: center; gap: 7px; padding: 4px 8px; border-radius: 7px; color: var(--text-2); white-space: nowrap; }
.foot-btn:hover { background: var(--bg-hover); color: var(--text); }
.foot-btn svg { width: 16px; height: 16px; }
.foot-btn.hint { font-size: 12px; color: var(--text-3); }

.main { flex: 1; min-width: 0; display: flex; flex-direction: column; background: var(--bg); }
.bar { flex: none; display: flex; align-items: center; gap: 14px; height: 44px; padding: 0 12px 0 28px; border-bottom: 1px solid var(--border); --wails-draggable: drag; }
.save { display: flex; align-items: center; gap: 6px; padding: 4px 8px; border-radius: 6px; font-size: 13px; color: var(--accent-text); --wails-draggable: no-drag; }
.save:hover { background: var(--bg-hover); }
.save span { font-size: 12px; color: var(--text-3); }
.status { flex: none; font-size: 12px; color: var(--text-3); }
.status.bad { color: var(--danger); font-weight: 600; }
.modes { flex: none; display: flex; gap: 2px; padding: 3px; border-radius: 9px; background: var(--bg-hover); --wails-draggable: no-drag; }
.modes button { padding: 2px 11px; border-radius: 7px; font-size: 13px; color: var(--text-2); }
.modes button[aria-pressed=true] { background: var(--bg-pop); color: var(--text); box-shadow: 0 0 0 1px var(--border-strong); }

.notice { flex: none; display: flex; align-items: center; gap: 8px; padding: 8px 12px 8px 28px; background: var(--info-bg); border-bottom: 1px solid var(--info-border); color: var(--info-text); }
.notice span { flex: 1; }
.notice .btn { padding: 3px 10px; color: var(--text); }
.panes { flex: 1; min-height: 0; display: flex; }
.pane { min-width: 0; height: 100%; }
.blank { flex: 1; display: grid; place-content: center; justify-items: center; gap: 6px; color: var(--text-2); }
kbd { padding: 2px 7px; border: 1px solid var(--border-strong); border-radius: 6px; background: var(--bg-side); font: inherit; font-size: 13px; }

.welcome { height: 100%; display: grid; place-content: center; justify-items: center; gap: 12px; padding: 40px; text-align: center; background: var(--bg-side); --wails-draggable: drag; }
.welcome h1 { margin: 0; font: 500 32px/1.3 var(--font-serif); }
.welcome p { margin: 0; color: var(--text-2); max-width: 460px; }
.welcome-actions { display: flex; gap: 8px; margin-top: 10px; --wails-draggable: no-drag; }

.toast { position: fixed; z-index: 30; bottom: 22px; left: 50%; transform: translateX(-50%); max-width: 70vw; padding: 9px 16px; border-radius: 10px; background: var(--btn); color: var(--btn-text); box-shadow: var(--shadow); }
</style>
