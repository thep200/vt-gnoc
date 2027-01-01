<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login, session } from '../../auth/session'
import AuthCard from '../../components/AuthCard.vue'
import { useSubmit } from '../../components/useSubmit'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')
const { busy, error, submit } = useSubmit()

const nextRoute = { 'change-password': 'change-password', 'mfa-setup': 'mfa-setup', 'mfa-verify': 'mfa-verify', 'signed-in': 'home' }

const onSubmit = () =>
  submit(async () => {
    const step = await login(username.value.trim(), password.value)
    const next = route.query.next
    if (step === 'signed-in' && typeof next === 'string' && next.startsWith('/')) await router.push(next)
    else await router.push({ name: nextRoute[step], query: route.query })
  }, 'Sai tên đăng nhập hoặc mật khẩu.')
</script>

<template>
  <AuthCard title="GNOC">
    <p class="muted">Đăng nhập bằng tài khoản LDAP hoặc tài khoản nội bộ</p>
    <div v-if="session.notice" class="alert" role="status">{{ session.notice }}</div>
    <form @submit.prevent="onSubmit">
      <div class="f">
        <label for="username">Tên đăng nhập <em>*</em></label>
        <input id="username" v-model="username" autocomplete="username" required autofocus />
      </div>
      <div class="f">
        <label for="password">Mật khẩu <em>*</em></label>
        <input id="password" v-model="password" type="password" autocomplete="current-password" required />
      </div>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <button class="btn p full" type="submit" :disabled="busy">Đăng nhập</button>
    </form>
  </AuthCard>
</template>
