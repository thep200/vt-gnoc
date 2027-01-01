<script setup lang="ts">
import { computed, ref } from 'vue'
import { sr } from '../../api/sr'
import type { Field, FieldType, FormData } from '../../api/types'
import DynamicFields from '../../components/DynamicFields.vue'
import LoadState from '../../components/LoadState.vue'
import PageHead from '../../components/PageHead.vue'
import { useLoad } from '../../components/useLoad'
import { useSubmit } from '../../components/useSubmit'
import { useUnsavedGuard } from '../../components/useUnsavedGuard'
import { FIELD_TYPES, formProblem, slugKey } from '../../lib/form'

const props = defineProps<{ id: string }>()

/** `key` stays empty until publication for new fields; published keys never change. */
interface Row {
  rowId: number
  key: string
  label: string
  type: FieldType
  required: boolean
  options: string
}
let nextRow = 0
const rows = ref<Row[]>([])
let saved = '[]'

const toRow = (field: Field): Row => ({ ...field, rowId: nextRow++, options: (field.options ?? []).join('\n') })
const splitOptions = (text: string) => [...new Set(text.split('\n').map((line) => line.trim()).filter(Boolean))]

function fill(fields: Field[]) {
  rows.value = fields.map(toRow)
  saved = JSON.stringify(rows.value)
}

const { data, error, loading, reload } = useLoad(async () => {
  const type = await sr.serviceType(props.id)
  fill(type.form.fields)
  return type
})
useUnsavedGuard(() => JSON.stringify(rows.value) !== saved)

const fields = computed<Field[]>(() => {
  const taken = rows.value.map((row) => row.key).filter(Boolean)
  return rows.value.map(({ key, label, type, required, options }) => {
    const field: Field = { key: key || slugKey(label, taken), label: label.trim(), type, required }
    if (!key) taken.push(field.key)
    if (type === 'select') field.options = splitOptions(options)
    return field
  })
})

function add() {
  rows.value.push({ rowId: nextRow++, key: '', label: '', type: 'text', required: false, options: '' })
}
function move(index: number, by: number) {
  const [row] = rows.value.splice(index, 1)
  rows.value.splice(index + by, 0, row!)
}

const trying = ref(false)
const sample = ref<FormData>({})
const notice = ref('')
const { busy, error: saveError, submit } = useSubmit()

async function publish() {
  notice.value = ''
  saveError.value = formProblem(fields.value)
  if (saveError.value) return
  await submit(async () => {
    const type = await sr.publishForm(props.id, fields.value)
    data.value = type
    fill(type.form.fields)
    notice.value = `Đã phát hành v${type.form.version_no}. Yêu cầu đang chạy giữ phiên bản cũ.`
  })
}
</script>

<template>
  <PageHead :title="`Form · ${data?.name ?? ''}`" :sub="data ? `v${data.form.version_no} đang dùng` : undefined">
    <template v-if="data">
      <button class="btn" type="button" :aria-pressed="trying" @click="trying = !trying">{{ trying ? 'Đóng xem thử' : 'Xem thử' }}</button>
      <button class="btn p" type="button" :disabled="busy" @click="publish">Phát hành v{{ data.form.version_no + 1 }}</button>
    </template>
  </PageHead>
  <div v-if="notice" class="alert" role="status">{{ notice }}</div>
  <p v-if="saveError" class="alert bad" role="alert">{{ saveError }}</p>
  <LoadState :loading="loading" :error="error" :ready="!!data" @retry="reload">
    <div class="card">
      <h2>Trường dữ liệu</h2>
      <p class="small muted">Tiêu đề, mức ưu tiên và lý do luôn có sẵn.</p>
      <p v-if="!rows.length" class="empty">Form chưa có trường riêng.</p>
      <div v-for="(row, i) in rows" :key="row.rowId" class="fieldrow">
        <div class="row nowrap">
          <button class="btn sm" type="button" :disabled="i === 0" :aria-label="`Đưa trường ${i + 1} lên`" @click="move(i, -1)">↑</button>
          <button class="btn sm" type="button" :disabled="i === rows.length - 1" :aria-label="`Đưa trường ${i + 1} xuống`" @click="move(i, 1)">↓</button>
        </div>
        <input v-model="row.label" :aria-label="`Tên trường ${i + 1}`" placeholder="Tên trường" />
        <select v-model="row.type" :aria-label="`Kiểu trường ${i + 1}`">
          <option v-for="(label, type) in FIELD_TYPES" :key="type" :value="type">{{ label }}</option>
        </select>
        <label class="check"><input v-model="row.required" type="checkbox" /> Bắt buộc</label>
        <button class="btn sm danger" type="button" :aria-label="`Xoá trường ${i + 1}`" @click="rows.splice(i, 1)">Xoá</button>
        <textarea v-if="row.type === 'select'" v-model="row.options" class="options" :aria-label="`Lựa chọn của trường ${i + 1}`" placeholder="Mỗi dòng một lựa chọn" />
      </div>
      <button class="btn" type="button" @click="add">+ Thêm trường</button>
    </div>
    <div v-if="trying" class="card" style="margin-top: 14px">
      <h2>Xem thử</h2>
      <DynamicFields v-model="sample" :fields="fields" />
    </div>
  </LoadState>
</template>
