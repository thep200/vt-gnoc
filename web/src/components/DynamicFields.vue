<script setup lang="ts">
import { useId } from 'vue'
import type { Field, FormData } from '../api/types'

defineProps<{ fields: Field[]; errors?: Record<string, string> }>()
const values = defineModel<FormData>({ required: true })
const id = useId()

function set(key: string, value: unknown) {
  values.value = { ...values.value, [key]: value }
}
const text = (event: Event) => (event.target as HTMLInputElement).value
</script>

<template>
  <div class="cols">
    <div v-for="field in fields" :key="field.key" class="f" :class="{ wide: field.type === 'textarea' }">
      <label :for="`${id}-${field.key}`">{{ field.label }} <em v-if="field.required">*</em></label>
      <select
        v-if="field.type === 'select' || field.type === 'boolean'"
        :id="`${id}-${field.key}`"
        :value="field.type === 'boolean' && values[field.key] !== undefined ? String(values[field.key]) : (values[field.key] ?? '')"
        :aria-invalid="!!errors?.[field.key]"
        :aria-describedby="errors?.[field.key] ? `${id}-${field.key}-error` : undefined"
        @change="set(field.key, field.type === 'boolean' ? (text($event) === '' ? undefined : text($event) === 'true') : text($event))"
      >
        <option value="">Chọn…</option>
        <template v-if="field.type === 'boolean'">
          <option value="true">Có</option>
          <option value="false">Không</option>
        </template>
        <option v-for="option in field.type === 'select' ? field.options : []" :key="option">{{ option }}</option>
      </select>
      <textarea
        v-else-if="field.type === 'textarea'"
        :id="`${id}-${field.key}`"
        :value="String(values[field.key] ?? '')"
        :aria-invalid="!!errors?.[field.key]"
        :aria-describedby="errors?.[field.key] ? `${id}-${field.key}-error` : undefined"
        @input="set(field.key, text($event))"
      />
      <input
        v-else
        :id="`${id}-${field.key}`"
        :type="field.type"
        :step="field.type === 'number' ? 'any' : undefined"
        :value="values[field.key] ?? ''"
        :aria-invalid="!!errors?.[field.key]"
        :aria-describedby="errors?.[field.key] ? `${id}-${field.key}-error` : undefined"
        @input="set(field.key, text($event))"
      />
      <div v-if="errors?.[field.key]" :id="`${id}-${field.key}-error`" class="field-error">{{ errors[field.key] }}</div>
    </div>
  </div>
</template>
