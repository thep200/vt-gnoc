<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { isAdmin, loadProfile, managesServices, profile, refreshCounts } from '../auth/me'
import { logout, session } from '../auth/session'
import { initials } from '../lib/format'

const route = useRoute()
const router = useRouter()
const menuOpen = ref(false)

const name = computed(() => profile.me?.full_name || session.username)
const groups = computed(() =>
  [
    {
      title: 'Yêu cầu của tôi',
      links: [
        { to: '/catalog', label: 'Danh mục dịch vụ' },
        { to: '/requests', label: 'Yêu cầu của tôi', count: profile.counts?.need_my_action },
      ],
    },
    {
      title: 'Phê duyệt',
      links: [
        { to: '/approvals', label: 'Chờ tôi duyệt', count: profile.counts?.pending_approvals },
        { to: '/delegations', label: 'Uỷ quyền khi vắng' },
      ],
    },
    { title: 'Xử lý', links: [{ to: '/queue', label: 'Hàng đợi đơn vị', count: profile.counts?.queue_unclaimed }] },
    { title: 'Báo cáo', links: managesServices.value ? [{ to: '/reports', label: 'Yêu cầu dịch vụ' }] : [] },
    {
      title: 'Quản trị',
      links: [
        ...(managesServices.value ? [{ to: '/admin/services', label: 'Loại dịch vụ' }] : []),
        ...(isAdmin.value
          ? [
              { to: '/admin/org', label: 'Cơ cấu tổ chức' },
              { to: '/admin/blocked', label: 'Yêu cầu bị kẹt', count: profile.counts?.blocked },
            ]
          : []),
      ],
    },
  ].filter((group) => group.links.length),
)

const isCurrent = (to: string) => route.path === to || route.path.startsWith(`${to}/`)

const forbidden = computed(() => {
  if (!route.meta.access || !profile.me) return false
  return route.meta.access === 'admin' ? !isAdmin.value : !managesServices.value
})
// Admin screens wait for the profile, so they never flash for someone without access.
const pending = computed(() => !!route.meta.access && !profile.me && !profile.error)

onMounted(loadProfile)
watch(
  () => route.fullPath,
  () => {
    menuOpen.value = false
    refreshCounts()
  },
  { immediate: true },
)

async function signOut() {
  await logout()
  await router.replace({ name: 'login' })
}
</script>

<template>
  <div class="shell">
    <nav aria-label="Menu chính" :class="{ open: menuOpen }">
      <div class="logo">
        <i aria-hidden="true">G</i> GNOC Service
        <button class="menu-toggle" type="button" :aria-expanded="menuOpen" @click="menuOpen = !menuOpen">Menu</button>
      </div>
      <div class="links">
        <template v-for="group in groups" :key="group.title">
          <h4>{{ group.title }}</h4>
          <RouterLink v-for="link in group.links" :key="link.to" :to="link.to" :class="{ on: isCurrent(link.to) }">
            {{ link.label }}<b v-if="'count' in link && link.count">{{ link.count }}</b>
          </RouterLink>
        </template>
      </div>
    </nav>
    <main>
      <div class="userbar">
        <div class="who">
          <span class="av" aria-hidden="true">{{ initials(name) }}</span>
          <div class="small">
            <b>{{ name }}</b>
            <div v-if="profile.me?.unit" class="muted">{{ profile.me.unit.name }}</div>
          </div>
        </div>
        <button class="btn sm" type="button" @click="signOut">Đăng xuất</button>
      </div>
      <div v-if="profile.error" class="alert bad" role="alert">
        Không tải được hồ sơ của bạn. {{ profile.error }}
        <button class="linklike" type="button" @click="loadProfile">Thử lại</button>
      </div>
      <p v-if="pending" class="empty" role="status">Đang tải…</p>
      <div v-else-if="forbidden" class="card empty" role="alert">
        <h1>Bạn không có quyền xem trang này</h1>
        <p><RouterLink to="/requests"><u>Về yêu cầu của tôi</u></RouterLink></p>
      </div>
      <slot v-else />
    </main>
  </div>
</template>
