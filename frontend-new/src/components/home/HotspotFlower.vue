<template>
  <div
    class="hotspot-flower"
    :class="{ active: isActive }"
    :style="positionStyle"
    role="button"
    :tabindex="0"
    :aria-label="`查看${flower?.name || '鲜花'}详情`"
    @click="$emit('select', flower)"
    @keydown.enter="$emit('select', flower)"
    @keydown.space.prevent="$emit('select', flower)"
  >
    <div class="hotspot-glow"></div>
    <div class="hotspot-inner">
      <FlowerPlaceholder :flower="flower" size="small" />
    </div>
    <span class="hotspot-label glass-card">{{ flower?.name || '' }}</span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import FlowerPlaceholder from './FlowerPlaceholder.vue'

const props = defineProps({
  flower: { type: Object, required: true },
  position: { type: Object, required: true },
  isActive: { type: Boolean, default: false },
})

defineEmits(['select'])

const positionStyle = computed(() => ({
  top: props.position.top,
  left: props.position.left,
  right: props.position.right,
  bottom: props.position.bottom,
}))
</script>

<style scoped>
.hotspot-flower {
  position: absolute;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  z-index: 1;
  transition: transform var(--transition-base);
  outline: none;
}
.hotspot-flower:hover,
.hotspot-flower:focus-visible {
  transform: scale(1.12);
}
.hotspot-flower:focus-visible .hotspot-glow {
  box-shadow: 0 0 0 3px var(--color-primary);
}
.hotspot-flower.active .hotspot-glow {
  box-shadow: 0 0 24px rgba(219, 39, 119, 0.5), 0 0 48px rgba(219, 39, 119, 0.25);
}

/* Glow ring */
.hotspot-glow {
  position: absolute;
  width: 110px;
  height: 110px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255,255,255,0.2) 0%, rgba(255,255,255,0.05) 50%, transparent 70%);
  box-shadow: 0 0 20px rgba(219, 39, 119, 0.2);
  animation: pulse-glow 3s ease-in-out infinite;
  pointer-events: none;
  top: -14px;
  left: -14px;
}
@keyframes pulse-glow {
  0%, 100% { opacity: 0.6; transform: scale(1); }
  50% { opacity: 1; transform: scale(1.08); }
}

/* Inner flower visual */
.hotspot-inner {
  border-radius: 50%;
  overflow: hidden;
  box-shadow: 0 4px 20px rgba(0,0,0,0.12);
  position: relative;
  z-index: 1;
}

/* Name label */
.hotspot-label {
  font-size: 13px;
  color: var(--text-h);
  padding: 6px 14px;
  border-radius: 20px;
  white-space: nowrap;
  font-weight: 500;
  background: rgba(255,255,255,0.55);
  backdrop-filter: blur(8px);
  box-shadow: var(--shadow-sm);
}

/* Respect reduced motion */
@media (prefers-reduced-motion: reduce) {
  .hotspot-glow { animation: none; }
  .hotspot-flower { transition: none; }
}

/* Mobile */
@media (max-width: 640px) {
  .hotspot-glow {
    width: 90px;
    height: 90px;
    top: -8px;
    left: -8px;
  }
  .hotspot-label {
    font-size: 11px;
    padding: 4px 10px;
  }
}
</style>
