<script setup lang="ts">
import type { Step, StepStatus } from '../api/types'
import { approverText, formatDateTime } from '../lib/format'

defineProps<{ steps: Step[] }>()

const LOOK: Record<StepStatus, { tone: string; mark?: string; text: string }> = {
  waiting: { tone: '', text: 'Chưa đến lượt' },
  active: { tone: 'now', text: 'Đang chờ duyệt' },
  approved: { tone: 'done', mark: '✓', text: 'Đã duyệt' },
  rejected: { tone: 'bad', mark: '✕', text: 'Đã từ chối' },
  returned: { tone: 'bad', mark: '↩', text: 'Đã trả lại' },
  skipped: { tone: 'skip', mark: '–', text: 'Bỏ qua vì không thoả điều kiện' },
  blocked: { tone: 'bad', mark: '!', text: 'Chưa tìm được người duyệt' },
}
const TASK = { pending: 'đang chờ', approved: 'đã duyệt', rejected: 'từ chối', returned: 'trả lại', cancelled: 'không cần nữa' }
</script>

<template>
  <p v-if="!steps.length" class="muted">Chưa gửi phê duyệt.</p>
  <ul v-else class="tl">
    <li v-for="step in steps" :key="step.step_no" :class="LOOK[step.status].tone" :data-i="LOOK[step.status].mark ?? step.step_no">
      <b>Bước {{ step.step_no }} · {{ step.name }}</b>
      <div class="small muted">
        {{ LOOK[step.status].text }}<template v-if="step.status === 'active' && step.tasks.length > 1">
          · {{ step.mode === 'ALL' ? 'tất cả phải duyệt' : 'một người duyệt là đủ' }}</template>
      </div>
      <div v-if="step.status === 'active' && step.due_at" class="small muted">
        Hạn duyệt {{ formatDateTime(step.due_at) }} <span v-if="step.overdue" class="tag bad">Quá hạn</span>
      </div>
      <div v-for="task in step.tasks" :key="task.id" class="small muted">
        {{ approverText(task.assignee, task.delegated_from) }} · {{ TASK[task.status] }}
        <template v-if="task.acted_at">{{ formatDateTime(task.acted_at) }}</template>
      </div>
    </li>
  </ul>
</template>
