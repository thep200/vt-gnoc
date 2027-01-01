<script setup lang="ts">
import type { Status } from '../api/types'
import { STATUS } from '../lib/format'

defineProps<{ status: Status }>()
</script>

<template>
  <span class="tag" :class="STATUS[status]?.tone">{{ STATUS[status]?.label ?? status }}</span>
</template>
