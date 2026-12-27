<script setup lang="ts">
import { ref, watch } from 'vue'
import { modLabel } from '../lib/platform'
import { modified, notePath, state, tabTitle, type OpenDoc } from '../store'

defineEmits<{ select: [doc: OpenDoc]; close: [doc: OpenDoc] }>()
const strip = ref<HTMLElement>()

watch([() => state.doc?.id, () => state.doc ? state.tabs.indexOf(state.doc) : -1], () => {
  strip.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}, { flush: 'post' })
</script>

<template>
  <div ref="strip" class="tabs" role="tablist" aria-label="打开的文档">
    <div v-for="(doc, i) in state.tabs" :key="doc.id" class="tab" :class="{ active: state.doc === doc }">
      <button class="label" role="tab" :aria-selected="state.doc === doc"
        :title="i < 5 ? `${notePath(doc)}（${modLabel}${i + 1}）` : notePath(doc)" @click="$emit('select', doc)">
        <span v-if="modified(doc)" class="dot" :class="{ bad: doc.conflict || doc.saveError }" aria-label="未保存" />
        <span class="name">{{ tabTitle(doc) }}</span>
      </button>
      <button class="close" :aria-label="'关闭 ' + tabTitle(doc)"
        :title="state.doc === doc ? `关闭标签页（${modLabel}W）` : '关闭标签页'" @click="$emit('close', doc)">
        <svg viewBox="0 0 16 16"><path d="m4 4 8 8m0-8-8 8" /></svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.tabs { flex: 1; display: flex; min-width: 0; overflow-x: auto; scrollbar-width: none; gap: 4px; }
.tabs::-webkit-scrollbar { display: none; }
.tab { flex: none; display: flex; align-items: center; gap: 4px; border-radius: 7px; padding: 0 5px 0 10px; color: var(--text-2); --wails-draggable: no-drag; }
.tab:hover { background: var(--bg-hover); }
.tab.active { background: var(--bg-active); color: var(--text); }
.label { display: flex; align-items: center; gap: 6px; height: 30px; font-size: 13px; }
.name { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 150px; }
.dot { width: 6px; height: 6px; background: var(--accent); border-radius: 50%; }
.dot.bad { background: var(--danger); }
.close { width: 19px; height: 19px; display: grid; place-items: center; color: var(--text-3); border-radius: 5px; }
.close:hover { background: var(--border-strong); color: var(--text); }
.close svg { width: 13px; height: 13px; }
</style>
