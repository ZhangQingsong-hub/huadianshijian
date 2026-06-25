<template>
  <div class="date-picker" ref="rootRef">
    <!-- Trigger -->
    <button
      type="button"
      class="dp-trigger"
      :class="{ open: show }"
      @click="toggle"
    >
      <svg class="dp-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor"
        stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <rect x="3" y="4" width="18" height="18" rx="2" ry="2"/>
        <line x1="16" y1="2" x2="16" y2="6"/>
        <line x1="8" y1="2" x2="8" y2="6"/>
        <line x1="3" y1="10" x2="21" y2="10"/>
      </svg>
      <span class="dp-label">{{ displayText }}</span>
    </button>

    <!-- Teleport to body to escape stacking contexts from parent glass-cards -->
    <Teleport to="body">
      <!-- Overlay -->
      <div v-if="show" class="dp-overlay" @click="show = false"></div>

      <!-- Calendar Panel -->
      <Transition name="dp-pop">
        <div v-if="show" class="dp-panel" :style="panelStyle">
          <!-- Header -->
          <div class="dp-header">
          <button type="button" class="dp-nav" @click="prevMonth">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor"
              stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <polyline points="15 18 9 12 15 6"/>
            </svg>
          </button>
          <span class="dp-month-year">{{ year }}年 {{ month }}月</span>
          <button type="button" class="dp-nav" @click="nextMonth">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor"
              stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <polyline points="9 18 15 12 9 6"/>
            </svg>
          </button>
        </div>

        <!-- Weekday labels -->
        <div class="dp-weekdays">
          <span v-for="d in weekDays" :key="d" class="dp-weekday">{{ d }}</span>
        </div>

        <!-- Day cells -->
        <div class="dp-days">
          <button
            v-for="(day, idx) in days"
            :key="idx"
            type="button"
            class="dp-day"
            :class="{
              'dp-day--empty': !day,
              'dp-day--today': day && day.isToday,
              'dp-day--selected': day && day.isSelected,
              'dp-day--disabled': day && day.isDisabled,
              'dp-day--delivery': day && day.isSelected && !day.isDisabled,
            }"
            :disabled="!day || day.isDisabled"
            @click="day && !day.isDisabled && selectDay(day)"
          >
            <span v-if="day" class="dp-day-num">{{ day.num }}</span>
          </button>
        </div>

        <!-- Footer hint -->
        <div class="dp-footer">
          <span class="dp-hint">{{ hintText }}</span>
        </div>
      </div>
    </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  modelValue: { type: String, default: '' },
  minDate: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue'])

const weekDays = ['一', '二', '三', '四', '五', '六', '日']

const show = ref(false)
const rootRef = ref(null)
const panelStyle = ref({})
const viewDate = ref(new Date())

// Init viewDate to selected date or tomorrow
function initViewDate() {
  if (props.modelValue) {
    viewDate.value = new Date(props.modelValue)
  } else if (props.minDate) {
    viewDate.value = new Date(props.minDate)
  } else {
    const d = new Date()
    d.setDate(d.getDate() + 1)
    viewDate.value = d
  }
}

onMounted(() => initViewDate())

const year = computed(() => viewDate.value.getFullYear())
const month = computed(() => viewDate.value.getMonth() + 1)

const displayText = computed(() => {
  if (!props.modelValue) return '请选择送达日期'
  const d = new Date(props.modelValue)
  const now = new Date()
  const tomorrow = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1)
  const dayAfter = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 2)

  const fmt = `${d.getFullYear()}/${month.value}/${d.getDate()}`
  if (d.toDateString() === tomorrow.toDateString()) return `明天 (${fmt})`
  if (d.toDateString() === dayAfter.toDateString()) return `后天 (${fmt})`
  return fmt
})

const hintText = computed(() => {
  if (props.modelValue) {
    const d = new Date(props.modelValue)
    const now = new Date()
    const diff = Math.ceil((d - now) / (1000 * 60 * 60 * 24))
    const flowers = ['🌹', '🌷', '💐', '🌸', '🌺', '🌻', '🪷', '🌼']
    const icon = flowers[diff % flowers.length]
    return `${icon} 鲜花将在 ${diff} 天后送达`
  }
  return '🌸 请选择您期望的收花日期'
})

const minDateObj = computed(() => {
  if (props.minDate) return new Date(props.minDate)
  const d = new Date()
  d.setDate(d.getDate() + 1)
  d.setHours(0, 0, 0, 0)
  return d
})

const selectedDate = computed(() => {
  if (!props.modelValue) return null
  return new Date(props.modelValue)
})

const today = computed(() => {
  const d = new Date()
  d.setHours(0, 0, 0, 0)
  return d
})

const days = computed(() => {
  const y = viewDate.value.getFullYear()
  const m = viewDate.value.getMonth()
  const firstDay = new Date(y, m, 1)
  const lastDay = new Date(y, m + 1, 0)

  // Monday = 0 in our display
  let startDow = firstDay.getDay() - 1
  if (startDow < 0) startDow = 6

  const result = []

  // Empty cells before 1st
  for (let i = 0; i < startDow; i++) {
    result.push(null)
  }

  for (let d = 1; d <= lastDay.getDate(); d++) {
    const date = new Date(y, m, d)
    date.setHours(0, 0, 0, 0)

    const isToday = date.getTime() === today.value.getTime()
    const isSelected = selectedDate.value
      ? date.getTime() === new Date(selectedDate.value.getFullYear(), selectedDate.value.getMonth(), selectedDate.value.getDate()).getTime()
      : false
    const isDisabled = date < minDateObj.value

    result.push({ num: d, isToday, isSelected, isDisabled })
  }

  return result
})

