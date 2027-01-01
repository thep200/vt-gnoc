import { ref, shallowRef } from 'vue'
import { errorText } from '../lib/format'

/** Loads data for a screen. A slow answer never overwrites a newer one. */
export function useLoad<T>(load: () => Promise<T>) {
  const data = shallowRef<T | null>(null)
  const error = ref('')
  const loading = ref(false)
  let latest = 0

  async function reload() {
    const call = ++latest
    loading.value = true
    error.value = ''
    try {
      const result = await load()
      if (call === latest) data.value = result
    } catch (e) {
      if (call !== latest) return
      error.value = errorText(e)
      // What was on screen may answer another question (previous tab, previous dates).
      data.value = null
    } finally {
      if (call === latest) loading.value = false
    }
  }

  reload()
  return { data, error, loading, reload }
}
