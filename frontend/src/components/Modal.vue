<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from 'vue'

// A native modal dialog: it traps focus, closes on Esc and gives focus back.
defineProps<{ width?: number; top?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const el = ref<HTMLDialogElement>()

onMounted(() => el.value!.showModal())
onBeforeUnmount(() => el.value!.close())
</script>

<template>
  <dialog
    ref="el"
    :class="{ top }"
    :style="{ width: (width ?? 420) + 'px' }"
    @cancel.prevent="emit('close')"
    @mousedown.self="emit('close')"
  >
    <div class="body"><slot /></div>
  </dialog>
</template>

<style scoped>
dialog { max-width: calc(100vw - 40px); max-height: calc(100vh - 80px); overflow: hidden; }
dialog.top { margin-top: 12vh; }
.body { display: flex; flex-direction: column; max-height: calc(100vh - 82px); }
</style>
