<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { isComposing } from '../lib/platform'
import { rendered, state } from '../store'

const emit = defineEmits<{ jump: [line: number]; leave: [] }>()
const list = ref<HTMLElement>()
const cursor = ref(0)

const headings = computed(() => rendered.value.headings)
const minLevel = computed(() => Math.min(...headings.value.map((h) => h.level)))
/** The heading whose section the editor's cursor is in; -1 above the first. */
const current = computed(() => headings.value.findLastIndex((h) => h.line <= state.cursorLine))

watch(current, (i) => { if (document.activeElement !== list.value) moveTo(i) })
watch(() => headings.value.length, (n) => (cursor.value = Math.max(0, Math.min(cursor.value, n - 1))))

async function moveTo(i: number) {
  cursor.value = Math.max(0, Math.min(headings.value.length - 1, i))
  await nextTick()
  list.value?.querySelector('.cursor')?.scrollIntoView({ block: 'nearest' })
}

function focus() {
  moveTo(current.value)
  list.value?.focus()
}

function onKeydown(e: KeyboardEvent) {
  if (isComposing(e) || e.metaKey || e.ctrlKey || e.altKey) return
  switch (e.key) {
    case 'Escape': emit('leave'); break
    case 'ArrowDown': moveTo(cursor.value + 1); break
    case 'ArrowUp': moveTo(cursor.value - 1); break
    case 'Home': moveTo(0); break
    case 'End': moveTo(headings.value.length - 1); break
    case 'Enter':
    case ' ': {
      const h = headings.value[cursor.value]
      if (h) emit('jump', h.line)
      break
    }
    default: return
  }
  e.preventDefault()
}

defineExpose({ focus })
</script>

<template>
  <section class="panel" aria-label="导航">
    <div ref="list" class="panel-list" role="listbox" aria-label="标题导航" tabindex="0" @keydown="onKeydown">
      <div
        v-for="(h, i) in headings"
        :key="i"
        class="row"
        role="option"
        :aria-selected="i === cursor"
        :class="{ cursor: i === cursor, active: i === current }"
        :style="{ paddingLeft: 10 + (h.level - minLevel) * 14 + 'px' }"
        :title="h.text"
        @click="cursor = i; emit('jump', h.line)"
      >
        <span class="label">{{ h.text || '（空标题）' }}</span>
      </div>
      <div v-if="!headings.length" class="empty">{{ state.doc ? '用 # 写标题后，会显示在这里。' : '打开文档后显示标题。' }}</div>
    </div>
  </section>
</template>
