<script setup lang="ts">
import { ref } from 'vue'
import { sr } from '../api/sr'
import type { OrgUnit, Ref, Rule, RuleType } from '../api/types'
import { unitSearch } from '../lib/units'
import { newRule, RULES, UNIT_TYPES } from '../lib/workflow'
import SearchPicker, { personOption, type PickerOption } from './SearchPicker.vue'

const props = defineProps<{ units: OrgUnit[]; roles: Ref[]; label: string }>()
const rule = defineModel<Rule>({ required: true })
// Name of a unit picked just now; the loaded list covers the others.
const pickedName = ref('')

const findPeople = async (q: string) => (await sr.employees(q)).map(personOption)
const unitName = () => props.units.find((unit) => unit.id === rule.value.unit_id)?.name ?? pickedName.value

function pickUnit(option: PickerOption | null) {
  pickedName.value = option?.label ?? ''
  rule.value = { type: 'UNIT_HEAD', unit_id: option?.id }
}
</script>

<template>
  <select :value="rule.type" :aria-label="`${label}: cách chọn người duyệt`" @change="rule = newRule(($event.target as HTMLSelectElement).value as RuleType)">
    <option v-for="(text, type) in RULES" :key="type" :value="type">{{ text }}</option>
  </select>
  <select v-if="rule.type === 'SUPERIOR'" v-model.number="rule.level_offset" :aria-label="`${label}: bậc`">
    <option v-for="n in 6" :key="n" :value="n - 1">Bậc {{ n - 1 }}{{ n === 1 ? ' (gần nhất)' : '' }}</option>
  </select>
  <select v-else-if="rule.type === 'SUPERIOR_AT_TYPE'" v-model="rule.unit_type" :aria-label="`${label}: loại đơn vị`">
    <option v-for="(text, type) in UNIT_TYPES" :key="type" :value="type">{{ text }}</option>
  </select>
  <SearchPicker v-else-if="rule.type === 'UNIT_HEAD'" :label="`${label}: đơn vị`" placeholder="Tìm đơn vị" :selected="rule.unit_id ? unitName() : ''" :search="unitSearch" @pick="pickUnit" />
  <SearchPicker
    v-else-if="rule.type === 'USER'"
    :label="`${label}: người duyệt`"
    placeholder="Tìm nhân viên"
    :selected="rule.user_id ? rule.user_name || `Mã ${rule.user_id}` : ''"
    :search="findPeople"
    @pick="rule = { type: 'USER', user_id: $event?.id, user_name: $event?.label }"
  />
  <select v-else v-model="rule.role_id" :aria-label="`${label}: vai trò`">
    <option :value="undefined">Chọn vai trò…</option>
    <option v-for="role in roles" :key="role.id" :value="role.id">{{ role.name }}</option>
  </select>
</template>
