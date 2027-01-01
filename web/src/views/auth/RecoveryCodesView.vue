<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { useRouter } from 'vue-router'
import { session } from '../../auth/session'
import AuthCard from '../../components/AuthCard.vue'

const router = useRouter()
const saved = ref(false)
const copied = ref(false)

async function copy() {
  await navigator.clipboard.writeText(session.recoveryCodes.join('\n'))
  copied.value = true
}

function download() {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([session.recoveryCodes.join('\n') + '\n'], { type: 'text/plain' }))
  link.download = 'gnoc-recovery-codes.txt'
  link.click()
  URL.revokeObjectURL(link.href)
}

onBeforeUnmount(() => {
  session.recoveryCodes = []
})

function done() {
  session.notice = 'Đã bật xác thực 2 bước. Đăng nhập lại.'
  router.push({ name: 'login' })
}
</script>

<template>
  <AuthCard title="Lưu mã dự phòng">
    <div class="alert warn">Mã chỉ hiện một lần. Dùng khi mất điện thoại.</div>
    <div class="codes">
      <span v-for="code in session.recoveryCodes" :key="code">{{ code }}</span>
    </div>
    <div class="row f">
      <button class="btn" type="button" @click="copy">{{ copied ? 'Đã sao chép' : 'Sao chép' }}</button>
      <button class="btn" type="button" @click="download">Tải .txt</button>
    </div>
    <label class="row" style="font-weight: 400"><input v-model="saved" type="checkbox" style="width: auto" /> Tôi đã lưu mã</label>
    <button class="btn p full" type="button" :disabled="!saved" @click="done">Đăng nhập lại</button>
  </AuthCard>
</template>
