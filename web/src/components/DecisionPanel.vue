<script setup lang="ts">
import { ref } from 'vue'
import { ApiError } from '../api/http'
import { sr } from '../api/sr'
import type { Detail } from '../api/types'
import { useSubmit } from './useSubmit'

const props = defineProps<{ taskId: string; onBehalfOf?: string }>()
const emit = defineEmits<{ updated: [request: Detail, notice: string]; stale: [] }>()

const comment = ref('')
const { busy, error, submit } = useSubmit()
const DONE = { approve: 'Đã duyệt yêu cầu.', return: 'Đã trả lại yêu cầu cho người gửi.', reject: 'Đã từ chối yêu cầu.' }

function decide(decision: keyof typeof DONE) {
  const text = comment.value.trim()
  if (decision !== 'approve' && !text) {
    error.value = 'Cần nhập ý kiến khi trả lại hoặc từ chối.'
    return
  }
  submit(async () => {
    try {
      emit('updated', await sr.decide(props.taskId, decision, text), DONE[decision])
    } catch (e) {
      if (!(e instanceof ApiError) || e.status !== 409) throw e
      emit('stale')
    }
  })
}
</script>

<template>
  <section class="card">
    <h2>Quyết định của bạn</h2>
    <div v-if="onBehalfOf" class="alert">Bạn đang duyệt thay <b>{{ onBehalfOf }}</b>.</div>
    <div class="f">
      <label for="decision">Ý kiến</label>
      <textarea id="decision" v-model="comment" placeholder="Bắt buộc khi trả lại hoặc từ chối" />
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div class="row">
      <button class="btn ok" type="button" :disabled="busy" @click="decide('approve')">Duyệt</button>
      <button class="btn" type="button" :disabled="busy" @click="decide('return')">Trả lại</button>
      <button class="btn danger" type="button" :disabled="busy" @click="decide('reject')">Từ chối</button>
    </div>
    <p class="small muted">Trả lại: người gửi sửa và gửi lại. Từ chối: kết thúc yêu cầu.</p>
  </section>
</template>
