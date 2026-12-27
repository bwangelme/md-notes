<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { askConfirm, askName } from '../lib/dialogs'
import { basename, dirname } from '../lib/paths'
import { isComposing } from '../lib/platform'
import { attempt, createDir, prefs, renameItem, setExpanded, state, trashItem, type Node } from '../store'

const emit = defineEmits<{ open: [path: string]; draft: [dir: string]; leave: [] }>()

interface Row { node: Node; depth: number; open: boolean }

const list = ref<HTMLElement>()
const cursor = ref('')
const menu = ref<{ x: number; y: number; node: Node | null } | null>(null)

const rows = computed(() => {
  const open = new Set(prefs.expanded)
  const out: Row[] = []
  const walk = (nodes: Node[], depth: number) => {
    for (const node of nodes) {
      const isOpen = node.isDir && open.has(node.path)
      out.push({ node, depth, open: isOpen })
      if (isOpen) walk(node.children as Node[], depth + 1)
    }
  }
  walk(state.tree, 0)
  return out
})
const cursorIndex = computed(() => rows.value.findIndex((r) => r.node.path === cursor.value))

watch(() => state.doc?.path, (path) => { if (path) moveTo(path) }, { immediate: true })

async function moveTo(path: string) {
  cursor.value = path
  await nextTick()
  list.value?.querySelector('.cursor')?.scrollIntoView({ block: 'nearest' })
}

function focus() {
  const row = rows.value[Math.max(0, cursorIndex.value)]
  if (row) moveTo(row.node.path)
  list.value?.focus()
}

function activate(row: Row) {
  cursor.value = row.node.path
  if (row.node.isDir) setExpanded(row.node.path, !row.open)
  else emit('open', row.node.path)
}

function onKeydown(e: KeyboardEvent) {
  if (isComposing(e) || e.metaKey || e.ctrlKey || e.altKey) return
  if (e.key === 'Escape') {
    e.preventDefault()
    if (menu.value) menu.value = null
    else emit('leave')
    return
  }
  const i = cursorIndex.value
  const row = rows.value[i]
  const go = (n: number) => {
    const to = rows.value[Math.max(0, Math.min(rows.value.length - 1, n))]
    if (to) moveTo(to.node.path)
  }
  switch (e.key) {
    case 'ArrowDown': go(i + 1); break
    case 'ArrowUp': go(i - 1); break
    case 'Home': go(0); break
    case 'End': go(rows.value.length - 1); break
    case 'ArrowRight':
      if (!row?.node.isDir) break
      if (!row.open) setExpanded(row.node.path, true)
      else if (row.node.children?.length) go(i + 1)
      break
    case 'ArrowLeft':
      if (row?.open) setExpanded(row.node.path, false)
      else if (row && dirname(row.node.path)) moveTo(dirname(row.node.path))
      break
    case 'Enter':
    case ' ': if (row) activate(row); break
    case 'F2': if (row) rename(row.node); break
    case 'Delete':
    case 'Backspace': if (row) remove(row.node); break
    default: return
  }
  e.preventDefault()
}

/** The folder new items go to: the one under the cursor, or the cursor's own. */
function targetDir(): string {
  const node = rows.value[cursorIndex.value]?.node
  if (!node) return ''
  return node.isDir ? node.path : dirname(node.path)
}

function create(kind: 'file' | 'dir', dir = targetDir()) {
  if (kind === 'file') return emit('draft', dir)
  askName({
    title: dir ? `在「${dir}」中新建目录` : '新建目录',
    value: '',
    placeholder: '目录名',
    submit: async (name) => moveTo(await createDir(dir, name)),
  })
}

function rename(node: Node) {
  askName({
    title: '重命名',
    value: node.name,
    placeholder: '',
    submit: async (name) => {
      if (name.trim() !== node.name) moveTo(await renameItem(node.path, name))
    },
  })
}

async function remove(node: Node) {
  const what = node.isDir ? '目录及其中所有内容' : '文档'
  if (!(await askConfirm(`删除「${node.name}」？`, `${what}会移到笔记目录下的 .trash 文件夹，需要时可以从那里找回。`, '删除'))) return
  const next = rows.value[cursorIndex.value + 1] ?? rows.value[cursorIndex.value - 1]
  await attempt(() => trashItem(node.path))
  if (cursorIndex.value < 0 && next) cursor.value = rows.value.some((r) => r.node.path === next.node.path) ? next.node.path : ''
}

