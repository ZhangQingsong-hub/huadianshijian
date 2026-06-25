<template>
  <div class="flower-list-page page-container">
    <router-link to="/" class="back-link">← 返回首页</router-link>
    <h1 class="page-title">鲜花商城</h1>

    <!-- Search & Filter Bar -->
    <div class="filter-bar glass-card">
      <input
        v-model="keyword"
        type="text"
        placeholder="搜索鲜花名称..."
        class="filter-input"
        @keyup.enter="search"
      />
      <GlassSelect
        v-model="sort"
        :options="sortOptions"
        placeholder="默认排序"
        class="filter-glass"
        @change="search"
      />
    </div>

    <!-- Loading -->
    <div v-if="loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>

    <!-- Empty -->
    <div v-else-if="!flowers.length" class="empty-state">
      暂无鲜花数据
    </div>

    <!-- Flower List -->
    <div v-else class="flower-list">
      <div
        v-for="flower in flowers"
        :key="flower.id"
        class="flower-item"
        @click="$router.push(`/flowers/${flower.id}`)"
      >
        <img
          :src="flower.main_image || flower.image_url || flower.image || '/placeholder.svg'"
          :alt="flower.name"
          class="flower-item-img"
        />
        <div class="flower-item-info">
          <span class="flower-item-name">{{ flower.name }}</span>
          <span class="flower-item-desc">{{ flower.meaning || '暂无花语' }}</span>
        </div>
        <div class="flower-item-right">
          <span class="flower-item-price">&yen;{{ flower.price }}</span>
          <span class="flower-item-sales">已售 {{ flower.sales_count || 0 }}</span>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="pagination">
      <button :disabled="page <= 1" @click="goPage(page - 1)" class="btn-outline">上一页</button>
      <span class="page-info">第 {{ page }} / {{ totalPages }} 页</span>
      <button :disabled="page >= totalPages" @click="goPage(page + 1)" class="btn-outline">下一页</button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '../../api'
import GlassSelect from '../../components/GlassSelect.vue'

const route = useRoute()
const router = useRouter()

const flowers = ref([])
const loading = ref(false)

const sortOptions = [
  { label: '默认排序', value: '' },
  { label: '价格从低到高', value: 'price_asc' },
  { label: '价格从高到低', value: 'price_desc' },
  { label: '销量优先', value: 'sales_desc' },
]
const keyword = ref('')
const category = ref('')
const sort = ref('')
const page = ref(1)
const size = ref(8)
const totalPages = ref(1)

async function fetchFlowers() {
  loading.value = true
  try {
    const params = {
      page: page.value,
      size: size.value,
    }
    if (keyword.value.trim()) params.keyword = keyword.value.trim()
    if (category.value) params.category = category.value
    if (sort.value) params.sort = sort.value
    const res = await api.get('/public/flowers', { params })
    const data = res.data || res
    flowers.value = data.list || data.records || data || []
    totalPages.value = Math.ceil((data.total || flowers.value.length) / size.value) || 1
  } catch {
    flowers.value = []
  } finally {
    loading.value = false
  }
}

function syncFromQuery() {
  const newKeyword = route.query.keyword || ''
  const newCategory = route.query.category || ''
  const newSort = route.query.sort || ''
  const newPage = parseInt(route.query.page) || 1

  keyword.value = newKeyword
  category.value = newCategory
  sort.value = newSort
  page.value = newPage
}

function fetchAndSync() {
  syncFromQuery()
  fetchFlowers()
}

function search() {
  page.value = 1
  fetchFlowers()
}

function goPage(p) {
  page.value = p
  fetchFlowers()
}

onMounted(() => {
  fetchAndSync()
})

watch(
  () => route.query,
  () => fetchAndSync(),
  { deep: true }
)
</script>

<style scoped>
.flower-list-page {
  max-width: 1200px;
  margin: 0 auto;
}

.filter-bar {
  display: flex;
  gap: 12px;
  padding: 16px 20px;
  border-radius: 14px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}
.filter-input {
  flex: 1;
  min-width: 160px;
  padding: 10px 14px;
  border: 1px solid rgba(255, 255, 255, 0.4);
  border-radius: 10px;
  font-size: 15px;
  background: rgba(255, 255, 255, 0.18);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  color: var(--text-h);
  outline: none;
}
.filter-input::placeholder {
  color: var(--text);
  opacity: 0.6;
}
.filter-input:hover {
  border-color: rgba(255, 255, 255, 0.55);
}
.filter-input:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(157, 23, 77, 0.1);
}
.filter-glass {
  min-width: 130px;
}
.loading-wrap {
  text-align: center;
  padding: 80px 0;
  color: var(--text);
}

.flower-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.flower-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: rgba(255,255,255,0.4);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  border: 1px solid rgba(255,255,255,0.5);
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background var(--transition-fast);
}
.flower-item:hover {
  background: rgba(255,255,255,0.6);
}
.flower-item-img {
  width: 64px;
  height: 64px;
  border-radius: 10px;
  object-fit: cover;
  flex-shrink: 0;
}
.flower-item-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.flower-item-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-h);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.flower-item-desc {
  font-size: 12px;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.flower-item-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
  flex-shrink: 0;
}
.flower-item-price {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-primary);
}
.flower-item-sales {
  font-size: 11px;
  color: var(--text);
}

.empty-state {
  text-align: center;
  padding: 80px 0;
  color: var(--text);
  font-size: 15px;
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  margin-top: 32px;
}
.page-info {
  font-size: 14px;
  color: var(--text);
}

</style>
