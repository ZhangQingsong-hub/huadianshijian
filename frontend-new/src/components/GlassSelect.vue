<template>
  <div class="glass-select" :class="{ open: show }" ref="rootRef">
    <button class="gs-trigger" @click="toggle" type="button">
      <span class="gs-label">{{ selectedLabel || placeholder }}</span>
      <svg class="gs-arrow" viewBox="0 0 12 8" fill="none" stroke="currentColor"
        stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <polyline points="1 1.5 6 6.5 11 1.5"/>
      </svg>
    </button>
    <Teleport to="body">
      <Transition name="gs-drop">
        <div v-if="show" class="gs-dropdown" :style="dropStyle">
          <div
            v-for="opt in options"
            :key="opt.value"
            class="gs-option"
            :class="{ active: String(opt.value) === String(modelValue) }"
            @click="select(opt.value)"
          >
            {{ opt.label }}
          </div>
          <div v-if="!options.length" class="gs-empty">暂无选项</div>
        </div>
      </Transition>
    </Teleport>
    <!-- Click-outside overlay -->
    <div v-if="show" class="gs-overlay" @click="show = false"></div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  modelValue: { type: [String, Number], default: '' },
  options: { type: Array, default: () => [] },
  placeholder: { type: String, default: '请选择' },
})

const emit = defineEmits(['update:modelValue', 'change'])

const show = ref(false)
const rootRef = ref(null)
const dropStyle = ref({})

const selectedLabel = computed(() => {
  const found = props.options.find(o => String(o.value) === String(props.modelValue))
  return found ? found.label : ''
})

function toggle() {
  if (show.value) { show.value = false; return }
  // Position dropdown below trigger
  if (rootRef.value) {
    const rect = rootRef.value.getBoundingClientRect()
    dropStyle.value = {
      position: 'fixed',
      top: (rect.bottom + 4) + 'px',
      left: rect.left + 'px',
      minWidth: rect.width + 'px',
    }
  }
  show.value = true
}

function select(val) {
  emit('update:modelValue', val)
  emit('change', val)
  show.value = false
}

function onKeydown(e) {
  if (e.key === 'Escape') show.value = false
}

onMounted(() => document.addEventListener('keydown', onKeydown))
onUnmounted(() => document.removeEventListener('keydown', onKeydown))
</script>

<style scoped>
.glass-select {
  position: relative;
  display: inline-block;
}

/* Trigger button */
.gs-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border: 1px solid rgba(251, 207, 232, 0.5);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.35);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  font-size: 14px;
  color: var(--color-foreground);
  cursor: pointer;
  transition: all var(--transition-fast);
  font-family: var(--font-body);
  width: 100%;
  justify-content: space-between;
}
.gs-trigger:hover { border-color: rgba(236, 72, 153, 0.4); }
.open .gs-trigger {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(236, 72, 153, 0.1);
}
.gs-label {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--color-foreground);
}
.gs-arrow {
  width: 10px;
  height: 10px;
  flex-shrink: 0;
  color: var(--color-primary);
  opacity: 0.5;
  transition: transform 0.2s;
}
.open .gs-arrow { transform: rotate(180deg); }

/* Dropdown */
.gs-dropdown {
  z-index: 9999;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px) saturate(1.5);
  -webkit-backdrop-filter: blur(20px) saturate(1.5);
  border: 1px solid rgba(255, 255, 255, 0.6);
  box-shadow:
    0 12px 40px rgba(236, 72, 153, 0.12),
    0 4px 12px rgba(139, 92, 246, 0.06);
  padding: 6px;
  max-height: 240px;
  overflow-y: auto;
}
.gs-option {
  padding: 9px 14px;
  border-radius: 8px;
  font-size: 14px;
  color: var(--color-foreground);
  cursor: pointer;
  transition: all 0.15s;
  white-space: nowrap;
}
.gs-option:hover { background: rgba(236, 72, 153, 0.08); color: var(--color-primary); }
.gs-option.active {
  background: rgba(236, 72, 153, 0.12);
  color: var(--color-primary);
  font-weight: 600;
}
.gs-empty {
  padding: 12px;
  text-align: center;
  color: var(--text);
  font-size: 13px;
}

/* Overlay for click-outside */
.gs-overlay {
  position: fixed;
  inset: 0;
  z-index: 9998;
}

/* Transition */
.gs-drop-enter-active { transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1); }
.gs-drop-leave-active { transition: all 0.15s ease-in; }
.gs-drop-enter-from { opacity: 0; transform: translateY(-6px) scale(0.96); }
.gs-drop-leave-to { opacity: 0; transform: translateY(-4px) scale(0.97); }
</style>
