<template>
  <div class="home-new">
    <!-- Main content -->
    <div class="home-content">
      <!-- Three-column layout: cart | detail+hotspots | flower list -->
      <section class="home-layout">
        <!-- Left: Cart -->
        <aside class="layout-left">
          <CartMiniPanel />
        </aside>

        <!-- Center: Detail card + hotspots -->
        <div class="layout-center">
          <!-- Loading / Error for recommended -->
          <div v-if="recLoading" class="center-state">
            <div class="spinner"></div>
          </div>
          <div v-else-if="recError" class="center-state">
            <p>加载失败</p>
            <button class="btn-outline btn-sm" @click="fetchRecommended">重试</button>
          </div>

          <!-- Stage: hotspots above, card below -->
          <div v-else class="center-stage">
            <!-- Lotus pond: glass card with floating lily leaves -->
            <div class="pond-card glass-card-strong">
              <div class="pond-ripple pond-ripple--1"></div>
              <div class="pond-ripple pond-ripple--2"></div>
              <div class="pond-ripple pond-ripple--3"></div>
              <div class="lotus-strip" :class="{ 'is-swapping': carouselSwapping }">
                <button
                  v-for="(f, i) in visibleFlowers"
                  :key="f.id"
                  class="lotus-chip"
                  :class="[`lotus-${(i + shapeOffset) % 4}`, { active: activeFlower?.id === f.id }]"
                  @click="setActiveFlower(f)"
                  :aria-label="`查看${f.name}`"
                >
                  <FlowerPlaceholder :flower="f" size="small" />
                </button>
              </div>
            </div>

            <FlowerDetailOverlay
              :flower="activeFlower"
              :loading="recLoading"
              @select-flower="setActiveFlower"
            />
          </div>
        </div>

        <!-- Right: Flower grid -->
        <aside class="layout-right">
          <FlowerGridPanel
            :active-id="activeFlower?.id"
            :filter-category="currentFilter.category"
            :filter-keyword="currentFilter.keyword"
            @select-flower="setActiveFlower"
          />
        </aside>
      </section>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { useCartStore } from '../../stores/cart'
import api from '../../api'
import FlowerPlaceholder from '../../components/home/FlowerPlaceholder.vue'
import FlowerDetailOverlay from '../../components/home/FlowerDetailOverlay.vue'
import CartMiniPanel from '../../components/home/CartMiniPanel.vue'
import FlowerGridPanel from '../../components/home/FlowerGridPanel.vue'

const route = useRoute()
const authStore = useAuthStore()
const cartStore = useCartStore()

// --- Data ---
const recommended = ref([])
const recLoading = ref(true)
const recError = ref(false)
const activeFlower = ref(null)

const currentFilter = reactive({
  category: '',
  keyword: '',
})

// --- Fetch data ---
async function fetchRecommended() {
  recLoading.value = true
  recError.value = false
  try {
    const res = await api.get('/public/flowers/recommended')
    recommended.value = res.data || res || []
    if (!activeFlower.value && recommended.value.length) {
      activeFlower.value = recommended.value[0]
    }
  } catch {
    recError.value = true
  } finally {
    recLoading.value = false
  }
}

// --- Carousel ---
const CAROUSEL_SIZE = 8
const CAROUSEL_INTERVAL = 4000
const carouselStart = ref(0)
const shapeOffset = ref(0)
const carouselSwapping = ref(false)
let carouselTimer = null

const visibleFlowers = computed(() => {
  if (!recommended.value.length) return []
  const list = []
  for (let i = 0; i < Math.min(CAROUSEL_SIZE, recommended.value.length); i++) {
    list.push(recommended.value[(carouselStart.value + i) % recommended.value.length])
  }
  return list
})

function startCarousel() {
  stopCarousel()
  if (recommended.value.length < CAROUSEL_SIZE) return
  carouselTimer = setInterval(() => {
    carouselSwapping.value = true
    setTimeout(() => {
      carouselStart.value = (carouselStart.value + 1) % recommended.value.length
      shapeOffset.value = (shapeOffset.value + 1) % 4
      carouselSwapping.value = false
    }, 400)
  }, CAROUSEL_INTERVAL)
}

function stopCarousel() {
  if (carouselTimer) { clearInterval(carouselTimer); carouselTimer = null }
}

watch(() => recommended.value.length, (len) => {
  if (len >= CAROUSEL_SIZE) startCarousel()
})

// --- Actions ---
function setActiveFlower(flower) {
  activeFlower.value = flower
}

// --- Watch route query for filter changes ---
watch(
  () => route.query,
  (q) => {
    currentFilter.category = q.category || ''
    currentFilter.keyword = q.keyword || ''
  },
  { deep: true, immediate: true }
)

