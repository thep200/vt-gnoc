<script setup lang="ts">
defineProps<{ title: string; sub?: string }>()
</script>

<template>
  <div class="top">
    <div>
      <h1>{{ title }} <slot name="tag" /></h1>
      <div v-if="sub" class="muted">{{ sub }}</div>
    </div>
    <div class="row"><slot /></div>
  </div>
</template>
