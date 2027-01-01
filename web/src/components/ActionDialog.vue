<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId } from 'vue'

const props = defineProps<{
  title: string
  message?: string
  action: string
  danger?: boolean
  noteLabel?: string
  busy: boolean
  error: string
}>()
const emit = defineEmits<{ confirm: [note: string]; close: [] }>()

const id = useId()
const dialog = ref<HTMLDialogElement>()
const note = ref('')
const problem = ref('')

onMounted(() => dialog.value?.showModal())
// Closing, not just removing, gives the focus back to the button that opened it.
onBeforeUnmount(() => dialog.value?.close())

function onSubmit() {
  problem.value = props.noteLabel && !note.value.trim() ? 'Cần nhập nội dung.' : ''
  if (!problem.value) emit('confirm', note.value.trim())
}
</script>

<template>
  <dialog ref="dialog" :aria-labelledby="id" @cancel.prevent="$emit('close')">
    <form @submit.prevent="onSubmit">
      <h2 :id="id">{{ title }}</h2>
      <p v-if="message">{{ message }}</p>
      <slot />
      <div v-if="noteLabel" class="f">
        <label :for="`${id}-note`">{{ noteLabel }} <em>*</em></label>
        <textarea :id="`${id}-note`" v-model="note" />
      </div>
      <p v-if="problem || error" class="error" role="alert">{{ problem || error }}</p>
      <div class="row" style="justify-content: flex-end">
        <button class="btn" type="button" :disabled="busy" @click="$emit('close')">Đóng</button>
        <button class="btn" :class="danger ? 'danger' : 'p'" type="submit" :disabled="busy">{{ action }}</button>
      </div>
    </form>
  </dialog>
</template>
