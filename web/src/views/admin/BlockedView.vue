<script setup lang="ts">
import { reactive, ref } from 'vue'
import { sr } from '../../api/sr'
import type { BlockedRequest } from '../../api/types'
import { refreshCounts } from '../../auth/me'
import LoadState from '../../components/LoadState.vue'
import PageHead from '../../components/PageHead.vue'
import SearchPicker, { personOption, type PickerOption } from '../../components/SearchPicker.vue'
import { useLoad } from '../../components/useLoad'
import { useSubmit } from '../../components/useSubmit'

const { data, error, loading, reload } = useLoad(sr.blocked)
const chosen = reactive<Record<string, PickerOption | null>>({})
const notice = ref('')
const { busy, error: saveError, submit } = useSubmit()
const findPeople = async (q: string) => (await sr.employees(q)).map(personOption)

async function reassign(item: BlockedRequest) {
  const person = chosen[item.request.id]!
  notice.value = ''
  if (await submit(() => sr.reassign(item.request.id, person.id))) notice.value = `Đã chuyển ${item.request.code} cho ${person.label}.`
  reload()
  refreshCounts()
}
</script>

<template>
  <PageHead title="Yêu cầu bị kẹt" sub="Không tìm được người duyệt, hoặc người duyệt đã nghỉ việc" />
  <div v-if="notice" class="alert" role="status">{{ notice }}</div>
  <p v-if="saveError" class="alert bad" role="alert">{{ saveError }}</p>
  <LoadState :loading="loading" :error="error" :ready="!!data" :empty="!data?.length && 'Không có yêu cầu nào bị kẹt.'" @retry="reload">
    <div class="grid">
      <section v-for="item in data" :key="item.request.id" class="card grid g2">
        <div>
          <h3><RouterLink :to="{ name: 'request', params: { id: item.request.id } }"><u>{{ item.request.code }}</u></RouterLink> · {{ item.request.title }}</h3>
          <div class="small muted">{{ item.request.requester.full_name }} gửi · kẹt ở bước {{ item.step_no }}</div>
          <div>{{ item.reason }}</div>
        </div>
        <div class="row">
          <div style="flex: 1; min-width: 160px">
            <SearchPicker :label="`Người duyệt cho ${item.request.code}`" placeholder="Chọn người duyệt" :selected="chosen[item.request.id]?.label ?? ''" :search="findPeople" @pick="chosen[item.request.id] = $event" />
          </div>
          <button class="btn p" type="button" :disabled="busy || !chosen[item.request.id]" @click="reassign(item)">Chuyển</button>
        </div>
      </section>
    </div>
  </LoadState>
</template>
