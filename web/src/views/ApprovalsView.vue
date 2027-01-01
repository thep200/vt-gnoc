<script setup lang="ts">
import { sr } from '../api/sr'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import { useLoad } from '../components/useLoad'
import { formatDateTime, waited } from '../lib/format'

const { data, error, loading, reload } = useLoad(sr.pendingApprovals)
</script>

<template>
  <PageHead title="Chờ tôi duyệt" :sub="data?.length ? `${data.length} yêu cầu đang đợi bạn` : undefined" />
  <div class="card">
    <LoadState :loading="loading" :error="error" :ready="!!data" :empty="!data?.length && 'Không có yêu cầu nào đang đợi bạn.'" @retry="reload">
      <div class="scroll">
        <table>
          <thead>
            <tr><th>Mã</th><th>Yêu cầu</th><th>Người gửi</th><th>Bước</th><th>Đã chờ</th><th>Hạn duyệt</th><th><span class="sr-only">Thao tác</span></th></tr>
          </thead>
          <tbody>
            <tr v-for="item in data" :key="item.task_id">
              <td>{{ item.request.code }}</td>
              <td>
                <b>{{ item.request.title }}</b> <span v-if="item.request.priority === 'urgent'" class="tag bad">Khẩn</span>
                <div class="small muted">{{ item.request.service_type.name }}</div>
                <span v-if="item.delegated_from" class="tag info">Duyệt thay {{ item.delegated_from.full_name }}</span>
              </td>
              <td>
                {{ item.request.requester.full_name }}
                <div class="small muted">{{ item.request.requester.unit?.name }}</div>
              </td>
              <td>{{ item.step_no }}/{{ item.total_steps }}</td>
              <td>{{ waited(item.activated_at) }}</td>
              <td>
                {{ formatDateTime(item.request.due_at) }}
                <div v-if="item.request.overdue"><span class="tag bad">Quá hạn</span></div>
              </td>
              <td>
                <RouterLink class="btn sm p" :to="{ name: 'request', params: { id: item.request.id } }" :aria-label="`Xem ${item.request.code}`">Xem</RouterLink>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </LoadState>
  </div>
</template>
