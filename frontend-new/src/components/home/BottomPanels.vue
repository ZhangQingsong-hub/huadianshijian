<template>
  <div class="bottom-panels">
    <div class="panel panel--cart">
      <CartMiniPanel />
    </div>
    <div class="panel panel--grid">
      <FlowerGridPanel
        :active-id="activeId"
        :filter-category="filterCategory"
        :filter-keyword="filterKeyword"
        @select-flower="$emit('select-flower', $event)"
      />
    </div>
  </div>
</template>

<script setup>
import CartMiniPanel from './CartMiniPanel.vue'
import FlowerGridPanel from './FlowerGridPanel.vue'

defineProps({
  activeId: { type: Number, default: null },
  filterCategory: { type: String, default: '' },
  filterKeyword: { type: String, default: '' },
})

defineEmits(['select-flower'])
</script>

<style scoped>
.bottom-panels {
  display: grid;
  grid-template-columns: 360px 360px;
  gap: 24px;
  align-items: start;
  position: relative;
  z-index: 10;
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 16px 48px;
}

.panel {
  min-height: 0;
}

/* Mobile: stack vertically, cart below grid */
@media (max-width: 1024px) {
  .bottom-panels {
    grid-template-columns: 300px 300px;
    gap: 16px;
  }
}

@media (max-width: 768px) {
  .bottom-panels {
    grid-template-columns: 1fr;
  }
  .panel--cart {
    order: 2;
  }
  .panel--grid {
    order: 1;
  }
}
</style>
