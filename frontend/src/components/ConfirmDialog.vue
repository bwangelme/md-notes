<script setup lang="ts">
import Modal from './Modal.vue'
import { dialogs } from '../lib/dialogs'

const request = dialogs.confirm!

function answer(ok: boolean) {
  request.resolve(ok)
  if (dialogs.confirm === request) dialogs.confirm = null
}
</script>

<template>
  <Modal @close="answer(false)">
    <div class="content">
      <h2>{{ request.title }}</h2>
      <p>{{ request.message }}</p>
      <div class="actions">
        <button class="btn" autofocus @click="answer(false)">取消</button>
        <button class="btn primary" @click="answer(true)">{{ request.action }}</button>
      </div>
    </div>
  </Modal>
</template>

<style scoped>
.content { display: grid; gap: 14px; padding: 20px; }
p { margin: 0; color: var(--text-2); overflow-wrap: anywhere; }
.actions { display: flex; justify-content: flex-end; gap: 8px; }
</style>
