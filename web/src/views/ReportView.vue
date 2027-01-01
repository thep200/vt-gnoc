<script setup lang="ts">
import { computed, ref } from 'vue'
import { sr } from '../api/sr'
import type { ReportFigures, ReportLine } from '../api/types'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import { useLoad } from '../components/useLoad'
import { duration, percent, vietnamDay } from '../lib/format'

const from = ref(vietnamDay(29))
const to = ref(vietnamDay())
const { data, error, loading, reload } = useLoad(() => sr.requestReport(from.value, to.value))

const COLUMNS: { label: string; value: (f: ReportFigures) => string }[] = [
  { label: 'Số yêu cầu', value: (f) => String(f.total) },
  { label: 'Đã duyệt xong', value: (f) => String(f.approved) },
  { label: 'Thời gian duyệt TB', value: (f) => duration(f.avg_approval_seconds) },
  { label: 'Đã xử lý xong', value: (f) => String(f.resolved) },
  { label: 'Thời gian xử lý TB', value: (f) => duration(f.avg_handling_seconds) },
  {
    label: 'Quá hạn duyệt',
    value: (f) => (f.overdue_rate === null ? '—' : `${percent(f.overdue_rate)} (${f.overdue}/${f.with_deadline})`),
  },
]
const tables = computed<{ title: string; head: string; lines: ReportLine[] }[]>(() => [
  { title: 'Theo đơn vị xử lý', head: 'Đơn vị', lines: data.value?.by_unit ?? [] },
  { title: 'Theo loại dịch vụ', head: 'Loại dịch vụ', lines: data.value?.by_service_type ?? [] },
])
</script>

<template>
  <PageHead title="Báo cáo yêu cầu dịch vụ" sub="Tính theo ngày gửi yêu cầu, gồm các đơn vị bạn được xem">
    <form class="row" @submit.prevent="reload">
      <label class="check">Từ <input v-model="from" type="date" required :max="to" /></label>
      <label class="check">đến <input v-model="to" type="date" required :min="from" /></label>
      <button class="btn p" type="submit" :disabled="loading">Xem</button>
    </form>
  </PageHead>
  <LoadState :loading="loading" :error="error" :ready="!!data" :empty="!data?.total.total && 'Không có yêu cầu nào được gửi trong khoảng này.'" @retry="reload">
    <div class="grid">
      <div class="grid g3">
        <div v-for="column in COLUMNS" :key="column.label" class="card stat">
          <span class="muted">{{ column.label }}</span><b>{{ column.value(data!.total) }}</b>
        </div>
      </div>
      <section v-for="table in tables" :key="table.title" class="card">
        <h2>{{ table.title }}</h2>
        <div class="scroll">
          <table>
            <thead>
              <tr><th>{{ table.head }}</th><th v-for="column in COLUMNS" :key="column.label">{{ column.label }}</th></tr>
            </thead>
            <tbody>
              <tr v-for="line in table.lines" :key="line.id">
                <td>{{ line.name }}</td><td v-for="column in COLUMNS" :key="column.label">{{ column.value(line) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  </LoadState>
</template>
