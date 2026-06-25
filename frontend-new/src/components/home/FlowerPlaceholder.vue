<template>
  <div
    class="flower-placeholder"
    :class="[`size-${size}`, { [`scheme-${colorScheme}`]: !imageUrl }]"
    role="img"
    :aria-label="name || '鲜花图片'"
  >
    <!-- Real uploaded image -->
    <img v-if="imageUrl" :src="imageUrl" :alt="name" class="flower-img" />

    <!-- Fallback: gradient + emoji when no image -->
    <template v-else>
      <div class="flower-gradients">
        <div class="petal-layer petal-1"></div>
        <div class="petal-layer petal-2"></div>
        <div class="petal-layer petal-3"></div>
      </div>
      <span class="flower-emoji" aria-hidden="true">{{ emoji }}</span>
      <div class="flower-center"></div>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  flower: { type: Object, default: () => ({}) },
  size: { type: String, default: 'small', validator: v => ['large', 'small'].includes(v) },
})

const name = computed(() => props.flower?.name || props.flower?.flower_name || '')

const imageUrl = computed(() => {
  const url = props.flower?.flower_image || props.flower?.main_image || props.flower?.image_url || props.flower?.image || ''
  if (!url) return ''
  // Normalize: ensure it's a full URL or a relative path
  if (url.startsWith('http://') || url.startsWith('https://')) return url
  if (url.startsWith('/')) return url
  return url
})

// Map flower IDs, categories, or names to color schemes (0-3)
const colorScheme = computed(() => {
  const id = props.flower?.id || props.flower?.category_id || 0
  // Try to detect from category name
  const catName = (props.flower?.category_name || props.flower?.name || '').toLowerCase()
  if (catName.includes('玫瑰') || catName.includes('rose') || catName.includes('红')) return 0
  if (catName.includes('康乃馨') || catName.includes('carnation') || catName.includes('粉')) return 1
  if (catName.includes('向日葵') || catName.includes('sunflower') || catName.includes('阳光') || catName.includes('黄')) return 2
  return (id % 4 + 4) % 4
})

// Emoji per scheme
const emoji = computed(() => {
  const emojis = ['🌹', '💐', '🌻', '🌸']
  return emojis[colorScheme.value] || '🌸'
})
</script>

<style scoped>
.flower-placeholder {
  position: relative;
  border-radius: var(--radius-md);
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

/* === Sizes === */
.size-large {
  width: 260px;
  height: 260px;
}
.size-small {
  width: 64px;
  height: 64px;
  border-radius: var(--radius-sm);
}

/* === Color schemes === */
.scheme-0 { background: radial-gradient(circle at 35% 35%, #F43F5E 0%, #E11D48 40%, #BE123C 100%); }
.scheme-1 { background: radial-gradient(circle at 35% 35%, #F9A8D4 0%, #EC4899 40%, #BE185D 100%); }
.scheme-2 { background: radial-gradient(circle at 35% 35%, #FDE047 0%, #F59E0B 40%, #D97706 100%); }
.scheme-3 { background: radial-gradient(circle at 35% 35%, #E9D5FF 0%, #C084FC 40%, #7E22CE 100%); }

/* Petal layers */
.flower-gradients {
  position: absolute;
  inset: 0;
  pointer-events: none;
}
.petal-layer {
  position: absolute;
  border-radius: 50%;
  opacity: 0.35;
}
.size-large .petal-1 {
  width: 136px; height: 136px;
  top: -24px; left: -16px;
  background: radial-gradient(circle, rgba(255,255,255,0.3) 0%, transparent 70%);
}
.size-large .petal-2 {
  width: 110px; height: 110px;
  top: 16px; right: -28px;
  background: radial-gradient(circle, rgba(255,255,255,0.25) 0%, transparent 70%);
}
.size-large .petal-3 {
  width: 104px; height: 104px;
  bottom: -16px; left: 32px;
  background: radial-gradient(circle, rgba(255,255,255,0.2) 0%, transparent 70%);
}
.size-small .petal-layer { display: none; }

/* Emoji */
.flower-emoji {
  position: relative;
  z-index: 2;
  filter: drop-shadow(0 2px 4px rgba(0,0,0,0.15));
  pointer-events: none;
  line-height: 1;
}
.size-large .flower-emoji {
  font-size: 100px;
}
.size-small .flower-emoji {
  font-size: 28px;
}

/* Center highlight */
.flower-center {
  position: absolute;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(0,0,0,0.08) 0%, transparent 60%);
  pointer-events: none;
}
.size-large .flower-center {
  width: 56px; height: 56px;
}
.size-small .flower-center {
  width: 16px; height: 16px;
}

/* Real image */
.flower-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: inherit;
}
</style>
