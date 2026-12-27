<script setup lang="ts">
defineProps<{ label: string }>()
/** Horizontal pointer position in the window while dragging. */
const emit = defineEmits<{ drag: [position: number]; reset: [] }>()

function down(e: PointerEvent) {
  const el = e.currentTarget as HTMLElement
  el.setPointerCapture(e.pointerId)
  const move = (m: PointerEvent) => emit('drag', m.clientX)
  const up = () => {
    el.removeEventListener('pointermove', move)
    el.removeEventListener('lostpointercapture', up)
  }
  el.addEventListener('pointermove', move)
  el.addEventListener('lostpointercapture', up)
}
</script>

<template>
  <div class="splitter" role="separator" :aria-label="label" @pointerdown.prevent="down" @dblclick="emit('reset')" />
</template>

<style scoped>
.splitter { position: relative; flex: none; width: 1px; background: var(--border); cursor: col-resize; touch-action: none; }
.splitter::after { content: ''; position: absolute; z-index: 2; inset: 0 -4px; }
.splitter:hover::after { background: var(--accent-soft); }
</style>
