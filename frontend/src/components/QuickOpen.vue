<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import Modal from './Modal.vue'
import { search, type Match } from '../lib/fuzzy'
import { basename, dirname } from '../lib/paths'
import { isComposing } from '../lib/platform'
import { allFiles, prefs, state } from '../store'

const emit = defineEmits<{ close: []; open: [path: string] }>()
const query = ref('')
const index = ref(0)
const list = ref<HTMLElement>()

const results = computed<Match[]>(() => {
  if (query.value.trim()) return search(allFiles.value, query.value)
  // Nothing typed yet: recent documents, the previous one first so that
  // opening the dialog and pressing Enter switches back and forth.
  const known = new Set(allFiles.value)
  const recent = prefs.recent.filter((p) => known.has(p) && p !== state.doc?.path)
  const rest = allFiles.value.filter((p) => !recent.includes(p))
  return [...recent, ...rest].slice(0, 50).map((path) => ({ path, score: 0, hits: new Set<number>() }))
})

watch(query, () => (index.value = 0))
watch(index, async () => {
  await nextTick()
  list.value?.querySelector('[aria-selected=true]')?.scrollIntoView({ block: 'nearest' })
})

/** Splits part of a path into runs of matched and unmatched characters. */
function runs(m: Match, from: number, to: number) {
  const out: { text: string; hit: boolean }[] = []
  for (let i = from; i < to; i++) {
    const hit = m.hits.has(i)
    const last = out[out.length - 1]
    if (last?.hit === hit) last.text += m.path[i]
    else out.push({ text: m.path[i], hit })
  }
  return out
}
const nameRuns = (m: Match) => runs(m, m.path.length - basename(m.path).length, m.path.length)
const dirRuns = (m: Match) => runs(m, 0, dirname(m.path).length)

function onKeydown(e: KeyboardEvent) {
  if (isComposing(e)) return
  const n = results.value.length
  if (e.key === 'ArrowDown') index.value = n ? (index.value + 1) % n : 0
  else if (e.key === 'ArrowUp') index.value = n ? (index.value + n - 1) % n : 0
  else if (e.key === 'Enter') {
    if (n) emit('open', results.value[index.value].path)
  } else return
  e.preventDefault()
}
</script>

<template>
  <Modal :width="600" top @close="emit('close')">
    <input
      v-model="query"
      class="query"
      placeholder="输入文件名，筛选文档"
      aria-label="筛选文档"
      autofocus
      spellcheck="false"
      autocomplete="off"
      @keydown="onKeydown"
    />
    <div ref="list" class="results" role="listbox" aria-label="文档">
      <div
        v-for="(m, i) in results"
        :key="m.path"
        class="result"
        role="option"
        :aria-selected="i === index"
        @mousemove="index = i"
        @click="emit('open', m.path)"
      >
        <span class="name"><component :is="r.hit ? 'mark' : 'span'" v-for="(r, k) in nameRuns(m)" :key="k">{{ r.text }}</component></span>
        <span class="dir"><component :is="r.hit ? 'mark' : 'span'" v-for="(r, k) in dirRuns(m)" :key="k">{{ r.text }}</component></span>
      </div>
      <div v-if="!results.length" class="empty">没有匹配的文档</div>
    </div>
  </Modal>
</template>

<style scoped>
.query { flex: none; border: 0; border-bottom: 1px solid var(--border); padding: 15px 18px; font-size: 16px; background: transparent; outline: none; }
.results { overflow: auto; max-height: 52vh; padding: 6px; }
.result { display: flex; align-items: baseline; gap: 10px; padding: 7px 12px; border-radius: 8px; }
.result[aria-selected=true] { background: var(--bg-active); }
.name { white-space: pre; overflow: hidden; text-overflow: ellipsis; }
.dir { flex: 1; min-width: 0; font-size: 12px; color: var(--text-3); white-space: pre; overflow: hidden; text-overflow: ellipsis; }
mark { background: none; color: var(--accent-text); font-weight: 600; }
</style>
