<script setup lang="ts">
import { computed, ref } from 'vue'
import { sr } from '../api/sr'
import LoadState from '../components/LoadState.vue'
import PageHead from '../components/PageHead.vue'
import TabBar from '../components/TabBar.vue'
import { useLoad } from '../components/useLoad'

const { data, error, loading, reload } = useLoad(sr.catalog)
const search = ref('')
const category = ref('')

const tabs = computed(() => {
  const categories = new Map((data.value ?? []).map((type) => [type.category.id, type.category.name]))
  return [{ key: '', label: 'Tất cả' }, ...[...categories].map(([key, label]) => ({ key, label }))]
})
const shown = computed(() => {
  const words = search.value.trim().toLocaleLowerCase('vi')
  return (data.value ?? []).filter(
    (type) =>
      (!category.value || type.category.id === category.value) &&
      `${type.name} ${type.description} ${type.owner_unit.name}`.toLocaleLowerCase('vi').includes(words),
  )
})
</script>

<template>
  <PageHead title="Danh mục dịch vụ" sub="Chọn dịch vụ cần yêu cầu" />
  <div class="f">
    <input v-model="search" type="search" aria-label="Tìm dịch vụ" placeholder="Tìm dịch vụ, vd: máy ảo, VPN, laptop…" />
  </div>
  <TabBar v-if="data?.length" v-model="category" :tabs="tabs" />
  <LoadState
    :loading="loading"
    :error="error"
    :ready="!!data"
    :empty="!data?.length ? 'Chưa có dịch vụ nào đang mở.' : !shown.length && 'Không có dịch vụ phù hợp.'"
    @retry="reload"
  >
    <div class="grid g3">
      <RouterLink v-for="type in shown" :key="type.id" class="card" :to="{ name: 'request-new', params: { typeId: type.id } }">
        <h3>{{ type.name }}</h3>
        <div class="muted small">{{ type.owner_unit.name }}</div>
        <p v-if="type.description" class="small" style="margin: 8px 0 0">{{ type.description }}</p>
      </RouterLink>
    </div>
  </LoadState>
</template>