// --- Init ---
onMounted(async () => {
  await fetchRecommended()
  if (recommended.value.length >= CAROUSEL_SIZE) startCarousel()
  if (authStore.isLoggedIn) {
    cartStore.fetchCart()
  }
})

onUnmounted(() => {
  stopCarousel()
})
</script>

<style scoped>
.home-new {
  position: relative;
}

/* Main content */
.home-content {
  position: relative;
}

/* Three-column grid — full width, panels at edges */
.home-layout {
  display: grid;
  grid-template-columns: 280px 1fr 280px;
  gap: 24px;
  align-items: start;
  padding: 0 0 16px;
  width: 100%;
}

/* Right panel only: sticky. Left (cart) scrolls with page */
.layout-right {
  position: sticky;
  top: 80px;
}
.layout-left {
  position: sticky;
  top: 80px;
}

/* Center column */
.layout-center {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 40px;
}

/* Center states (loading / error) */
.center-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 24px;
  color: var(--text);
}

/* ============================================================
   Center stage: card + hotspots in a flow layout
   ============================================================ */
.center-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 24px;
}

/* ============================================================
   Lotus Pond — glass card with floating lily leaves
   ============================================================ */
.pond-card {
  position: relative;
  width: 100%;
  max-width: 720px;
  border-radius: var(--radius-lg);
  padding: 20px 22px 16px;
  background: rgba(236, 253, 243, 0.42);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  border: 1px solid rgba(255, 255, 255, 0.55);
  box-shadow:
    0 8px 32px rgba(22, 163, 74, 0.06),
    0 2px 8px rgba(5, 150, 105, 0.04),
    inset 0 1px 0 rgba(255, 255, 255, 0.5);
  overflow: hidden;
}

/* Water ripples inside the pond */
.pond-ripple {
  position: absolute;
  border-radius: 50%;
  border: 1.5px solid rgba(22, 163, 74, 0.14);
  pointer-events: none;
  animation: ripple-expand 4s ease-out infinite;
}
.pond-ripple--1 {
  width: 50px; height: 50px;
  top: 18%; left: 10%;
  animation-delay: 0s;
}
.pond-ripple--2 {
  width: 38px; height: 38px;
  top: 50%; right: 14%;
  animation-delay: -1.5s;
}
.pond-ripple--3 {
  width: 44px; height: 44px;
  bottom: 22%; left: 52%;
  animation-delay: -3s;
}
@keyframes ripple-expand {
  0% { transform: scale(1); opacity: 0.45; }
  100% { transform: scale(2.8); opacity: 0; }
}

/* Lotus strip — floating leaves, crossfade on carousel swap */
.lotus-strip {
  position: relative;
  z-index: 1;
  display: flex;
  gap: 12px;
  justify-content: center;
  align-items: center;
  flex-wrap: nowrap;
  transition: opacity 0.4s ease;
}
.lotus-strip.is-swapping {
  opacity: 0.35;
}

/* Lotus chip — image only, no label */
.lotus-chip {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 0;
  border: none;
  background: none;
  cursor: pointer;
  transition: transform 0.3s cubic-bezier(0.34, 1.56, 0.64, 1), filter 0.3s ease;
  font-family: var(--font-body);
}
.lotus-chip:hover {
  transform: translateY(-6px);
}
.lotus-chip.active {
  transform: translateY(-10px);
  filter: drop-shadow(0 8px 20px rgba(0, 0, 0, 0.08));
}

/* ============================================================
   Hotspot chip overrides — rounded square, keep original flower colors
   ============================================================ */
.lotus-chip :deep(.flower-placeholder) {
  width: 72px;
  height: 72px;
  border-radius: 14px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  transition: all 0.3s ease;
}

.lotus-chip:hover :deep(.flower-placeholder) {
  box-shadow: 0 6px 22px rgba(219, 39, 119, 0.2);
  transform: scale(1.05);
}

.lotus-chip.active :deep(.flower-placeholder) {
  transform: scale(1.1);
  border-radius: 16px;
  border: 2px solid rgba(255, 255, 255, 0.7);
  box-shadow:
    0 12px 36px rgba(0, 0, 0, 0.12),
    0 4px 12px rgba(0, 0, 0, 0.06),
    0 0 0 8px rgba(255, 255, 255, 0.25),
    0 0 24px rgba(219, 39, 119, 0.15);
}

/* ============================================================
   Responsive
   ============================================================ */
@media (max-width: 1200px) {
  .home-layout {
    grid-template-columns: 240px 1fr 240px;
    gap: 20px;
    padding: 0 0 40px;
  }
}

@media (max-width: 640px) {
  .home-layout {
    padding: 0 8px 32px;
  }
  .lotus-strip {
    gap: 14px;
  }
  .pond-card {
    padding: 14px 16px 12px;
  }
}

</style>
