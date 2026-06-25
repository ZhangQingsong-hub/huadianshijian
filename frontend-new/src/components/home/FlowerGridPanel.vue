<template>
  <div class="flower-grid-panel glass-card-strong">
    <!-- Header -->
    <div class="grid-header">
      <div class="grid-header-top">
        <h3 class="grid-title">🌸 鲜花列表</h3>
        <router-link to="/flowers" class="grid-more-link">鲜花商城 →</router-link>
      </div>
      <div class="grid-filters">
        <GlassSelect
          v-model="localSort"
          :options="sortOptions"
          placeholder="默认排序"
          @change="refetch(1)"
        />
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="grid-state">
      <div class="spinner"></div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="grid-state">
      <p class="error-text">加载失败</p>
      <button class="btn-outline btn-sm" @click="refetch()">重试</button>
    </div>

    <!-- Empty -->
    <div v-else-if="!flowers.length" class="grid-state">
      <p class="empty-icon">🌿</p>
      <p class="empty-text">暂无鲜花</p>
    </div>

    <!-- List -->
    <div v-else class="grid-list">
      <div
        v-for="flower in flowers"
        :key="flower.id"
        class="grid-item"
        :class="{ 'grid-item--active': activeId === flower.id }"
        @click="$emit('select-flower', flower)"
        role="button"
        :tabindex="0"
        :aria-label="flower.name"
        @keydown.enter="$emit('select-flower', flower)"
      >
        <FlowerPlaceholder :flower="flower" size="small" />
        <div class="grid-item-info">
          <span class="grid-item-name">{{ flower.name }}</span>
          <span class="grid-item-desc">{{ flower.meaning || '暂无花语' }}</span>
          <div class="grid-item-qty" @click.stop>
            <button class="qty-btn" @click="decQty(flower.id)" :disabled="qtyOf(flower.id) <= 1">−</button>
            <span class="qty-val">{{ qtyOf(flower.id) }}</span>
            <button class="qty-btn" @click="incQty(flower.id)" :disabled="qtyOf(flower.id) >= (flower.stock || 99)">+</button>
            <button class="qty-add" @click="addToCart(flower)" :disabled="cartLoading[flower.id]">
              <span v-if="cartLoading[flower.id]" class="spinner spinner--sm"></span>
              <span v-else>🛒</span>
            </button>
          </div>
        </div>
        <div class="grid-item-right">
          <span class="grid-item-price">&yen;{{ flower.price }}</span>
          <span class="grid-item-sales">已售 {{ flower.sales_count || 0 }}</span>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="grid-pagination">
      <button class="page-btn" :disabled="page <= 1" @click="refetch(page - 1)">‹ 上一页</button>
      <span class="page-info">{{ page }} / {{ totalPages }}</span>
      <button class="page-btn" :disabled="page >= totalPages" @click="refetch(page + 1)">下一页 ›</button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue'
import api from '../../api'
import { useCartStore } from '../../stores/cart'
import { useAuthStore } from '../../stores/auth'
import FlowerPlaceholder from './FlowerPlaceholder.vue'
import GlassSelect from '../GlassSelect.vue'

const props = defineProps({
  activeId: { type: Number, default: null },
  filterCategory: { type: String, default: '' },
  filterKeyword: { type: String, default: '' },
})

defineEmits(['select-flower'])

const flowers = ref([])
const loading = ref(false)
const error = ref(false)
const page = ref(1)
const totalPages = ref(1)
const localSort = ref('')
const cartStore = useCartStore()
const authStore = useAuthStore()

// Qty per flower and cart loading state
const qtys = reactive({})
const cartLoading = reactive({})

function qtyOf(flowerId) {
  return qtys[flowerId] || 1
}

function incQty(flowerId) {
  const flower = flowers.value.find(f => f.id === flowerId)
  const max = flower ? Math.min(flower.stock || 99, 99) : 99
  if ((qtys[flowerId] || 1) < max) {
    qtys[flowerId] = (qtys[flowerId] || 1) + 1
  }
}

function decQty(flowerId) {
  if ((qtys[flowerId] || 1) > 1) {
    qtys[flowerId] = (qtys[flowerId] || 1) - 1
  }
}

async function addToCart(flower) {
  if (!authStore.isLoggedIn) return
  const qty = qtyOf(flower.id)
  cartLoading[flower.id] = true
  try {
    await cartStore.addToCart(flower.id, qty)
    qtys[flower.id] = 1 // reset qty after adding
  } catch { /* ignore */ }
  finally { cartLoading[flower.id] = false }
}

const sortOptions = [
  { label: '默认排序', value: '' },
  { label: '价格从低到高', value: 'price_asc' },
  { label: '价格从高到低', value: 'price_desc' },
  { label: '销量优先', value: 'sales_desc' },
]

