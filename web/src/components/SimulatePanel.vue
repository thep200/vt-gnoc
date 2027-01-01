<script setup lang="ts">
import { ref } from 'vue'
import { sr } from '../api/sr'
import type { Field, FormData, StepPreview } from '../api/types'
import { toFormData } from '../lib/form'
import ApproverPreview from './ApproverPreview.vue'
import DynamicFields from './DynamicFields.vue'
import SearchPicker, { personOption, type PickerOption } from './SearchPicker.vue'
import { useSubmit } from './useSubmit'

const props = defineProps<{ serviceTypeId: string; fields: Field[] }>()
const person = ref<PickerOption | null>(null)
const values = ref<FormData>({})
const result = ref<StepPreview[] | null>(null)
const { busy, error, submit } = useSubmit()

const findPeople = async (q: string) => (await sr.employees(q)).map(personOption)
const run = () =>
  submit(async () => {
    result.value = null
    result.value = await sr.simulate(props.serviceTypeId, person.value!.id, toFormData(props.fields, values.value))
  })
</script>

<template>
  <form class="card" @submit.prevent="run">
    <h2>Chạy thử với 1 nhân viên</h2>
    <p class="small muted">Dùng luồng đã phát hành, không tính thay đổi đang soạn.</p>
    <div class="f">
      <label for="sim-person">Người gửi</label>
      <SearchPicker id="sim-person" label="Người gửi" placeholder="Tìm nhân viên" :selected="person?.label ?? ''" :search="findPeople" @pick="person = $event" />
    </div>
    <DynamicFields v-model="values" :fields="fields" />
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <button class="btn" type="submit" :disabled="busy || !person">Chạy thử</button>
    <div v-if="result" style="margin-top: 14px" aria-live="polite"><ApproverPreview :steps="result" /></div>
  </form>
</template>
