<script setup lang="ts">
defineProps<{ total: number; limit: number; offset: number }>()
defineEmits<{ move: [offset: number] }>()
</script>

<template>
  <div v-if="total > limit" class="row between pager">
    <span class="small muted">{{ offset + 1 }}–{{ Math.min(offset + limit, total) }} trong {{ total }}</span>
    <div class="row">
      <button class="btn sm" type="button" :disabled="offset === 0" @click="$emit('move', Math.max(0, offset - limit))">Trước</button>
      <button class="btn sm" type="button" :disabled="offset + limit >= total" @click="$emit('move', offset + limit)">Sau</button>
    </div>
  </div>
</template>