async function refetch(p = 1) {
  loading.value = true
  error.value = false
  page.value = p
  try {
    const params = { page: p, size: 50 }
    if (props.filterCategory) params.category = props.filterCategory
    if (props.filterKeyword) params.keyword = props.filterKeyword
    if (localSort.value) params.sort = localSort.value
    else params.sort = 'default'

    const res = await api.get('/public/flowers', { params })
    const list = res.list || res.data?.list || res.data || []
    flowers.value = list
    totalPages.value = Math.max(1, Math.ceil((res.total || list.length) / 50))
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

// Watch external filter changes
watch(() => props.filterCategory, () => {
  refetch(1)
})
watch(() => props.filterKeyword, (val) => {
  if (val) refetch(1)
})

onMounted(() => {
  refetch(1)
})
</script>

<style scoped>
.flower-grid-panel {
  border-radius: var(--radius-lg);
  padding: 14px;
  display: flex;
  flex-direction: column;
  max-height: 590px;
}

/* Header */
.grid-header {
  margin-bottom: 10px;
}
.grid-header-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
.grid-title {
  font-family: var(--font-display);
  font-size: 16px;
  color: var(--color-primary);
  margin: 0;
}
.grid-more-link {
  font-size: 11px;
  font-weight: 500;
  color: var(--color-primary);
  text-decoration: none;
  padding: 3px 10px;
  border-radius: 8px;
  background: rgba(255,255,255,0.3);
  border: 1px solid rgba(255,255,255,0.4);
  transition: all var(--transition-fast);
  white-space: nowrap;
}
.grid-more-link:hover {
  background: rgba(157, 23, 77, 0.15);
  color: var(--color-primary-dark);
}
.grid-filters {
  display: flex;
  gap: 7px;
}
.grid-filters :deep(.glass-select) {
  flex: 1;
}

/* States */
.grid-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 27px 6px;
}
.empty-icon { font-size: 24px; margin: 0 0 6px; }
.empty-text, .error-text { font-size: 11px; color: var(--text); margin: 0 0 6px; }

/* List */
.grid-list {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding-right: 3px;
}
.grid-item {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 7px;
  background: rgba(255,255,255,0.4);
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition:
    background 0.2s,
    transform 0.25s ease,
    box-shadow 0.25s ease;
}
.grid-item:hover {
  background: rgba(255,255,255,0.55);
  transform: translateY(-1px);
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.06);
}
.grid-item--active {
  background: rgba(255,255,255,0.72);
  transform: translateY(-4px);
  box-shadow:
    0 10px 32px rgba(0, 0, 0, 0.1),
    0 3px 8px rgba(0, 0, 0, 0.06);
}
.grid-item-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.grid-item-name {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-h);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.grid-item-desc {
  font-size: 10px;
  font-weight: 500;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.grid-item-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 1px;
  flex-shrink: 0;
}
.grid-item-price {
  font-size: 13px;
  font-weight: 700;
  color: var(--color-primary);
}
.grid-item-sales {
  font-size: 10px;
  font-weight: 500;
  color: var(--text);
}

/* Quantity controls */
.grid-item-qty {
  display: flex;
  align-items: center;
  gap: 3px;
  margin-top: 4px;
}
.grid-item-qty .qty-btn {
  width: 20px; height: 20px;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: rgba(255,255,255,0.6);
  font-size: 11px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-h);
  transition: all var(--transition-fast);
  padding: 0;
  line-height: 1;
}
.grid-item-qty .qty-btn:hover:not(:disabled) {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}
.grid-item-qty .qty-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}
.grid-item-qty .qty-val {
  font-size: 10px;
  font-weight: 600;
  color: var(--text-h);
  min-width: 16px;
  text-align: center;
}
.grid-item-qty .qty-add {
  width: 24px; height: 24px;
  border-radius: 50%;
  border: 1px solid var(--color-primary);
  background: rgba(236, 72, 153, 0.1);
  font-size: 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-primary);
  transition: all var(--transition-fast);
  margin-left: 4px;
  padding: 0;
}
.grid-item-qty .qty-add:hover:not(:disabled) {
  background: var(--color-primary);
  color: white;
}
.grid-item-qty .qty-add:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

/* Pagination */
.grid-pagination {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px solid var(--border);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}
.page-btn {
  padding: 5px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: white;
  font-size: 10px;
  color: var(--text-h);
  cursor: pointer;
  transition: all var(--transition-fast);
}
.page-btn:hover:not(:disabled) {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}
.page-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.page-info {
  font-size: 10px;
  color: var(--text);
}

</style>
