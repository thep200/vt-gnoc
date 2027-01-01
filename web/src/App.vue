<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { signedIn } from './auth/session'
import AppShell from './components/AppShell.vue'

const route = useRoute()
const router = useRouter()
const bare = computed(() => route.meta.public === true)

// A failed refresh or a logout ends the session from anywhere in the app.
watch(signedIn, (value) => {
  if (!value && !route.meta.public) router.replace({ name: 'login' })
})
</script>

<template>
  <main v-if="bare"><RouterView /></main>
  <AppShell v-else><RouterView :key="route.path" /></AppShell>
</template>
