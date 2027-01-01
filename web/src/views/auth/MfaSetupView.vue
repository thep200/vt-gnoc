<script setup lang="ts">
import QRCode from 'qrcode'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { activateMfa, session } from '../../auth/session'
import AuthCard from '../../components/AuthCard.vue'
import CodeForm from '../../components/CodeForm.vue'
import { useSubmit } from '../../components/useSubmit'

const router = useRouter()
const qr = ref('')
const secret = computed(() => {
  if (!session.otpauthUrl) return ''
  return (new URL(session.otpauthUrl).searchParams.get('secret') ?? '').replace(/(.{4})/g, '$1 ').trim()
})
const { busy, error, submit } = useSubmit()

// Drawn locally: the URL carries the TOTP secret and must not reach a third party.
onMounted(async () => {
  if (session.otpauthUrl) qr.value = await QRCode.toDataURL(session.otpauthUrl, { margin: 1, width: 192 })
})

const onSubmit = (code: string) =>
  submit(async () => {
    await activateMfa(code)
    await router.push({ name: 'mfa-codes' })
  }, 'Mã không đúng hoặc phiên đã hết hạn (3 phút). Thử lại hoặc đăng nhập lại.')
</script>

<template>
  <AuthCard title="Bật xác thực 2 bước">
    <p class="muted">Quét mã bằng Google hoặc Microsoft Authenticator, rồi nhập 6 số.</p>
    <p class="small muted">Nếu trước đó đã quét mã khác cho GNOC, hãy xoá mục cũ.</p>
    <img v-if="qr" class="qr-img" :src="qr" alt="Mã QR thiết lập xác thực 2 bước" />
    <p class="small muted" style="text-align: center">Không quét được? Khoá: <code>{{ secret }}</code></p>
    <CodeForm :busy="busy" :error="error" action="Kích hoạt" @submit="onSubmit" />
    <p class="small"><RouterLink to="/login"><u>Đăng nhập lại</u></RouterLink></p>
  </AuthCard>
</template>
