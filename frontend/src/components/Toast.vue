<script>
// 全局 toast：任何组件通过 toast() 调用，内部用 window 事件驱动
export function toast(message, error = false) {
  window.dispatchEvent(new CustomEvent('liar:toast', { detail: { message, error } }))
}
</script>

<script setup>
import { ref } from 'vue'

const show = ref(false)
const isErr = ref(false)
const message = ref('')
let timer = null

window.addEventListener('liar:toast', (e) => {
  message.value = e.detail?.message || ''
  isErr.value = !!e.detail?.error
  show.value = true
  clearTimeout(timer)
  timer = setTimeout(() => (show.value = false), 2600)
})
</script>

<template>
  <div class="toast" :class="{ show, error: isErr }">{{ message }}</div>
</template>
