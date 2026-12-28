<script setup lang="ts">
import { ref } from 'vue'
import * as api from '../../bindings/md-notes/notesservice.js'
import Modal from './Modal.vue'
import releaseInfo from '../../../build/windows/info.json'
import { modLabel } from '../lib/platform'
import { changeNotesDir, errorText, prefs, state } from '../store'

const emit = defineEmits<{ close: [] }>()
const dir = ref(state.notesDir)
const error = ref('')
const busy = ref(false)

const themes = [['system', '跟随系统'], ['light', '浅色'], ['dark', '深色']]
const shortcuts = [
  [`${modLabel}1–5`, '切换到第 1–5 个标签页'],
  [`${modLabel}W`, '关闭当前标签页'],
  [`${modLabel}Shift+]`, '切换到右侧相邻标签页'],
  [`${modLabel}Shift+[`, '切换到左侧相邻标签页'],
  [`${modLabel}Z`, '撤销当前文档的修改'],
  [`${modLabel}Shift+R`, '切换编辑 / 预览模式'],
  ['Ctrl+1 / Ctrl+2', '聚焦目录栏 / 导航栏'],
  [`${modLabel}P`, '快速打开文档'],
  [`${modLabel}D`, '打开今天的日记'],
  [`${modLabel}H`, '打开笔记索引 README.md'],
  [`${modLabel}I`, '打开日记索引 diary/README.md'],
  [`${modLabel}G`, '重新生成日记索引'],
  [`${modLabel}N`, '新建空白标签页'],
  [`${modLabel}S`, '保存文档，首次保存时命名'],
  [`${modLabel}A / ${modLabel}F`, '全选 / 查找'],
  [`${modLabel}B`, '加粗选中内容，再按一次取消'],
  [`${modLabel}Enter`, '打开光标处的链接，或把选中文字变成链接并新建文档'],
  ['Ctrl+A / Ctrl+E', '行首 / 行尾'],
  ['Ctrl+F / Ctrl+B', '前进 / 后退一个字符'],
  ['Ctrl+N / Ctrl+P', '下移 / 上移一行'],
  ['Ctrl+K / Ctrl+U', '删除到行尾 / 行首'],
  ['Ctrl+L', '将当前行滚动到编辑区中间'],
  ['↑ ↓ ← →', '移动光标'],
  ['Ctrl+Space', '添加或切换任务复选框'],
  [`${modLabel},`, '打开设置'],
  ['Esc', '从目录栏、导航栏回到编辑区'],
  ['← / →', '目录栏中收起、展开目录'],
  ['F2 / Delete', '目录栏中重命名、删除'],
]

async function run(action: () => Promise<void>) {
  busy.value = true
  error.value = ''
  try {
    await action()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}

const browse = () =>
  run(async () => {
    const chosen = await api.ChooseDir()
    if (chosen) dir.value = chosen
  })

const save = () =>
  run(async () => {
    if (dir.value.trim() !== state.notesDir || !state.ready) await changeNotesDir(dir.value)
    emit('close')
  })
</script>

<template>
  <Modal :width="540" @close="emit('close')">
    <div class="content">
      <header class="heading">
        <h2>设置</h2>
        <span class="version">版本 {{ releaseInfo.fixed.file_version }}</span>
      </header>
      <section>
        <label for="notes-dir">文档存储目录</label>
        <div class="line">
          <input id="notes-dir" v-model="dir" class="field" spellcheck="false" autocomplete="off" placeholder="选择或填写一个已存在的目录" />
          <button class="btn" :disabled="busy" @click="browse">选择…</button>
        </div>
        <div v-if="error" class="error" role="alert">{{ error }}</div>
        <div class="hint">切换目录不会移动已有的文档。</div>
      </section>
      <section>
        <span id="theme-label" class="title">外观</span>
        <div class="segments" role="group" aria-labelledby="theme-label">
          <button v-for="[id, label] in themes" :key="id" :aria-pressed="prefs.theme === id" @click="prefs.theme = id">{{ label }}</button>
        </div>
      </section>
      <section>
        <span class="title">快捷键</span>
        <dl>
          <template v-for="[keys, what] in shortcuts" :key="keys"><dt>{{ keys }}</dt><dd>{{ what }}</dd></template>
        </dl>
      </section>
    </div>
    <div class="actions">
      <button class="btn" @click="emit('close')">取消</button>
      <button class="btn primary" :disabled="busy" @click="save">保存</button>
    </div>
  </Modal>
</template>

<style scoped>
.content { display: grid; gap: 20px; padding: 22px 22px 18px; overflow: auto; }
.heading { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
.version { color: var(--text-2); font-size: 13px; white-space: nowrap; }
section { display: grid; gap: 8px; justify-items: start; }
label, .title { font-weight: 600; }
.line { display: flex; gap: 8px; width: 100%; }
.hint { font-size: 13px; color: var(--text-3); }
.segments { display: flex; padding: 3px; gap: 2px; border-radius: 9px; background: var(--bg-hover); }
.segments button { padding: 4px 14px; border-radius: 7px; color: var(--text-2); }
.segments button[aria-pressed=true] { background: var(--bg-pop); color: var(--text); box-shadow: 0 0 0 1px var(--border-strong); }
dl { display: grid; grid-template-columns: auto 1fr; gap: 5px 20px; margin: 0; font-size: 13px; }
dt { color: var(--text); }
dd { margin: 0; color: var(--text-2); }
.actions { display: flex; flex: none; justify-content: flex-end; gap: 8px; padding: 14px 22px; border-top: 1px solid var(--border); }
</style>
