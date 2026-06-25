<template>
  <div class="cascade-select" :class="{ open: show }" ref="rootRef">
    <button class="cs-trigger" @click="toggle" type="button">
      <span class="cs-label">{{ selectedLabel || placeholder }}</span>
      <svg class="cs-arrow" viewBox="0 0 12 8" fill="none" stroke="currentColor"
        stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <polyline points="1 1.5 6 6.5 11 1.5"/>
      </svg>
    </button>

    <Teleport to="body">
      <!-- Overlay -->
      <div v-if="show" class="cs-overlay" @click="closeAll"></div>

      <!-- Main dropdown -->
      <Transition name="cs-drop">
        <div v-if="show" class="cs-dropdown" :style="dropStyle" @mouseleave="clearHovered()">
          <div
            v-for="opt in options"
            :key="opt.value"
            class="cs-option"
            :class="{
              active: String(opt.value) === String(modelValue),
              hover: hoveredParent === opt.value,
              'has-children': opt.children && opt.children.length
            }"
            @click="select(opt)"
            @mouseenter="onParentHover(opt)"
          >
            <span>{{ opt.label }}</span>
            <svg v-if="opt.children && opt.children.length" class="cs-caret" viewBox="0 0 6 10" fill="none"
              stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <polyline points="0.5 0.5 5 5 0.5 9.5"/>
            </svg>
          </div>
          <div v-if="!options.length" class="cs-empty">暂无选项</div>
        </div>
      </Transition>

      <!-- Sub dropdown -->
      <Transition name="cs-drop">
        <div
          v-if="show && activeChildren.length"
          class="cs-dropdown cs-sub"
          :style="subStyle"
          @mouseenter="keepHovered()"
          @mouseleave="clearHovered()"
        >
          <div
            v-for="child in activeChildren"
            :key="child.value"
            class="cs-option"
            :class="{ active: String(child.value) === String(modelValue) }"
            @click="selectChild(child)"
          >
            {{ child.label }}
          </div>
        </div>
      </Transition>
    </Teleport>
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
const subStyle = ref({})
const hoveredParent = ref(null)
let leaveTimer = null

function clearHovered(delay = 120) {
  clearTimeout(leaveTimer)
  leaveTimer = setTimeout(() => {
    hoveredParent.value = null
  }, delay)
}

function keepHovered() {
  clearTimeout(leaveTimer)
}

const selectedLabel = computed(() => {
  for (const opt of props.options) {
    if (String(opt.value) === String(props.modelValue)) return opt.label
    if (opt.children) {
      const child = opt.children.find(c => String(c.value) === String(props.modelValue))
      if (child) return child.label
    }
  }
  return ''
})

const activeChildren = computed(() => {
  if (!hoveredParent.value) return []
  const parent = props.options.find(o => o.value === hoveredParent.value)
  return parent?.children || []
})

function toggle() {
  if (show.value) { closeAll(); return }
  // Position
  if (rootRef.value) {
    const rect = rootRef.value.getBoundingClientRect()
    dropStyle.value = {
      top: (rect.bottom + 4) + 'px',
      left: rect.left + 'px',
      minWidth: Math.max(rect.width, 140) + 'px',
    }
  }
  show.value = true
  hoveredParent.value = null
}

function onParentHover(opt) {
  if (!opt.children || !opt.children.length) {
    hoveredParent.value = null
    return
  }
  hoveredParent.value = opt.value
  // Position sub-dropdown to the right
  if (rootRef.value) {
    const rect = rootRef.value.getBoundingClientRect()
    subStyle.value = {
      top: dropStyle.value.top,
      left: (rect.left + Math.max(rect.width, 140) + 8) + 'px',
      minWidth: '120px',
    }
  }
}

function select(opt) {
  // Click always selects — parent or child, regardless of children
  emitValue(opt.value)
  closeAll()
}

function selectChild(child) {
  emitValue(child.value)
  closeAll()
}

function emitValue(val) {
  emit('update:modelValue', val)
  emit('change', val)
}

function closeAll() {
  clearTimeout(leaveTimer)
  show.value = false
  hoveredParent.value = null
}

function onKeydown(e) {
  if (e.key === 'Escape') closeAll()
}

onMounted(() => document.addEventListener('keydown', onKeydown))
onUnmounted(() => document.removeEventListener('keydown', onKeydown))
</script>

<style scoped>
.cascade-select {
  position: relative;
  display: inline-block;
}

/* Trigger button — match GlassSelect */
.cs-trigger {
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
  white-space: nowrap;
}
.cs-trigger:hover { border-color: rgba(236, 72, 153, 0.4); }
.open .cs-trigger {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(236, 72, 153, 0.1);
}
.cs-label { overflow: hidden; text-overflow: ellipsis; }
.cs-arrow {
  width: 10px; height: 10px; flex-shrink: 0;
  color: var(--color-primary); opacity: 0.5;
  transition: transform 0.2s;
}
.open .cs-arrow { transform: rotate(180deg); }

/* Dropdowns */
.cs-dropdown {
  position: fixed;
  z-index: 9999;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.78);
  backdrop-filter: blur(20px) saturate(1.5);
  -webkit-backdrop-filter: blur(20px) saturate(1.5);
  border: 1px solid rgba(255, 255, 255, 0.6);
  box-shadow:
    0 12px 40px rgba(236, 72, 153, 0.12),
    0 4px 12px rgba(139, 92, 246, 0.06);
  padding: 6px;
  max-height: 280px;
  overflow-y: auto;
}

/* Option */
.cs-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 9px 14px;
  border-radius: 8px;
  font-size: 14px;
  color: var(--color-foreground);
  cursor: pointer;
  transition: all 0.15s;
  white-space: nowrap;
}
.cs-option:hover,
.cs-option.hover {
  background: rgba(236, 72, 153, 0.08);
  color: var(--color-primary);
}
.cs-option.active {
  background: rgba(236, 72, 153, 0.12);
  color: var(--color-primary);
  font-weight: 600;
}
.cs-caret {
  width: 6px; height: 10px;
  flex-shrink: 0;
  opacity: 0.4;
}
.cs-option.hover .cs-caret { opacity: 0.8; color: var(--color-primary); }

.cs-empty {
  padding: 12px; text-align: center;
  color: var(--text); font-size: 13px;
}

/* Overlay */
.cs-overlay {
  position: fixed; inset: 0; z-index: 9998;
}

/* Transitions */
.cs-drop-enter-active { transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1); }
.cs-drop-leave-active { transition: all 0.15s ease-in; }
.cs-drop-enter-from { opacity: 0; transform: translateY(-6px) scale(0.96); }
.cs-drop-leave-to { opacity: 0; transform: translateY(-4px) scale(0.97); }
</style>
