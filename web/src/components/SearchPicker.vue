<script lang="ts">
import type { Person } from '../api/types'

export interface PickerOption {
  id: string
  label: string
  sub?: string
}
export const personOption = (p: Person): PickerOption => ({
  id: p.user_id,
  label: p.full_name || p.username,
  sub: [p.title, p.unit?.name].filter(Boolean).join(' · '),
})
</script>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue'
import { errorText } from '../lib/format'

const props = defineProps<{
  /** Label of the current choice; empty when nothing is chosen. */
  selected: string
  search: (q: string) => Promise<PickerOption[]>
  label: string
  placeholder?: string
  id?: string
}>()
const emit = defineEmits<{ pick: [option: PickerOption | null] }>()

const listId = useId()
const text = ref(props.selected)
const options = ref<PickerOption[]>([])
const open = ref(false)
const active = ref(-1)
const message = ref('')
let timer: ReturnType<typeof setTimeout> | undefined
let latest = 0

const activeId = computed(() => (open.value && active.value >= 0 ? `${listId}-${active.value}` : undefined))
watch(() => props.selected, (value) => (text.value = value))
onBeforeUnmount(() => clearTimeout(timer))

async function run(q: string) {
  const call = ++latest
  message.value = 'Đang tìm…'
  try {
    const found = await props.search(q)
    if (call !== latest) return
    options.value = found
    active.value = found.length ? 0 : -1
    message.value = found.length ? '' : 'Không có kết quả.'
  } catch (error) {
    if (call !== latest) return
    options.value = []
    message.value = errorText(error)
  }
}

function start(q: string, delay: number) {
  open.value = true
  options.value = []
  active.value = -1
  message.value = 'Đang tìm…'
  clearTimeout(timer)
  timer = setTimeout(() => run(q), delay)
}

function pick(option: PickerOption) {
  open.value = false
  text.value = option.label
  emit('pick', option)
}

function close() {
  clearTimeout(timer)
  latest++
  open.value = false
  // Emptying the box clears the choice; any other loose text is discarded.
  if (!text.value.trim() && props.selected) emit('pick', null)
  else text.value = props.selected
}

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) {
    event.preventDefault()
    text.value = props.selected
    close()
  } else if (event.key === 'Enter' && open.value) {
    event.preventDefault()
    const option = options.value[active.value]
    if (option) pick(option)
  } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    if (!open.value) return start('', 0)
    const count = options.value.length
    if (count) active.value = (active.value + (event.key === 'ArrowDown' ? 1 : count - 1)) % count
  }
}
</script>

<template>
  <div class="picker">
    <input
      :id="id"
      v-model="text"
      role="combobox"
      autocomplete="off"
      aria-autocomplete="list"
      :aria-label="label"
      :aria-expanded="open"
      :aria-controls="listId"
      :aria-activedescendant="activeId"
      :placeholder="placeholder"
      @focus="start('', 0)"
      @input="start(text.trim(), 250)"
      @keydown="onKey"
      @blur="close"
    />
    <div v-show="open" class="picker-list">
      <ul :id="listId" role="listbox" :aria-label="label">
        <li
          v-for="(option, i) in options"
          :id="`${listId}-${i}`"
          :key="option.id"
          role="option"
          :aria-selected="i === active"
          :class="{ on: i === active }"
          @mousedown.prevent="pick(option)"
        >
          {{ option.label }}
          <div v-if="option.sub" class="small muted">{{ option.sub }}</div>
        </li>
      </ul>
      <p v-if="message" class="small muted" role="status">{{ message }}</p>
    </div>
  </div>
</template>
