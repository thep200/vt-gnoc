<script setup lang="ts">
import type { StepPreview } from '../api/types'
import { previewText } from '../lib/format'

defineProps<{ steps: StepPreview[] }>()
</script>

<template>
  <p v-if="!steps.length" class="muted">Dịch vụ này không cần phê duyệt.</p>
  <ul v-else class="tl">
    <li
      v-for="step in steps"
      :key="step.step_no"
      :class="{ bad: !step.skipped && (step.blocked || !step.approvers.length), skip: step.skipped }"
      :data-i="step.skipped ? '–' : step.step_no"
    >
      <b>{{ step.name }}</b>
      <div class="small muted">{{ previewText(step) }}</div>
    </li>
  </ul>
</template>
