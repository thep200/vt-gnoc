import { computed, reactive } from 'vue'
import { sr } from '../api/sr'
import type { Counts, Me } from '../api/types'
import { errorText } from '../lib/format'

/** The signed-in person as the service-request API sees them. */
export const profile = reactive({ me: null as Me | null, counts: null as Counts | null, error: '' })

export const isAdmin = computed(() => profile.me?.is_admin === true)
/** Unit heads may configure the service types of their own unit. */
export const managesServices = computed(() => isAdmin.value || !!profile.me?.headed_unit_ids?.length)

export async function loadProfile() {
  Object.assign(profile, { me: null, counts: null, error: '' })
  try {
    profile.me = await sr.me()
  } catch (error) {
    profile.error = errorText(error)
  }
}

/** Badges are a hint: a failure keeps the previous numbers. */
export async function refreshCounts() {
  try {
    profile.counts = await sr.counts()
  } catch {
    // Ignored on purpose, see above.
  }
}
