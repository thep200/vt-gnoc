import { computed, reactive } from 'vue'
import { ApiError, request, type RequestOptions } from '../api/http'
import { nextStep, type Grant, type NextStep } from './flow'

const STORAGE_KEY = 'gnoc.session'
const AUTH = '/api/v1/auth'
const MFA = '/api/v1/mfa'
const EXPIRY_MARGIN_MS = 30_000

interface Stored {
  accessToken: string
  refreshToken: string
  expiresAt: string
  username: string
}

const empty: Stored = { accessToken: '', refreshToken: '', expiresAt: '', username: '' }

function load(): Stored {
  try {
    return { ...empty, ...JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? '{}') }
  } catch {
    return { ...empty }
  }
}

export const session = reactive({
  ...load(),
  // Sign-in state that must not survive a reload.
  challengeToken: '',
  otpauthUrl: '',
  recoveryCodes: [] as string[],
  notice: '',
})

export const signedIn = computed(() => session.accessToken !== '')

function persist() {
  const { accessToken, refreshToken, expiresAt, username } = session
  sessionStorage.setItem(STORAGE_KEY, JSON.stringify({ accessToken, refreshToken, expiresAt, username }))
}

export function clearSession(notice = '') {
  Object.assign(session, empty, { challengeToken: '', otpauthUrl: '', recoveryCodes: [], notice })
  sessionStorage.removeItem(STORAGE_KEY)
}

function storeTokens(grant: Grant) {
  session.accessToken = grant.access_token ?? ''
  session.refreshToken = grant.refresh_token ?? ''
  session.expiresAt = grant.expires_at ?? ''
  session.challengeToken = ''
  session.otpauthUrl = ''
  persist()
}

export async function login(username: string, password: string): Promise<NextStep> {
  clearSession()
  const grant = await request<Grant>('POST', `${AUTH}/login`, { body: { username, password } })
  session.username = username
  session.challengeToken = grant.mfa_challenge_token ?? ''
  session.otpauthUrl = grant.mfa_otpauth_url ?? ''
  const step = nextStep(grant)
  if (step === 'signed-in') storeTokens(grant)
  return step
}

export function changePassword(username: string, oldPassword: string, newPassword: string) {
  return request<null>('POST', `${AUTH}/password`, {
    body: { username, old_password: oldPassword, new_password: newPassword },
  })
}

export async function activateMfa(code: string) {
  const data = await request<{ recovery_codes: string[] }>('POST', `${MFA}/activate`, {
    body: { code },
    token: session.challengeToken,
  })
  session.challengeToken = ''
  session.otpauthUrl = ''
  session.recoveryCodes = data.recovery_codes
}

export async function verifyMfa(code: string) {
  storeTokens(await request<Grant>('POST', `${MFA}/verify`, { body: { code }, token: session.challengeToken }))
}

export async function useRecoveryCode(code: string) {
  await request('POST', `${MFA}/recovery`, { body: { recovery_code: code }, token: session.challengeToken })
  clearSession('Đã gỡ xác thực 2 bước. Đăng nhập lại để thiết lập mới.')
}

export async function logout() {
  const token = session.accessToken
  clearSession()
  if (token) await request('POST', `${AUTH}/logout`, { token }).catch(() => undefined)
}

let refreshing: Promise<void> | null = null

// Refresh tokens are single use, so concurrent callers must share one exchange.
function refresh(): Promise<void> {
  refreshing ??= request<Grant>('POST', `${AUTH}/refresh`, { token: session.refreshToken })
    .then(storeTokens)
    .catch((error: unknown) => {
      clearSession('Phiên đăng nhập đã hết hạn.')
      throw error
    })
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

/** request() on behalf of the signed-in user, renewing the access token when needed. */
export async function authed<T>(method: string, url: string, options: RequestOptions = {}): Promise<T> {
  if (session.expiresAt && Date.parse(session.expiresAt) - EXPIRY_MARGIN_MS < Date.now()) await refresh()
  try {
    return await request<T>(method, url, { ...options, token: session.accessToken })
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401) throw error
    await refresh()
    return request<T>(method, url, { ...options, token: session.accessToken })
  }
}
