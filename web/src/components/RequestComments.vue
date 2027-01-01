<script setup lang="ts">
import { ref } from 'vue'
import { sr } from '../api/sr'
import type { Detail } from '../api/types'
import { formatDateTime } from '../lib/format'
import { useSubmit } from './useSubmit'

const props = defineProps<{ request: Detail }>()
const emit = defineEmits<{ updated: [request: Detail] }>()
const body = ref('')
const { busy, error, submit } = useSubmit()

const onSubmit = () =>
  submit(async () => {
    emit('updated', await sr.comment(props.request.id, body.value.trim()))
    body.value = ''
  })
</script>

<template>
  <section class="card">
    <h2>Trao đổi</h2>
    <p v-if="!request.comments.length" class="muted">Chưa có bình luận.</p>
    <div v-for="(comment, i) in request.comments" :key="i" class="f">
      <b>{{ comment.author.full_name }}</b> <span class="muted small">{{ formatDateTime(comment.at) }}</span>
      <div class="pre">{{ comment.body }}</div>
    </div>
    <form @submit.prevent="onSubmit">
      <textarea v-model="body" aria-label="Bình luận" placeholder="Viết bình luận…" />
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <div class="row" style="justify-content: flex-end; margin-top: 8px">
        <button class="btn" type="submit" :disabled="busy || !body.trim()">Gửi bình luận</button>
      </div>
    </form>
  </section>
</template>
