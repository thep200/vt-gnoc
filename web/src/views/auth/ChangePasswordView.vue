<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { passwordProblem } from '../../auth/flow'
import { changePassword, session } from '../../auth/session'
import AuthCard from '../../components/AuthCard.vue'
import { useSubmit } from '../../components/useSubmit'

const router = useRouter()
const username = ref(session.username)
const oldPassword = ref('')
const newPassword = ref('')
const repeated = ref('')
const { busy, error, submit } = useSubmit()

function onSubmit() {
  const problem = passwordProblem(oldPassword.value, newPassword.value, repeated.value)
  if (problem) {
    error.value = problem
    return
  }
  submit(async () => {
    await changePassword(username.value.trim(), oldPassword.value, newPassword.value)
    session.notice = 'Đã đổi mật khẩu. Đăng nhập bằng mật khẩu mới.'
    await router.push({ name: 'login' })
  }, 'Không đổi được mật khẩu. Kiểm tra lại mật khẩu hiện tại.')
}
</script>

<template>
  <AuthCard title="Đổi mật khẩu">
    <p class="muted">Tài khoản đang dùng mật khẩu tạm. Đổi xong mới đăng nhập được.</p>
    <form @submit.prevent="onSubmit">
      <div class="f">
        <label for="username">Tên đăng nhập <em>*</em></label>
        <input id="username" v-model="username" autocomplete="username" required />
      </div>
      <div class="f">
        <label for="old">Mật khẩu hiện tại <em>*</em></label>
        <input id="old" v-model="oldPassword" type="password" autocomplete="current-password" required />
      </div>
      <div class="f">
        <label for="new">Mật khẩu mới <em>*</em></label>
        <input id="new" v-model="newPassword" type="password" autocomplete="new-password" required placeholder="Ít nhất 8 ký tự" />
      </div>
      <div class="f">
        <label for="repeat">Nhập lại mật khẩu mới <em>*</em></label>
        <input id="repeat" v-model="repeated" type="password" autocomplete="new-password" required />
      </div>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <button class="btn p full" type="submit" :disabled="busy">Đổi mật khẩu</button>
    </form>
  </AuthCard>
</template>
