<script setup lang="ts">
import { computed, ref } from 'vue'
import { sr } from '../../api/sr'
import type { OrgUnit } from '../../api/types'
import ActionDialog from '../../components/ActionDialog.vue'
import LoadState from '../../components/LoadState.vue'
import PageHead from '../../components/PageHead.vue'
import SearchPicker, { personOption, type PickerOption } from '../../components/SearchPicker.vue'
import UnitBranch from '../../components/UnitBranch.vue'
import { useLoad } from '../../components/useLoad'
import { useSubmit } from '../../components/useSubmit'
import { formatDateTime } from '../../lib/format'
import { buildTree } from '../../lib/workflow'

const { data, error, loading, reload } = useLoad(sr.orgUnits)
const tree = computed(() => buildTree(data.value ?? []))
const missing = computed(() => (data.value ?? []).filter((unit) => !unit.head).length)

const notice = ref('')
const sync = useSubmit()
const runSync = () =>
  sync.submit(async () => {
    notice.value = ''
    const result = await sr.syncOrg()
    notice.value = `Đã đồng bộ ${result.units} đơn vị, ${result.employees} nhân viên lúc ${formatDateTime(result.synced_at)}.`
    await reload()
  })

const editing = ref<OrgUnit | null>(null)
const head = ref<PickerOption | null>(null)
const { busy, error: saveError, submit } = useSubmit()
const findPeople = async (q: string) => (await sr.employees(q)).map(personOption)

function edit(unit: OrgUnit) {
  saveError.value = ''
  head.value = unit.head && personOption(unit.head)
  editing.value = unit
}
async function save() {
  const unit = editing.value!
  if (!head.value && !unit.head) {
    saveError.value = 'Cần chọn một người.'
    return
  }
  if (!(await submit(() => sr.setHead(unit.id, head.value?.id ?? null)))) return
  notice.value = head.value ? `Đã gán ${head.value.label} làm trưởng ${unit.name}.` : `Đã bỏ gán tay của ${unit.name}.`
  editing.value = null
  reload()
}
</script>

<template>
  <PageHead title="Cơ cấu tổ chức" sub="Đồng bộ từ LDAP">
    <button class="btn" type="button" :disabled="sync.busy.value" @click="runSync">{{ sync.busy.value ? 'Đang đồng bộ…' : 'Đồng bộ ngay' }}</button>
  </PageHead>
  <div v-if="notice" class="alert" role="status">{{ notice }}</div>
  <p v-if="sync.error.value" class="alert bad" role="alert">{{ sync.error.value }}</p>
  <div v-if="missing" class="alert warn"><b>{{ missing }} đơn vị chưa có trưởng.</b> Yêu cầu từ các đơn vị này sẽ nhảy lên cấp trên.</div>
  <div class="card">
    <LoadState :loading="loading" :error="error" :ready="!!data" :empty="!data?.length && 'Chưa có đơn vị nào. Bấm “Đồng bộ ngay” để lấy từ LDAP.'" @retry="reload">
      <div class="tree"><UnitBranch :nodes="tree" @edit="edit" /></div>
    </LoadState>
  </div>

  <ActionDialog v-if="editing" :title="`Trưởng đơn vị · ${editing.name}`" message="Người gán tay không bị lần đồng bộ sau ghi đè. Xoá trống ô để bỏ gán tay." action="Lưu" :busy="busy" :error="saveError" @confirm="save" @close="editing = null">
    <div class="f">
      <label for="head">Trưởng đơn vị</label>
      <SearchPicker id="head" label="Trưởng đơn vị" placeholder="Tìm nhân viên" :selected="head?.label ?? ''" :search="findPeople" @pick="head = $event" />
    </div>
  </ActionDialog>
</template>
