<script setup lang="ts">
import { computed, ref } from 'vue'
import { sr } from '../../api/sr'
import type { OrgUnit, Person, Ref, Workflow, WorkflowStep } from '../../api/types'
import ActionDialog from '../../components/ActionDialog.vue'
import ConditionEditor from '../../components/ConditionEditor.vue'
import LoadState from '../../components/LoadState.vue'
import PageHead from '../../components/PageHead.vue'
import RuleEditor from '../../components/RuleEditor.vue'
import SearchPicker, { personOption, type PickerOption } from '../../components/SearchPicker.vue'
import SimulatePanel from '../../components/SimulatePanel.vue'
import TabBar from '../../components/TabBar.vue'
import { useLoad } from '../../components/useLoad'
import { useSubmit } from '../../components/useSubmit'
import { useUnsavedGuard } from '../../components/useUnsavedGuard'
import { unitSearch } from '../../lib/units'
import { MAX_SLA_HOURS, newRule, newStep, workflowProblem } from '../../lib/workflow'

const props = defineProps<{ id: string }>()

interface Draft {
  scope: Ref | null
  version: number
  steps: (WorkflowStep & { rowId: number })[]
  saved: string
}
const DEFAULT = ''
let nextRow = 0
const drafts = ref<Record<string, Draft>>({})
const tab = ref(DEFAULT)
const fallback = ref<Person | null>(null)

const clean = (steps: Draft['steps']): WorkflowStep[] =>
  steps.map(({ name, mode, condition, rules, sla_hours }) => ({
    name: name.trim(),
    mode,
    condition,
    rules: rules.map(({ user_name: _, ...rule }) => rule),
    sla_hours,
  }))

function toDraft(workflow: Workflow): Draft {
  const steps = workflow.steps.map((step) => ({ ...structuredClone(step), rowId: nextRow++ }))
  return { scope: workflow.scope_unit, version: workflow.version_no, steps, saved: JSON.stringify(clean(steps)) }
}

const { data, error, loading, reload } = useLoad(async () => {
  const [type, config, units, roles] = await Promise.all([
    sr.serviceType(props.id),
    sr.workflows(props.id),
    sr.orgUnits(),
    // Only the ROLE rule needs this list, so its failure must not block the editor.
    sr.roles().catch((): Ref[] => []),
  ])
  drafts.value = { [DEFAULT]: { scope: null, version: 0, steps: [], saved: '[]' } }
  for (const workflow of config.workflows) drafts.value[workflow.scope_unit?.id ?? DEFAULT] = toDraft(workflow)
  fallback.value = config.fallback
  return { type, units: units as OrgUnit[], roles }
})

const draft = computed(() => drafts.value[tab.value])
const isDirty = (d: Draft) => JSON.stringify(clean(d.steps)) !== d.saved
useUnsavedGuard(() => Object.values(drafts.value).some(isDirty))

const tabs = computed(() =>
  Object.entries(drafts.value).map(([key, d]) => ({
    key,
    label: (d.scope ? `Ghi đè: ${d.scope.name}` : 'Mặc định') + (isDirty(d) ? ' •' : ''),
  })),
)

const addingScope = ref(false)
function addScope(option: PickerOption | null) {
  if (!option) return
  addingScope.value = false
  // A new override starts as a copy of the default flow.
  drafts.value[option.id] ??= {
    scope: { id: option.id, name: option.label },
    version: 0,
    steps: (JSON.parse(JSON.stringify(drafts.value[DEFAULT]!.steps)) as Draft['steps']).map((step) => ({ ...step, rowId: nextRow++ })),
    saved: '',
  }
  tab.value = option.id
}

function moveStep(index: number, by: number) {
  const steps = draft.value!.steps
  const [step] = steps.splice(index, 1)
  steps.splice(index + by, 0, step!)
}

function setDeadline(step: WorkflowStep, event: Event) {
  const text = (event.target as HTMLInputElement).value
  step.sla_hours = text === '' ? null : Number(text)
}

const notice = ref('')
const simulating = ref(false)
const { busy, error: saveError, submit } = useSubmit()

async function publish() {
  const key = tab.value
  const steps = clean(draft.value!.steps)
  notice.value = ''
  saveError.value = workflowProblem(steps)
  if (saveError.value) return
  await submit(async () => {
    const published = await sr.publishWorkflow(props.id, key || null, steps)
    const current = drafts.value[key]!
    current.version = published.version_no
    current.saved = JSON.stringify(steps)
    notice.value = `Đã phát hành phiên bản ${published.version_no}. Yêu cầu đang chạy giữ luồng cũ.`
  })
}

const removing = ref(false)
async function removeOverride() {
  const key = tab.value
  const { scope, version } = drafts.value[key]!
  // An override that was never published only exists on this screen.
  if (version && !(await submit(() => sr.removeOverride(props.id, key)))) return
  removing.value = false
  tab.value = DEFAULT
  delete drafts.value[key]
  notice.value = `Đã xoá luồng riêng của ${scope!.name}. Đơn vị này dùng lại luồng mặc định.`
}

const fallbackSave = useSubmit()
const findPeople = async (q: string) => (await sr.employees(q)).map(personOption)
const setFallback = (option: PickerOption | null) =>
  fallbackSave.submit(async () => {
    await sr.updateServiceType(props.id, { fallback_user_id: option?.id ?? null })
    fallback.value = option && { user_id: option.id, username: '', full_name: option.label, title: '', unit: null }
  })
</script>

