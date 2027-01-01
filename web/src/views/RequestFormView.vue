<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { sr } from '../api/sr'
import type { Field, Priority, RequestInput, StepPreview } from '../api/types'
import ApproverPreview from '../components/ApproverPreview.vue'
import DynamicFields from '../components/DynamicFields.vue'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import { useLoad } from '../components/useLoad'
import { useSubmit } from '../components/useSubmit'
import { useUnsavedGuard } from '../components/useUnsavedGuard'
import { fieldErrors, toFormData } from '../lib/form'
import { errorText } from '../lib/format'

// `typeId` starts a new request, `id` edits a draft or a returned one.
const props = defineProps<{ typeId?: string; id?: string }>()
const router = useRouter()

const form = reactive({ title: '', reason: '', priority: 'normal' as Priority, values: {} as Record<string, unknown> })
const errors = ref<Record<string, string>>({})
const formElement = ref<HTMLFormElement>()
// Set once the request exists, so that a second save updates it instead of creating another.
const requestId = ref(props.id)
let saved = JSON.stringify(form)

const { data, error, loading, reload } = useLoad(async () => {
  if (!props.id) {
    const type = await sr.serviceType(props.typeId!)
    return { typeId: type.id, name: type.name, unit: type.owner_unit.name, fields: type.form.fields, returned: false, editable: true }
  }
  const request = await sr.request(props.id)
  const type = await sr.serviceType(request.service_type.id)
  Object.assign(form, { title: request.title, reason: request.reason, priority: request.priority, values: { ...request.form_data } })
  saved = JSON.stringify(form)
  return {
    typeId: type.id,
    name: type.name,
    unit: type.owner_unit.name,
    fields: request.fields as Field[],
    returned: request.status === 'returned',
    editable: request.can.edit,
  }
})

const dirty = () => JSON.stringify(form) !== saved
useUnsavedGuard(dirty)

const payload = computed<RequestInput>(() => ({
  title: form.title.trim(),
  reason: form.reason.trim(),
  priority: form.priority,
  form_data: toFormData(data.value?.fields ?? [], form.values),
}))

// ---------- approver preview ----------
const preview = ref<StepPreview[] | null>(null)
const previewError = ref('')
let timer: ReturnType<typeof setTimeout> | undefined
let latest = 0

async function loadPreview() {
  if (!data.value) return
  const call = ++latest
  try {
    const steps = await sr.previewApprovers(data.value.typeId, payload.value.form_data)
    if (call !== latest) return
    preview.value = steps
    previewError.value = ''
  } catch (e) {
    if (call === latest) previewError.value = errorText(e)
  }
}
watch(
  () => data.value && JSON.stringify(payload.value.form_data),
  (value) => {
    clearTimeout(timer)
    if (value) timer = setTimeout(loadPreview, preview.value ? 400 : 0)
  },
)
onBeforeUnmount(() => clearTimeout(timer))

// ---------- save and submit ----------
const { busy, error: saveError, submit } = useSubmit()

function problems(forSubmit: boolean): Record<string, string> {
  const found: Record<string, string> = forSubmit ? fieldErrors(data.value!.fields, form.values) : {}
  if (!form.title.trim()) found.$title = 'Trường này là bắt buộc.'
  if (forSubmit && !form.reason.trim()) found.$reason = 'Trường này là bắt buộc.'
  return found
}

// Once shown, an error goes away as soon as its field is fixed.
watch(form, () => {
  if (!Object.keys(errors.value).length) return
  const found = problems(true)
  errors.value = Object.fromEntries(Object.keys(errors.value).filter((key) => key in found).map((key) => [key, found[key]!]))
})

async function check(forSubmit: boolean): Promise<boolean> {
  errors.value = problems(forSubmit)
  if (!Object.keys(errors.value).length) return true
  await nextTick()
  formElement.value?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
  return false
}

async function save(): Promise<string> {
  const snapshot = JSON.stringify(form)
  const request = requestId.value
    ? await sr.update(requestId.value, payload.value)
    : await sr.create(data.value!.typeId, payload.value)
  requestId.value = request.id
  saved = snapshot
  return request.id
}

async function saveDraft() {
  if (!(await check(false))) return
  await submit(async () => {
    const id = await save()
    await router.push({ name: 'request', params: { id } })
  })
}

async function send() {
  if (!(await check(true))) return
  let stored = false
  const ok = await submit(async () => {
    const id = await save()
    stored = true
    await sr.submit(id)
    await router.push({ name: 'request', params: { id } })
  })
  if (!ok && stored) saveError.value = `Đã lưu nháp nhưng chưa gửi được. ${saveError.value}`
}
</script>

<template>
  <PageHead :title="data?.name ?? 'Yêu cầu'" :sub="data?.unit" />
  <LoadState :loading="loading" :error="error" :ready="!!data" :empty="!data?.editable && 'Yêu cầu này không còn sửa được.'" @retry="reload">
    <div class="grid g2">
      <form ref="formElement" class="card" novalidate @submit.prevent="send">
        <div v-if="data!.returned" class="alert warn">Yêu cầu bị trả lại. Sửa rồi gửi lại, luồng duyệt chạy từ bước đầu.</div>
        <div class="f">
          <label for="title">Tiêu đề <em>*</em></label>
          <input id="title" v-model="form.title" :aria-invalid="!!errors.$title" aria-describedby="title-error" />
          <div id="title-error" class="field-error">{{ errors.$title }}</div>
        </div>
        <DynamicFields v-model="form.values" :fields="data!.fields" :errors="errors" />
        <div class="f">
          <label for="priority">Mức ưu tiên</label>
          <select id="priority" v-model="form.priority">
            <option value="normal">Bình thường</option>
            <option value="urgent">Khẩn</option>
          </select>
        </div>
        <div class="f">
          <label for="reason">Lý do <em>*</em></label>
          <textarea id="reason" v-model="form.reason" :aria-invalid="!!errors.$reason" aria-describedby="reason-error" />
          <div id="reason-error" class="field-error">{{ errors.$reason }}</div>
        </div>
        <p v-if="saveError" class="error" role="alert">{{ saveError }}</p>
        <div class="row between">
          <button class="btn" type="button" :disabled="busy" @click="saveDraft">{{ data!.returned ? 'Lưu' : 'Lưu nháp' }}</button>
          <button class="btn p" type="submit" :disabled="busy">{{ data!.returned ? 'Gửi lại' : 'Gửi phê duyệt' }}</button>
        </div>
      </form>
      <aside class="card" style="align-self: start" aria-live="polite">
        <h2>Ai sẽ duyệt</h2>
        <p v-if="previewError" class="small muted">
          Chưa xem trước được: {{ previewError }} <button class="linklike" type="button" @click="loadPreview">Thử lại</button>
        </p>
        <p v-else-if="!preview" class="muted">Đang tải…</p>
        <ApproverPreview v-else :steps="preview" />
        <p class="small muted">Tự cập nhật khi đổi dữ liệu form. Người duyệt chốt lúc đến từng bước.</p>
      </aside>
    </div>
  </LoadState>
</template>