function openMenu(e: MouseEvent, node: Node | null) {
  if (node) cursor.value = node.path
  menu.value = { x: Math.min(e.clientX, innerWidth - 170), y: Math.min(e.clientY, innerHeight - 160), node }
}

function pick(action: () => void) {
  menu.value = null
  action()
}

const menuDir = () => {
  const node = menu.value?.node
  if (!node) return ''
  return node.isDir ? node.path : dirname(node.path)
}

defineExpose({ focus, create })
</script>

<template>
  <section class="panel" aria-label="目录">
    <header class="panel-head">
      <h2 :title="state.notesDir">{{ basename(state.notesDir.replace(/\\/g, '/').replace(/\/$/, '')) || '目录' }}</h2>
      <button class="icon-btn" title="新建文档" aria-label="新建文档" @click="create('file')">
        <svg viewBox="0 0 16 16"><path d="M9 1.5H4A1.5 1.5 0 0 0 2.5 3v10A1.5 1.5 0 0 0 4 14.5h8a1.5 1.5 0 0 0 1.5-1.5V6zM9 1.5V6h4.5M8 8v4M6 10h4" /></svg>
      </button>
      <button class="icon-btn" title="新建目录" aria-label="新建目录" @click="create('dir')">
        <svg viewBox="0 0 16 16"><path d="M1.5 12V4A1.5 1.5 0 0 1 3 2.5h3L7.5 4.5H13A1.5 1.5 0 0 1 14.5 6v6a1.5 1.5 0 0 1-1.5 1.5H3A1.5 1.5 0 0 1 1.5 12zM8 7v4M6 9h4" /></svg>
      </button>
    </header>
    <div ref="list" class="panel-list" role="tree" aria-label="文档目录" tabindex="0" @keydown="onKeydown" @contextmenu.prevent.self="openMenu($event, null)">
      <div
        v-for="row in rows"
        :key="row.node.path"
        class="row"
        role="treeitem"
        :aria-expanded="row.node.isDir ? row.open : undefined"
        :aria-level="row.depth + 1"
        :aria-selected="row.node.path === cursor"
        :class="{ cursor: row.node.path === cursor, active: row.node.path === state.doc?.path, dir: row.node.isDir }"
        :style="{ paddingLeft: 8 + row.depth * 16 + 'px' }"
        :title="row.node.path"
        @click="activate(row)"
        @contextmenu.prevent="openMenu($event, row.node)"
      >
        <svg class="twist" :class="{ open: row.open }" viewBox="0 0 16 16"><path v-if="row.node.isDir" d="M6 4l4 4-4 4" /></svg>
        <span class="label">{{ row.node.isDir ? row.node.name : row.node.name.replace(/\.md$/i, '') }}</span>
      </div>
      <div v-if="!rows.length" class="empty">这个目录里还没有文档，点上面的按钮新建一篇。</div>
      <div v-if="state.truncated" class="empty">目录中的文件过多，只列出了一部分。</div>
    </div>
    <div v-if="menu" class="menu-layer" @mousedown.self="menu = null" @contextmenu.prevent="menu = null">
      <div class="menu" role="menu" :style="{ left: menu.x + 'px', top: menu.y + 'px' }">
        <button role="menuitem" @click="pick(create.bind(null, 'file', menuDir()))">新建文档</button>
        <button role="menuitem" @click="pick(create.bind(null, 'dir', menuDir()))">新建目录</button>
        <template v-if="menu.node">
          <hr />
          <button role="menuitem" @click="pick(rename.bind(null, menu.node))">重命名</button>
          <button role="menuitem" class="danger" @click="pick(remove.bind(null, menu.node))">删除</button>
        </template>
      </div>
    </div>
  </section>
</template>

<style scoped>
.twist { width: 14px; height: 14px; flex: none; color: var(--text-3); }
.twist.open { transform: rotate(90deg); }
.row.dir { color: var(--text); }
.menu-layer { position: fixed; inset: 0; z-index: 20; }
.menu { position: absolute; width: 160px; padding: 5px; border: 1px solid var(--border); border-radius: 10px; background: var(--bg-pop); box-shadow: var(--shadow); }
.menu button { display: block; width: 100%; padding: 5px 10px; border-radius: 6px; text-align: left; }
.menu button:hover { background: var(--bg-hover); }
.menu .danger { color: var(--danger); }
.menu hr { margin: 5px 8px; border: 0; border-top: 1px solid var(--border); }
</style>
