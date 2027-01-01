import { onBeforeUnmount, onMounted } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { signedIn } from '../auth/session'

/** Asks before leaving a screen that holds unsaved edits. */
export function useUnsavedGuard(dirty: () => boolean) {
  const onUnload = (event: BeforeUnloadEvent) => {
    if (dirty()) event.preventDefault()
  }
  onMounted(() => window.addEventListener('beforeunload', onUnload))
  onBeforeUnmount(() => window.removeEventListener('beforeunload', onUnload))
  onBeforeRouteLeave(() => !signedIn.value || !dirty() || window.confirm('Thay đổi chưa lưu sẽ mất. Rời trang?'))
}
