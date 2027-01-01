<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { sr } from '../api/sr'
import type { Status } from '../api/types'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import PagerBar from '../components/PagerBar.vue'
import StatusTag from '../components/StatusTag.vue'
import TabBar from '../components/TabBar.vue'
import { useLoad } from '../components/useLoad'
import { formatDate } from '../lib/format'

const LIMIT = 20
const FILTERS = {
  all: { label: 'Tất cả', status: [] },
  waiting: { label: 'Đang chờ', status: ['pending_approval', 'approved', 'in_progress'] },
  todo: { label: 'Cần tôi làm', status: ['returned', 'resolved'] },
  draft: { label: 'Nháp', status: ['draft'] },
  done: { label: 'Đã xong', status: ['closed', 'rejected', 'cancelled'] },
} satisfies Record<string, { label: string; status: Status[] }>
type Key = keyof typeof FILTERS

const route = useRoute()
const router = useRouter()
// Kept in the URL so that coming back from a request restores the list.
const tab = computed<Key>({
  get: () => (String(route.query.tab) in FILTERS ? (route.query.tab as Key) : 'all'),
  set: (key) => router.replace({ query: key === 'all' ? {} : { tab: key } }),
})
const offset = ref(0)
const { data, error, loading, reload } = useLoad(() => sr.requests('mine', FILTERS[tab.value].status, LIMIT, offset.value))
const tabs = computed(() =>
  (Object.keys(FILTERS) as Key[]).map((key) => ({
    key,
    label: FILTERS[key].label,
    count: key === tab.value && !loading.value ? data.value?.total : undefined,
  })),
)

watch(tab, () => {
  offset.value = 0
  reload()
})
function move(to: number) {
  offset.value = to
  reload()
}
</script>

<template>
  <PageHead title="Yêu cầu của tôi" sub="Theo dõi trạng thái và bước đang chờ">
    <RouterLink class="btn p" to="/catalog">+ Tạo yêu cầu</RouterLink>
  </PageHead>
  <div class="card">
    <TabBar v-model="tab" :tabs="tabs" />
    <LoadState
      :loading="loading"
      :error="error"
      :ready="!!data"
      :empty="!data?.items.length && (tab === 'all' ? 'Bạn chưa có yêu cầu nào.' : 'Không có yêu cầu nào ở mục này.')"
      @retry="reload"
    >
      <div class="scroll">
        <table>
          <thead>
            <tr><th>Mã</th><th>Tiêu đề</th><th>Trạng thái</th><th>Đang ở</th><th>Ngày gửi</th></tr>
          </thead>
          <tbody>
            <tr v-for="item in data!.items" :key="item.id">
              <td>
                <RouterLink :to="{ name: 'request', params: { id: item.id } }"><u>{{ item.code || 'Xem' }}</u></RouterLink>
              </td>
              <td>{{ item.title }}<div class="small muted">{{ item.service_type.name }}</div></td>
              <td><StatusTag :status="item.status" /> <span v-if="item.overdue" class="tag bad">Quá hạn</span></td>
              <td>{{ item.waiting_on || '—' }}</td>
              <td>{{ formatDate(item.submitted_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <PagerBar :total="data!.total" :limit="LIMIT" :offset="offset" @move="move" />
    </LoadState>
  </div>
</template>
