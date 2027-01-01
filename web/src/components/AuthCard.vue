<script setup lang="ts">
defineProps<{ title: string }>()
</script>

<template>
  <div class="auth">
    <div class="card">
      <h1>{{ title }}</h1>
      <slot />
    </div>
  </div>
</template>
