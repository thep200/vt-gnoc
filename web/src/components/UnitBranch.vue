<script setup lang="ts">
import type { UnitNode } from '../lib/workflow'

defineProps<{ nodes: UnitNode[] }>()
defineEmits<{ edit: [unit: UnitNode] }>()
</script>

<template>
  <ul>
    <li v-for="node in nodes" :key="node.id">
      <div>
        <b>{{ node.name }}</b>
        <span class="row">
          <template v-if="node.head">{{ node.head.full_name }}</template>
          <span v-else class="tag bad">Thiếu trưởng</span>
          <span v-if="node.head_source === 'manual'" class="tag info">gán tay</span>
          <button v-if="!node.head || node.head_source === 'manual'" class="btn sm" type="button" :aria-label="`${node.head ? 'Sửa' : 'Gán tay'} trưởng ${node.name}`" @click="$emit('edit', node)">
            {{ node.head ? 'Sửa' : 'Gán tay' }}
          </button>
        </span>
      </div>
      <UnitBranch v-if="node.children.length" :nodes="node.children" @edit="$emit('edit', $event)" />
    </li>
  </ul>
</template>
