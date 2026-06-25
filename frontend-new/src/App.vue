<template>
  <router-view />
  <ConfirmDialog ref="confirmRef" />
</template>

<script setup>
import { ref, provide } from 'vue'
import ConfirmDialog from './components/ConfirmDialog.vue'

const confirmRef = ref(null)

provide('$confirm', (msg, type) => confirmRef.value?.show(msg, type))
</script>
