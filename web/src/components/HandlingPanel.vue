<script setup lang="ts">
import { ref } from 'vue'
import { sr } from '../api/sr'
import type { Detail } from '../api/types'
import SearchPicker, { personOption, type PickerOption } from './SearchPicker.vue'
import { useSubmit } from './useSubmit'

const props = defineProps<{ request: Detail }>()
const emit = defineEmits<{ updated: [request: Detail, notice: string] }>()

const note = ref('')
const handler = ref<PickerOption | null>(null)
const { busy, error, submit } = useSubmit()

const run = (action: () => Promise<Detail>, notice: string) => submit(async () => emit('updated', await action(), notice))
let ownerUnit = ''
async function findHandlers(q: string) {
  ownerUnit ||= (await sr.serviceType(props.request.service_type.id)).owner_unit.id
  return (await sr.employees(q, ownerUnit)).map(personOption)
}

function resolve() {
  if (!note.value.trim()) {
    error.value = 'Cần nhập kết quả bàn giao.'
    return
  }
  run(() => sr.resolve(props.request.id, note.value.trim()), 'Đã báo hoàn thành. Chờ người gửi xác nhận.')
}
function assign() {
  if (handler.value) run(() => sr.assign(props.request.id, handler.value!.id), `Đã phân công cho ${handler.value.label}.`)
}
</script>

<template>
  <section class="card">
    <h2>Xử lý</h2>
    <p v-if="request.handler" class="small muted">Người xử lý: {{ request.handler.full_name }}</p>
    <div v-if="request.can.claim" class="f">
      <button class="btn p" type="button" :disabled="busy" @click="run(() => sr.claim(request.id), 'Đã nhận xử lý.')">Nhận xử lý</button>
    </div>
    <template v-if="request.can.resolve">
      <div class="f">
        <label for="resolution">Kết quả bàn giao <em>*</em></label>
        <textarea id="resolution" v-model="note" placeholder="vd: danh sách IP, cách truy cập" />
      </div>
      <p class="small muted">Ghi chú tiến độ: dùng ô Trao đổi, người gửi cũng thấy.</p>
    </template>
    <div class="row f">
      <button v-if="request.can.resolve" class="btn p" type="button" :disabled="busy" @click="resolve">Hoàn thành</button>
      <button
        v-if="request.can.release"
        class="btn"
        type="button"
        :disabled="busy"
        @click="run(() => sr.release(request.id), 'Đã trả yêu cầu về hàng đợi.')"
      >
        Trả về hàng đợi
      </button>
    </div>
    <template v-if="request.can.assign">
      <label for="handler">Phân công cho</label>
      <div class="row">
        <div style="flex: 1; min-width: 160px">
          <SearchPicker id="handler" label="Phân công cho" placeholder="Tìm nhân viên" :selected="handler?.label ?? ''" :search="findHandlers" @pick="handler = $event" />
        </div>
        <button class="btn" type="button" :disabled="busy || !handler" @click="assign">Phân công</button>
      </div>
    </template>
    <p v-if="error" class="error" role="alert" style="margin-top: 10px">{{ error }}</p>
  </section>
</template>
