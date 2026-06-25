<template>
  <Teleport to="body">
    <div v-if="visible" class="glass-modal" @click.self="cancel">
      <div class="modal-content confirm-dialog">
        <div class="confirm-icon">{{ iconMap[type] }}</div>
        <p class="confirm-message">{{ message }}</p>
        <div class="confirm-actions">
          <button class="btn-outline" @click="cancel">取消</button>
          <button class="btn-gold" @click="ok">确定</button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { ref } from 'vue'

const visible = ref(false)
const message = ref('')
const type = ref('warning')
let resolvePromise = null

const iconMap = { danger: '⚠️', warning: '⚠️', info: 'ℹ️' }

function show(msg, t = 'warning') {
  message.value = msg
  type.value = t
  visible.value = true
  return new Promise((resolve) => {
    resolvePromise = resolve
  })
}

function ok() {
  visible.value = false
  resolvePromise?.(true)
}

function cancel() {
  visible.value = false
  resolvePromise?.(false)
}

defineExpose({ show })
</script>

<style scoped>
.confirm-dialog {
  max-width: 400px;
  text-align: center;
  padding: 32px 28px;
}
.confirm-icon {
  font-size: 40px;
  margin-bottom: 12px;
}
.confirm-message {
  font-size: 16px;
  color: var(--color-foreground);
  margin: 0 0 24px;
  line-height: 1.5;
}
.confirm-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}
.confirm-actions .btn-outline,
.confirm-actions .btn-gold {
  min-width: 100px;
}
</style>
