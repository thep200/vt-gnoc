import { ref } from 'vue'
import { ApiError } from '../api/http'
import { errorText } from '../lib/format'

/** Busy flag and user-facing error around a form action. Without `failure`, the server's reason is shown. */
export function useSubmit() {
  const busy = ref(false)
  const error = ref('')

  /** Resolves to true when the action succeeded. */
  async function submit(action: () => Promise<unknown>, failure?: string): Promise<boolean> {
    if (busy.value) return false
    busy.value = true
    error.value = ''
    try {
      await action()
      return true
    } catch (e) {
      if (!failure) error.value = errorText(e)
      else if (e instanceof ApiError && e.status === 0) error.value = e.message
      else error.value = e instanceof ApiError && e.logId ? `${failure} (mã log ${e.logId})` : failure
      return false
    } finally {
      busy.value = false
    }
  }

  return { busy, error, submit }
}
