<script setup lang="ts" generic="K extends string">
defineProps<{ tabs: { key: K; label: string; count?: number }[]; modelValue: K }>()
defineEmits<{ 'update:modelValue': [key: K] }>()
</script>

<template>
  <div class="tabs">
    <button
      v-for="tab in tabs"
      :key="tab.key"
      type="button"
      :class="{ on: tab.key === modelValue }"
      :aria-pressed="tab.key === modelValue"
      @click="$emit('update:modelValue', tab.key)"
    >
      {{ tab.count === undefined ? tab.label : `${tab.label} ${tab.count}` }}
    </button>
    <slot />
  </div>
</template>
