<script setup lang="ts">
import { ref } from 'vue'

defineProps<{ busy: boolean; error: string; action: string }>()
const emit = defineEmits<{ submit: [code: string] }>()
const code = ref('')
</script>

<template>
  <form @submit.prevent="emit('submit', code.trim())">
    <div class="f">
      <label for="code">Mã 6 số <em>*</em></label>
      <input
        id="code"
        v-model="code"
        inputmode="numeric"
        autocomplete="one-time-code"
        pattern="\d{6}"
        maxlength="6"
        required
        autofocus
      />
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <button class="btn p full" type="submit" :disabled="busy">{{ action }}</button>
  </form>
</template>
