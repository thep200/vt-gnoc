<script setup lang="ts">
import { computed, ref } from 'vue'
import { refreshCounts } from '../auth/me'
import { sr } from '../api/sr'
import type { Detail } from '../api/types'
import ActionDialog from '../components/ActionDialog.vue'
import DecisionPanel from '../components/DecisionPanel.vue'
import HandlingPanel from '../components/HandlingPanel.vue'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import RequestComments from '../components/RequestComments.vue'
import RequestInfo from '../components/RequestInfo.vue'
import StatusTag from '../components/StatusTag.vue'
import StepTimeline from '../components/StepTimeline.vue'
import { useLoad } from '../components/useLoad'
import { useSubmit } from '../components/useSubmit'
import { actionInfo, formatDateTime } from '../lib/format'

const props = defineProps<{ id: string }>()
const { data: request, error, loading, reload } = useLoad(() => sr.request(props.id))
const notice = ref('')
const { busy, error: actionError, submit } = useSubmit()

const handles = computed(() => {
  const can = request.value?.can
  return !!can && (can.claim || can.assign || can.release || can.resolve)
})
// Whom the viewer stands in for on the task they can decide.
const onBehalfOf = computed(() => {
  const tasks = request.value?.steps.flatMap((step) => step.tasks) ?? []
  return tasks.find((task) => task.id === request.value?.can.approve_task_id)?.delegated_from?.full_name
})

function apply(updated: Detail, text = '') {
  request.value = updated
  notice.value = text
  refreshCounts()
}

async function onStale() {
  await reload()
  notice.value = 'Yêu cầu đã đổi trạng thái trước khi bạn quyết định. Trang đã được tải lại.'
  refreshCounts()
}

const DIALOGS = {
  cancel: {
    title: 'Huỷ yêu cầu?',
    message: 'Yêu cầu đã huỷ không mở lại được.',
    action: 'Huỷ yêu cầu',
    danger: true,
    run: () => sr.cancel(props.id),
    done: 'Đã huỷ yêu cầu.',
  },
  reopen: {
    title: 'Báo chưa đạt',
    message: 'Yêu cầu quay lại người xử lý.',
    action: 'Gửi',
    noteLabel: 'Cần làm thêm gì',
    run: (note: string) => sr.reopen(props.id, note),
    done: 'Đã chuyển lại cho người xử lý.',
  },
}
const dialog = ref<keyof typeof DIALOGS | null>(null)

function open(name: keyof typeof DIALOGS) {
  actionError.value = ''
  dialog.value = name
}
async function onDialog(note: string) {
  const current = DIALOGS[dialog.value!]
  if (await submit(async () => apply(await current.run(note), current.done))) dialog.value = null
}
const run = (action: () => Promise<Detail>, done: string) => submit(async () => apply(await action(), done))
</script>

<template>
  <PageHead :title="request?.code || 'Yêu cầu'" :sub="request?.title">
    <template v-if="request" #tag><StatusTag :status="request.status" /></template>
    <template v-if="request">
      <RouterLink v-if="request.can.edit" class="btn" :to="{ name: 'request-edit', params: { id } }">
        {{ request.status === 'returned' ? 'Sửa và gửi lại' : 'Sửa' }}
      </RouterLink>
      <button v-if="request.can.submit && request.status === 'draft'" class="btn p" type="button" :disabled="busy" @click="run(() => sr.submit(id), 'Đã gửi phê duyệt.')">
        Gửi phê duyệt
      </button>
      <template v-if="request.can.confirm">
        <button class="btn" type="button" :disabled="busy" @click="open('reopen')">Chưa đạt</button>
        <button class="btn ok" type="button" :disabled="busy" @click="run(() => sr.confirm(id), 'Đã xác nhận hoàn thành.')">Xác nhận</button>
      </template>
      <button v-if="request.can.cancel" class="btn danger" type="button" :disabled="busy" @click="open('cancel')">Huỷ yêu cầu</button>
    </template>
  </PageHead>

  <div v-if="notice" class="alert" role="status">{{ notice }}</div>
  <p v-if="actionError && !dialog" class="alert bad" role="alert">{{ actionError }}</p>

  <LoadState :loading="loading" :error="error" :ready="!!request" @retry="reload">
    <div class="grid g2">
      <div class="grid main-col">
        <RequestInfo :request="request!" />
        <section class="card">
          <h2>Lịch sử</h2>
          <p v-if="!request!.events.length" class="muted">Chưa có hoạt động.</p>
          <div v-else class="scroll">
            <table>
              <thead><tr><th>Thời gian</th><th>Người</th><th>Hành động</th><th>Ý kiến</th></tr></thead>
              <tbody>
                <tr v-for="(event, i) in request!.events" :key="i">
                  <td>{{ formatDateTime(event.at) }}</td>
                  <td>{{ event.actor || 'Hệ thống' }}</td>
                  <td>
                    <span v-if="actionInfo(event.action).tone" class="tag" :class="actionInfo(event.action).tone">{{ actionInfo(event.action).label }}</span>
                    <template v-else>{{ actionInfo(event.action).label }}</template>
                  </td>
                  <td class="pre">{{ event.comment || '—' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
        <RequestComments :request="request!" @updated="apply($event)" />
      </div>
      <div class="grid side-col">
        <DecisionPanel
          v-if="request!.can.approve_task_id"
          :key="request!.can.approve_task_id"
          :task-id="request!.can.approve_task_id"
          :on-behalf-of="onBehalfOf"
          @updated="apply"
          @stale="onStale"
        />
        <HandlingPanel v-if="handles" :key="request!.status" :request="request!" @updated="apply" />
        <section class="card">
          <h2>Tiến trình <span v-if="request!.round > 1" class="tag">Vòng {{ request!.round }}</span></h2>
          <StepTimeline :steps="request!.steps" />
        </section>
      </div>
    </div>
  </LoadState>

  <ActionDialog v-if="dialog" v-bind="DIALOGS[dialog]" :busy="busy" :error="actionError" @confirm="onDialog" @close="dialog = null" />
</template>
