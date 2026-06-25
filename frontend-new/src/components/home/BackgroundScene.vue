<template>
  <div class="background-scene" aria-hidden="true">
    <!-- Decorative floating petals -->
    <div class="petal petal--1">🌸</div>
    <div class="petal petal--2">🌷</div>
    <div class="petal petal--3">💮</div>
    <div class="petal petal--4">🌺</div>
    <div class="petal petal--5">✿</div>
    <div class="petal petal--6">🌼</div>

    <!-- Loading state -->
    <template v-if="loading">
      <div
        v-for="i in 4" :key="'skel-' + i"
        class="hotspot-skeleton"
        :style="skeletonPositions[i - 1]"
      >
        <div class="skeleton-circle"></div>
      </div>
    </template>

    <!-- Error state -->
    <div v-else-if="error" class="bg-error glass-card">
      <p>🌸 加载失败</p>
      <button class="btn-outline btn-sm" @click="$emit('retry')">重试</button>
    </div>

    <!-- Hotspots -->
    <template v-else>
      <HotspotFlower
        v-for="(flower, idx) in hotspotFlowers"
        :key="flower.id"
        :flower="flower"
        :position="hotspotPositions[idx]"
        :is-active="activeId === flower.id"
        @select="$emit('select-flower', flower)"
      />
    </template>

    <!-- Bottom gradient fade so content is readable -->
    <div class="bg-fade-bottom"></div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import HotspotFlower from './HotspotFlower.vue'

const props = defineProps({
  flowers: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  error: { type: Boolean, default: false },
  activeId: { type: Number, default: null },
})

defineEmits(['select-flower', 'retry'])

// Use up to 4 flowers as hotspots
const hotspotFlowers = computed(() => props.flowers.slice(0, 4))

// Responsive hotspot positions
const hotspotPositions = [
  { top: '12%', left: '8%' },    // top-left
  { top: '8%', right: '10%' },   // top-right
  { top: '42%', left: '16%' },   // mid-left
  { top: '60%', right: '12%' },  // lower-right
]

const skeletonPositions = hotspotPositions
</script>

<style scoped>
.background-scene {
  position: fixed;
  inset: 0;
  z-index: 0;
  background:
    radial-gradient(ellipse at 15% 20%, rgba(244, 114, 182, 0.25) 0%, transparent 55%),
    radial-gradient(ellipse at 75% 50%, rgba(202, 138, 4, 0.12) 0%, transparent 50%),
    radial-gradient(ellipse at 40% 85%, rgba(219, 39, 119, 0.15) 0%, transparent 50%),
    linear-gradient(170deg, #FDF2F8 0%, #FCE7F3 35%, #FFF1F2 65%, #FEF3C7 100%);
  overflow: hidden;
  pointer-events: none;
}

/* Hotspot children are interactive */
.background-scene :deep(.hotspot-flower) {
  pointer-events: auto;
}

/* Decorative floating petals */
.petal {
  position: absolute;
  font-size: 24px;
  opacity: 0.3;
  pointer-events: none;
  animation: float-petal 8s ease-in-out infinite;
}
.petal--1 { top: 20%; left: 60%; animation-delay: 0s; font-size: 28px; }
.petal--2 { top: 35%; left: 30%; animation-delay: -2s; }
.petal--3 { top: 55%; left: 70%; animation-delay: -4s; font-size: 20px; }
.petal--4 { top: 70%; left: 45%; animation-delay: -6s; font-size: 22px; }
.petal--5 { top: 15%; left: 80%; animation-delay: -3s; font-size: 18px; }
.petal--6 { top: 50%; left: 10%; animation-delay: -1s; font-size: 26px; }

@keyframes float-petal {
  0%, 100% { transform: translateY(0) rotate(0deg); opacity: 0.25; }
  25% { transform: translateY(-12px) rotate(5deg); opacity: 0.35; }
  50% { transform: translateY(-4px) rotate(-3deg); opacity: 0.2; }
  75% { transform: translateY(-16px) rotate(2deg); opacity: 0.3; }
}

/* Skeleton loading */
.hotspot-skeleton {
  position: absolute;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}
.skeleton-circle {
  width: 84px;
  height: 84px;
  border-radius: 50%;
  background: rgba(255,255,255,0.3);
  animation: skeleton-pulse 1.5s ease-in-out infinite;
}
@keyframes skeleton-pulse {
  0%, 100% { opacity: 0.3; }
  50% { opacity: 0.6; }
}

/* Error state */
.bg-error {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  padding: 24px 32px;
  color: var(--text);
  pointer-events: auto;
}

/* Bottom fade */
.bg-fade-bottom {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 200px;
  background: linear-gradient(to top, rgba(255,255,255,0.8), transparent);
  pointer-events: none;
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .petal { animation: none; }
  .skeleton-circle { animation: none; opacity: 0.4; }
}

/* Mobile repositioning */
@media (max-width: 768px) {
  /* Override hotspot positions via CSS variables... simpler: just let the inline styles work with adjusted values */
  .petal { font-size: 16px; }
}
</style>
