<script setup lang="ts">
import type { Detail } from '../api/types'
import { fieldText, formatDateTime } from '../lib/format'

defineProps<{ request: Detail }>()
</script>

<template>
  <section class="card">
    <h2>Thông tin</h2>
    <dl class="cols facts">
      <div class="f"><dt>Loại dịch vụ</dt><dd>{{ request.service_type.name }}</dd></div>
      <div class="f">
        <dt>Người gửi</dt>
        <dd>{{ request.requester.full_name }}<span v-if="request.requester.unit" class="muted"> · {{ request.requester.unit.name }}</span></dd>
      </div>
      <div class="f">
        <dt>Mức ưu tiên</dt>
        <dd><span class="tag" :class="{ bad: request.priority === 'urgent' }">{{ request.priority === 'urgent' ? 'Khẩn' : 'Bình thường' }}</span></dd>
      </div>
      <div class="f"><dt>Ngày gửi</dt><dd>{{ formatDateTime(request.submitted_at) }}</dd></div>
      <div v-for="field in request.fields" :key="field.key" class="f" :class="{ wide: field.type === 'textarea' }">
        <dt>{{ field.label }}</dt>
        <dd class="pre">{{ fieldText(field, request.form_data[field.key]) }}</dd>
      </div>
    </dl>
    <div class="small muted">Lý do</div>
    <div class="pre">{{ request.reason || '—' }}</div>
    <template v-if="request.resolution">
      <div class="small muted" style="margin-top: 12px">Kết quả bàn giao</div>
      <div class="pre">{{ request.resolution }}</div>
    </template>
  </section>
</template>
