/** Response of the login, MFA verify and refresh endpoints. */
export interface Grant {
  access_token?: string
  refresh_token?: string
  expires_at?: string
  password_change_required?: boolean
  mfa_required_activate?: boolean
  mfa_otpauth_url?: string
  mfa_challenge_token?: string
}

export type NextStep = 'change-password' | 'mfa-setup' | 'mfa-verify' | 'signed-in'

export function nextStep(grant: Grant): NextStep {
  if (grant.password_change_required) return 'change-password'
  if (grant.mfa_required_activate) return 'mfa-setup'
  if (grant.mfa_challenge_token) return 'mfa-verify'
  if (grant.access_token) return 'signed-in'
  throw new Error('unexpected login response')
}

export function passwordProblem(oldPassword: string, newPassword: string, repeated: string): string {
  if (newPassword.length < 8) return 'Mật khẩu mới cần ít nhất 8 ký tự.'
  if (newPassword === oldPassword) return 'Mật khẩu mới phải khác mật khẩu hiện tại.'
  if (newPassword !== repeated) return 'Hai lần nhập mật khẩu mới không khớp.'
  return ''
}
