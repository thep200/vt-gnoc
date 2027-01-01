<script setup lang="ts">
import { computed } from 'vue'
import type { Condition, ConditionOp, Field } from '../api/types'
import { defaultCondition, OPS, opsFor } from '../lib/form'

const props = defineProps<{ fields: Field[]; label: string }>()
const condition = defineModel<Condition | null>({ required: true })

const field = computed(() => props.fields.find((f) => f.key === condition.value?.field))

function setField(key: string) {
  const next = props.fields.find((f) => f.key === key)
  condition.value = next ? defaultCondition(next) : null
}
function setValue(text: string) {
  const type = field.value?.type
  const value = type === 'number' ? (text === '' ? '' : Number(text)) : type === 'boolean' ? text === 'true' : text
  condition.value = { ...condition.value!, value }
}
const text = (event: Event) => (event.target as HTMLInputElement).value
</script>

<template>
  <select :value="condition?.field ?? ''" :aria-label="`${label}: điều kiện`" @change="setField(text($event))">
    <option value="">Luôn chạy</option>
    <option v-for="f in fields" :key="f.key" :value="f.key">Khi {{ f.label }}</option>
    <option v-if="condition && !field" :value="condition.field">Khi {{ condition.field }} (trường đã xoá)</option>
  </select>
  <div v-if="condition" class="cond" style="grid-template-columns: 80px minmax(0, 1fr)">
    <select :value="condition.op" :aria-label="`${label}: phép so sánh`" @change="condition = { ...condition!, op: text($event) as ConditionOp }">
      <option v-for="op in opsFor(field?.type ?? 'number')" :key="op" :value="op">{{ OPS[op] }}</option>
    </select>
    <select v-if="field?.type === 'select' || field?.type === 'boolean'" :value="String(condition.value)" :aria-label="`${label}: giá trị`" @change="setValue(text($event))">
      <template v-if="field.type === 'boolean'"><option value="true">Có</option><option value="false">Không</option></template>
      <option v-for="option in field.type === 'select' ? field.options : []" :key="option">{{ option }}</option>
    </select>
    <input
      v-else
      :type="field?.type === 'number' || field?.type === 'date' ? field.type : 'text'"
      step="any"
      :value="condition.value"
      :aria-label="`${label}: giá trị`"
      @input="setValue(text($event))"
    />
  </div>
</template>