function toggle() {
  if (show.value) {
    show.value = false
    return
  }
  // Compute position BEFORE showing so panel appears in the right place
  computePosition()
  show.value = true
}

function computePosition() {
  if (!rootRef.value) return
  const rect = rootRef.value.getBoundingClientRect()
  const panelW = 320
  const panelH = 380

  // Horizontal: keep within viewport, 12px margin
  let left = rect.left
  if (left + panelW > window.innerWidth - 12) {
    left = Math.max(12, window.innerWidth - panelW - 12)
  }

  // Vertical: prefer below trigger, flip above if not enough space
  const spaceBelow = window.innerHeight - rect.bottom
  if (spaceBelow >= panelH + 8 || spaceBelow >= rect.top) {
    panelStyle.value = {
      position: 'fixed',
      top: (rect.bottom + 8) + 'px',
      left: left + 'px',
    }
  } else {
    panelStyle.value = {
      position: 'fixed',
      top: (rect.top - panelH - 8) + 'px',
      left: left + 'px',
    }
  }
}

function selectDay(day) {
  const date = new Date(viewDate.value.getFullYear(), viewDate.value.getMonth(), day.num)
  const str = date.toISOString().split('T')[0]
  emit('update:modelValue', str)
  show.value = false
}

function prevMonth() {
  viewDate.value = new Date(viewDate.value.getFullYear(), viewDate.value.getMonth() - 1, 1)
}

function nextMonth() {
  viewDate.value = new Date(viewDate.value.getFullYear(), viewDate.value.getMonth() + 1, 1)
}

function onKeydown(e) {
  if (e.key === 'Escape') show.value = false
}

onMounted(() => document.addEventListener('keydown', onKeydown))
onUnmounted(() => document.removeEventListener('keydown', onKeydown))
</script>

<style scoped>
.date-picker {
  position: relative;
  display: block;
}

/* ---- Trigger ---- */
.dp-trigger {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border: 1px solid rgba(251, 207, 232, 0.5);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.22);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  font-size: 15px;
  font-family: var(--font-body);
  color: var(--text-h);
  cursor: pointer;
  transition: all var(--transition-fast);
  text-align: left;
}
.dp-trigger:hover {
  border-color: rgba(236, 72, 153, 0.4);
  background: rgba(255, 255, 255, 0.32);
}
.dp-trigger.open {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(219, 39, 119, 0.08);
}
.dp-icon {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  color: var(--color-primary);
  opacity: 0.6;
}
.dp-label {
  flex: 1;
}

/* ---- Overlay ---- */
.dp-overlay {
  position: fixed;
  inset: 0;
  z-index: 9998;
}

/* ---- Panel ---- */
.dp-panel {
  z-index: 9999;
  width: 320px;
  padding: 20px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.82);
  backdrop-filter: blur(24px) saturate(1.6);
  -webkit-backdrop-filter: blur(24px) saturate(1.6);
  border: 1px solid rgba(255, 255, 255, 0.7);
  box-shadow:
    0 16px 48px rgba(219, 39, 119, 0.12),
    0 4px 16px rgba(139, 92, 246, 0.06),
    inset 0 1px 0 rgba(255, 255, 255, 0.6);
}

/* ---- Header ---- */
.dp-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.dp-month-year {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-h);
  font-family: var(--font-body);
}
.dp-nav {
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 10px;
  background: rgba(236, 72, 153, 0.06);
  color: var(--color-primary);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s;
}
.dp-nav svg {
  width: 18px;
  height: 18px;
}
.dp-nav:hover {
  background: rgba(236, 72, 153, 0.14);
}

/* ---- Weekdays ---- */
.dp-weekdays {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 2px;
  margin-bottom: 6px;
}
.dp-weekday {
  text-align: center;
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
  opacity: 0.6;
  padding: 6px 0;
}

/* ---- Days ---- */
.dp-days {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 3px;
}
.dp-day {
  aspect-ratio: 1;
  border: none;
  border-radius: 10px;
  background: transparent;
  font-size: 14px;
  font-family: var(--font-body);
  color: var(--text-h);
  cursor: pointer;
  transition: all 0.15s;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}
.dp-day:hover:not(:disabled):not(.dp-day--selected) {
  background: rgba(236, 72, 153, 0.08);
}
.dp-day:disabled {
  color: #ccc;
  cursor: not-allowed;
}
.dp-day--today {
  font-weight: 700;
}
.dp-day--today::after {
  content: '';
  position: absolute;
  bottom: 4px;
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--color-primary);
}
.dp-day--selected {
  background: linear-gradient(135deg, #DB2777, #EC4899);
  color: #fff;
  font-weight: 600;
  box-shadow: 0 4px 12px rgba(219, 39, 119, 0.3);
}
.dp-day--selected.dp-day--today::after {
  background: rgba(255, 255, 255, 0.8);
}
.dp-day--delivery {
  animation: pop-pulse 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}
@keyframes pop-pulse {
  0% { transform: scale(0.85); }
  50% { transform: scale(1.1); }
  100% { transform: scale(1); }
}

/* ---- Footer ---- */
.dp-footer {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid rgba(251, 207, 232, 0.4);
  text-align: center;
}
.dp-hint {
  font-size: 13px;
  color: var(--text);
  opacity: 0.7;
}

/* ---- Transition ---- */
.dp-pop-enter-active { transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1); }
.dp-pop-leave-active { transition: all 0.15s ease-in; }
.dp-pop-enter-from { opacity: 0; transform: translateY(-8px) scale(0.94); }
.dp-pop-leave-to { opacity: 0; transform: translateY(-4px) scale(0.96); }

/* ---- Responsive ---- */
@media (max-width: 400px) {
  .dp-panel {
    width: calc(100vw - 32px);
    left: 16px !important;
  }
}
</style>
