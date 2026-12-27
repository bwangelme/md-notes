<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Modal from './Modal.vue'
import { dialogs } from '../lib/dialogs'
import { isComposing } from '../lib/platform'
import { errorText } from '../store'

const request = dialogs.name!
const value = ref(request.value)
const error = ref('')
const busy = ref(false)
const input = ref<HTMLInputElement>()

onMounted(() => {
  input.value!.focus()
  // Select the name without its extension, as file managers do.
  const dot = request.value.lastIndexOf('.')
  input.value!.setSelectionRange(0, dot > 0 ? dot : request.value.length)
})

function close() {
  if (!busy.value && dialogs.name === request) dialogs.name = null
}

async function submit() {
  if (busy.value) return
  busy.value = true
  try {
    await request.submit(value.value)
    if (dialogs.name === request) dialogs.name = null
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Enter' || isComposing(e)) return
  e.preventDefault()
  submit()
}
</script>

<template>
  <Modal @close="close">
    <div class="content">
      <h2>{{ request.title }}</h2>
      <input ref="input" v-model="value" :readonly="busy" class="field" :placeholder="request.placeholder" spellcheck="false" autocomplete="off" @keydown="onKeydown" />
      <div v-if="error" class="error" role="alert">{{ error }}</div>
      <div class="actions">
        <button class="btn" :disabled="busy" @click="close">取消</button>
        <button class="btn primary" :disabled="busy" @click="submit">确定</button>
      </div>
    </div>
  </Modal>
</template>

<style scoped>
.content { display: grid; gap: 14px; padding: 20px; }
.actions { display: flex; justify-content: flex-end; gap: 8px; }
</style>
