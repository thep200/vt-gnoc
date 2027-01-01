<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useRecoveryCode } from '../../auth/session'
import AuthCard from '../../components/AuthCard.vue'
import { useSubmit } from '../../components/useSubmit'

const router = useRouter()
const code = ref('')
const { busy, error, submit } = useSubmit()

const onSubmit = () =>
  submit(async () => {
    await useRecoveryCode(code.value.trim())
    await router.push({ name: 'login' })
  }, 'Mã dự phòng không đúng hoặc phiên đã hết hạn.')
</script>

<template>
  <AuthCard title="Dùng mã dự phòng">
    <div class="alert">Mã đúng sẽ gỡ xác thực 2 bước hiện tại. Lần đăng nhập sau phải bật lại.</div>
    <form @submit.prevent="onSubmit">
      <div class="f">
        <label for="recovery">Mã dự phòng <em>*</em></label>
        <input id="recovery" v-model="code" required autofocus autocomplete="off" />
      </div>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <button class="btn p full" type="submit" :disabled="busy">Gỡ MFA và đăng nhập lại</button>
    </form>
  </AuthCard>
</template>
