import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../api'

export const useCartStore = defineStore('cart', () => {
  const items = ref([])
  const loading = ref(false)
  const selectedIds = ref([])

  async function fetchCart() {
    loading.value = true
    try { const res = await api.get('/user/cart'); items.value = res.data || [] } finally { loading.value = false }
  }
  async function addToCart(flowerId, quantity = 1) { await api.post('/user/cart', { flower_id: flowerId, quantity }); await fetchCart() }
  async function updateQuantity(itemId, quantity) { await api.put(`/user/cart/${itemId}`, { quantity }); await fetchCart() }
  async function removeItem(itemId) { await api.delete(`/user/cart/${itemId}`); await fetchCart() }
  function toggleSelectAll() {
    if (selectedIds.value.length === items.value.length) selectedIds.value = []
    else selectedIds.value = items.value.map(i => i.id)
  }
  const totalAmount = computed(() =>
    items.value.filter(i => selectedIds.value.includes(i.id)).reduce((sum, i) => sum + i.price * i.quantity, 0)
  )
  return { items, loading, selectedIds, totalAmount, fetchCart, addToCart, updateQuantity, removeItem, toggleSelectAll }
})
