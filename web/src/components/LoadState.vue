<script setup lang="ts">
/** Shows the slot once there is data; otherwise the loading, error or empty state. */
defineProps<{ loading: boolean; error: string; ready: boolean; empty?: string | false }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div v-if="error" class="alert bad" role="alert">
    {{ error }} <button class="linklike" type="button" @click="$emit('retry')">Thử lại</button>
  </div>
  <p v-if="!ready && loading" class="empty" role="status">Đang tải…</p>
  <p v-else-if="ready && empty" class="empty">{{ empty }}</p>
  <div v-else-if="ready" :aria-busy="loading"><slot /></div>
</template>
