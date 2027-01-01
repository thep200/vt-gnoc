<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { sr } from '../api/sr'
import type { Scope, Summary } from '../api/types'
import { managesServices, profile, refreshCounts } from '../auth/me'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import PagerBar from '../components/PagerBar.vue'
import StatusTag from '../components/StatusTag.vue'
import TabBar from '../components/TabBar.vue'
import { useLoad } from '../components/useLoad'
import { useSubmit } from '../components/useSubmit'
import { formatDateTime } from '../lib/format'

const LIMIT = 20
const SCOPES = { queue_unclaimed: 'Chưa nhận', queue_mine: 'Của tôi', queue_all: 'Cả phòng', queue_done: 'Đã xong' }
type Key = keyof typeof SCOPES & Scope

const route = useRoute()
const router = useRouter()
const scope = computed<Key>({
  get: () => (String(route.query.scope) in SCOPES ? (route.query.scope as Key) : 'queue_unclaimed'),
  set: (key) => router.replace({ query: { scope: key } }),
})
const offset = ref(0)
const { data, error, loading, reload } = useLoad(() => sr.requests(scope.value, [], LIMIT, offset.value))
const tabs = computed(() =>
  (Object.keys(SCOPES) as Key[]).map((key) => ({
    key,
    label: SCOPES[key],
    count: key === scope.value && !loading.value ? data.value?.total : undefined,
  })),
)
watch(scope, () => {
  offset.value = 0
  reload()
})
function move(to: number) {
  offset.value = to
  reload()
}

const { busy, error: claimError, submit } = useSubmit()
async function claim(item: Summary) {
  const ok = await submit(() => sr.claim(item.id))
  if (ok) return router.push({ name: 'request', params: { id: item.id } })
  // Most often someone else took it first: show the current queue.
  reload()
  refreshCounts()
}
</script>

<template>
  <PageHead :title="profile.me?.unit ? `Hàng đợi · ${profile.me.unit.name}` : 'Hàng đợi đơn vị'" sub="Yêu cầu đã duyệt xong, chờ xử lý" />
  <p v-if="claimError" class="alert bad" role="alert">{{ claimError }}</p>
  <div class="card">
    <TabBar v-model="scope" :tabs="tabs" />
    <LoadState :loading="loading" :error="error" :ready="!!data" :empty="!data?.items.length && 'Không có yêu cầu nào ở mục này.'" @retry="reload">
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>Mã</th><th>Yêu cầu</th><th>Người gửi</th><th>Ưu tiên</th>
              <th v-if="scope !== 'queue_unclaimed'">Trạng thái</th>
              <th v-if="scope !== 'queue_unclaimed'">Người xử lý</th>
              <th>Duyệt xong</th><th><span class="sr-only">Thao tác</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in data!.items" :key="item.id">
              <td><RouterLink :to="{ name: 'request', params: { id: item.id } }"><u>{{ item.code }}</u></RouterLink></td>
              <td>{{ item.title }}<div class="small muted">{{ item.service_type.name }}</div></td>
              <td>{{ item.requester.full_name }}</td>
              <td><span class="tag" :class="{ bad: item.priority === 'urgent' }">{{ item.priority === 'urgent' ? 'Khẩn' : 'Bình thường' }}</span></td>
              <td v-if="scope !== 'queue_unclaimed'"><StatusTag :status="item.status" /></td>
              <td v-if="scope !== 'queue_unclaimed'">{{ item.handler?.full_name ?? '—' }}</td>
              <td>{{ formatDateTime(item.approved_at) }}</td>
              <td>
                <div v-if="scope === 'queue_unclaimed'" class="row nowrap">
                  <button class="btn sm p" type="button" :disabled="busy" :aria-label="`Nhận ${item.code}`" @click="claim(item)">Nhận</button>
                  <RouterLink v-if="managesServices" class="btn sm" :to="{ name: 'request', params: { id: item.id } }" :aria-label="`Phân công ${item.code}`">Phân công</RouterLink>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <PagerBar :total="data!.total" :limit="LIMIT" :offset="offset" @move="move" />
    </LoadState>
  </div>
</template>
