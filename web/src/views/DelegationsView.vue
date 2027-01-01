<script setup lang="ts">
import { computed, ref } from 'vue'
import { sr } from '../api/sr'
import type { Delegation } from '../api/types'
import { profile } from '../auth/me'
import ActionDialog from '../components/ActionDialog.vue'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import SearchPicker, { personOption, type PickerOption } from '../components/SearchPicker.vue'
import { useLoad } from '../components/useLoad'
import { useSubmit } from '../components/useSubmit'
import { DELEGATION, formatDateTime } from '../lib/format'

const { data, error, loading, reload } = useLoad(sr.delegations)
const notice = ref('')
const { busy, error: saveError, submit } = useSubmit()

const person = ref<PickerOption | null>(null)
const startsAt = ref('')
const endsAt = ref('')
const reason = ref('')
// Nobody delegates to themselves, so the search leaves the user out.
const findPeople = async (q: string) =>
  (await sr.employees(q)).filter((p) => p.user_id !== profile.me?.user_id).map(personOption)

async function create() {
  notice.value = ''
  if (!person.value || !endsAt.value) {
    saveError.value = 'Cần chọn người được uỷ quyền và thời điểm kết thúc.'
    return
  }
  const { id, label } = person.value
  // The inputs hold local time; the server gets an instant.
  const input = {
    delegate_id: id,
    starts_at: startsAt.value ? new Date(startsAt.value).toISOString() : null,
    ends_at: new Date(endsAt.value).toISOString(),
    reason: reason.value.trim(),
  }
  if (!(await submit(() => sr.delegate(input)))) return
  notice.value = `Đã uỷ quyền cho ${label}.`
  person.value = null
  startsAt.value = endsAt.value = reason.value = ''
  reload()
}

const revoking = ref<Delegation | null>(null)
const revokeAction = useSubmit()
const { busy: revokeBusy, error: revokeError } = revokeAction
const revokeMessage = computed(
  () => `Yêu cầu mới sẽ lại đến bạn. Yêu cầu đã giao cho ${revoking.value?.delegate.full_name} vẫn do người đó duyệt.`,
)
function askRevoke(item: Delegation) {
  revokeError.value = ''
  revoking.value = item
}
async function revoke() {
  const item = revoking.value!
  if (!(await revokeAction.submit(() => sr.revokeDelegation(item.id)))) return
  notice.value = `Đã thu hồi uỷ quyền cho ${item.delegate.full_name}.`
  revoking.value = null
  reload()
}
</script>

<template>
  <PageHead title="Uỷ quyền khi vắng" sub="Trong thời gian uỷ quyền, yêu cầu mới cần bạn duyệt sẽ đến người bạn chọn" />
  <div v-if="notice" class="alert" role="status">{{ notice }}</div>
  <div class="grid">
    <form class="card" @submit.prevent="create">
      <h2>Tạo uỷ quyền</h2>
      <div class="cols">
        <div class="f">
          <label for="delegate">Người được uỷ quyền <em>*</em></label>
          <SearchPicker id="delegate" label="Người được uỷ quyền" placeholder="Tìm nhân viên" :selected="person?.label ?? ''" :search="findPeople" @pick="person = $event" />
        </div>
        <div class="f">
          <label for="reason">Lý do</label>
          <input id="reason" v-model="reason" maxlength="500" placeholder="Ví dụ: nghỉ phép" />
        </div>
        <div class="f">
          <label for="starts">Từ lúc (để trống là ngay bây giờ)</label>
          <input id="starts" v-model="startsAt" type="datetime-local" />
        </div>
        <div class="f">
          <label for="ends">Đến lúc <em>*</em></label>
          <input id="ends" v-model="endsAt" type="datetime-local" />
        </div>
      </div>
      <p v-if="saveError" class="error" role="alert">{{ saveError }}</p>
      <button class="btn p" type="submit" :disabled="busy">Uỷ quyền</button>
      <p class="small muted">
        Yêu cầu đang chờ bạn từ trước vẫn do bạn duyệt. Yêu cầu do chính người được uỷ quyền gửi cũng vẫn đến bạn.
      </p>
    </form>

    <LoadState :loading="loading" :error="error" :ready="!!data" @retry="reload">
      <div class="grid">
        <section class="card">
          <h2>Tôi uỷ quyền</h2>
          <p v-if="!data!.given.length" class="muted">Bạn chưa uỷ quyền cho ai.</p>
          <div v-else class="scroll">
            <table>
              <thead><tr><th>Người được uỷ quyền</th><th>Từ</th><th>Đến</th><th>Lý do</th><th>Trạng thái</th><th><span class="sr-only">Thao tác</span></th></tr></thead>
              <tbody>
                <tr v-for="item in data!.given" :key="item.id">
                  <td>{{ item.delegate.full_name }}<div class="small muted">{{ item.delegate.unit?.name }}</div></td>
                  <td>{{ formatDateTime(item.starts_at) }}</td>
                  <td>{{ formatDateTime(item.ends_at) }}</td>
                  <td class="pre">{{ item.reason || '—' }}</td>
                  <td><span class="tag" :class="DELEGATION[item.status].tone">{{ DELEGATION[item.status].label }}</span></td>
                  <td>
                    <button v-if="item.status === 'active' || item.status === 'upcoming'" class="btn sm danger" type="button" :aria-label="`Thu hồi uỷ quyền cho ${item.delegate.full_name}`" @click="askRevoke(item)">Thu hồi</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
        <section v-if="data!.received.length" class="card">
          <h2>Uỷ quyền cho tôi</h2>
          <div class="scroll">
            <table>
              <thead><tr><th>Duyệt thay</th><th>Từ</th><th>Đến</th><th>Lý do</th><th>Trạng thái</th></tr></thead>
              <tbody>
                <tr v-for="item in data!.received" :key="item.id">
                  <td>{{ item.delegator.full_name }}<div class="small muted">{{ item.delegator.unit?.name }}</div></td>
                  <td>{{ formatDateTime(item.starts_at) }}</td>
                  <td>{{ formatDateTime(item.ends_at) }}</td>
                  <td class="pre">{{ item.reason || '—' }}</td>
                  <td><span class="tag" :class="DELEGATION[item.status].tone">{{ DELEGATION[item.status].label }}</span></td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </LoadState>
  </div>

  <ActionDialog v-if="revoking" title="Thu hồi uỷ quyền?" :message="revokeMessage" action="Thu hồi" danger :busy="revokeBusy" :error="revokeError" @confirm="revoke" @close="revoking = null" />
</template>
