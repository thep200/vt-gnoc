<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { verifyMfa } from '../../auth/session'
import AuthCard from '../../components/AuthCard.vue'
import CodeForm from '../../components/CodeForm.vue'
import { useSubmit } from '../../components/useSubmit'

const route = useRoute()
const router = useRouter()
const { busy, error, submit } = useSubmit()

const onSubmit = (code: string) =>
  submit(async () => {
    await verifyMfa(code)
    const next = typeof route.query.next === 'string' && route.query.next.startsWith('/') ? route.query.next : '/'
    await router.replace(next)
  }, 'Mã không đúng hoặc phiên đã hết hạn (3 phút).')
</script>

<template>
  <AuthCard title="Xác thực 2 bước">
    <p class="muted">Nhập mã 6 số trên ứng dụng xác thực.</p>
    <CodeForm :busy="busy" :error="error" action="Xác nhận" @submit="onSubmit" />
    <p class="small" style="text-align: center">
      <RouterLink to="/mfa/recovery"><u>Dùng mã dự phòng</u></RouterLink> ·
      <RouterLink to="/login"><u>Đăng nhập lại</u></RouterLink>
    </p>
  </AuthCard>
</template>