<template>
  <PageHead :title="`Luồng duyệt · ${data?.type.name ?? ''}`" :sub="draft ? (draft.version ? `Phiên bản ${draft.version}` : 'Chưa phát hành') : undefined">
    <template v-if="data">
      <button class="btn" type="button" :aria-pressed="simulating" @click="simulating = !simulating">Chạy thử với 1 nhân viên</button>
      <button class="btn p" type="button" :disabled="busy" @click="publish">Phát hành</button>
    </template>
  </PageHead>
  <div v-if="notice" class="alert" role="status">{{ notice }}</div>
  <p v-if="saveError" class="alert bad" role="alert">{{ saveError }}</p>
  <LoadState :loading="loading" :error="error" :ready="!!data" @retry="reload">
    <TabBar v-model="tab" :tabs="tabs">
      <button type="button" :aria-expanded="addingScope" @click="addingScope = !addingScope">+ Ghi đè theo đơn vị</button>
    </TabBar>
    <div v-if="addingScope" class="f">
      <SearchPicker label="Đơn vị cần luồng riêng" placeholder="Tìm đơn vị cần luồng riêng" selected="" :search="unitSearch" @pick="addScope" />
    </div>
    <div class="grid g2">
      <div v-if="draft" class="grid main-col">
        <p v-if="!draft.steps.length" class="card empty">Luồng chưa có bước nào.</p>
        <section v-for="(step, i) in draft.steps" :key="step.rowId" class="card">
          <div class="row between">
            <h3>Bước {{ i + 1 }}</h3>
            <div class="row">
              <button class="btn sm" type="button" :disabled="i === 0" :aria-label="`Đưa bước ${i + 1} lên`" @click="moveStep(i, -1)">↑</button>
              <button class="btn sm" type="button" :disabled="i === draft.steps.length - 1" :aria-label="`Đưa bước ${i + 1} xuống`" @click="moveStep(i, 1)">↓</button>
              <button class="btn sm danger" type="button" @click="draft.steps.splice(i, 1)">Xoá bước</button>
            </div>
          </div>
          <div class="cols" style="margin-top: 10px">
            <div class="f">
              <label :for="`name-${step.rowId}`">Tên bước</label>
              <input :id="`name-${step.rowId}`" v-model="step.name" />
            </div>
            <div class="f">
              <label :for="`mode-${step.rowId}`">Khi nhiều người</label>
              <select :id="`mode-${step.rowId}`" v-model="step.mode">
                <option value="ANY">Một người duyệt là đủ</option>
                <option value="ALL">Tất cả phải duyệt</option>
              </select>
            </div>
            <div class="f">
              <label :for="`sla-${step.rowId}`">Thời hạn duyệt (giờ)</label>
              <input
                :id="`sla-${step.rowId}`" type="number" min="1" :max="MAX_SLA_HOURS" step="1" placeholder="Không có hạn"
                :value="step.sla_hours ?? ''" :aria-describedby="`sla-help-${step.rowId}`" @input="setDeadline(step, $event)"
              />
              <div :id="`sla-help-${step.rowId}`" class="small muted">Tính cả đêm và ngày nghỉ. Nhắc người duyệt khi còn 20% thời gian.</div>
            </div>
            <div class="f wide">
              <label>Điều kiện chạy</label>
              <ConditionEditor v-model="step.condition" :fields="data!.type.form.fields" :label="`Bước ${i + 1}`" />
            </div>
          </div>
          <label>Người duyệt</label>
          <div v-for="(_, r) in step.rules" :key="r" class="rule">
            <RuleEditor v-model="step.rules[r]!" :units="data!.units" :roles="data!.roles" :label="`Bước ${i + 1}, quy tắc ${r + 1}`" />
            <button class="btn sm danger" type="button" :disabled="step.rules.length === 1" :aria-label="`Xoá quy tắc ${r + 1} của bước ${i + 1}`" @click="step.rules.splice(r, 1)">Xoá</button>
          </div>
          <button class="btn sm" type="button" @click="step.rules.push(newRule('SUPERIOR'))">+ Thêm quy tắc người duyệt</button>
        </section>
        <div><button class="btn" type="button" @click="draft.steps.push({ ...newStep(), rowId: nextRow++ })">+ Thêm bước</button></div>
        <div v-if="tab !== DEFAULT"><button class="btn danger" type="button" :disabled="busy" @click="removing = true">Xoá luồng riêng này</button></div>
      </div>
      <div class="grid" style="align-content: start; min-width: 0">
        <section class="card">
          <h2>Người duyệt dự phòng</h2>
          <p class="small muted">Dùng khi không tìm được cấp trên. Để trống thì yêu cầu bị kẹt và báo quản trị. Không bao giờ tự duyệt.</p>
          <SearchPicker label="Người duyệt dự phòng" placeholder="Chưa chọn" :selected="fallback?.full_name ?? ''" :search="findPeople" @pick="setFallback" />
          <p v-if="fallbackSave.error.value" class="error" role="alert">{{ fallbackSave.error.value }}</p>
          <p class="small muted">Áp dụng ngay khi chọn.</p>
        </section>
        <SimulatePanel v-if="simulating" :service-type-id="id" :fields="data!.type.form.fields" />
      </div>
    </div>
  </LoadState>
  <ActionDialog
    v-if="removing"
    title="Xoá luồng riêng?"
    message="Đơn vị này sẽ dùng lại luồng mặc định. Yêu cầu đang chạy giữ luồng cũ."
    action="Xoá"
    danger
    :busy="busy"
    :error="saveError"
    @confirm="removeOverride"
    @close="removing = false"
  />
</template>
