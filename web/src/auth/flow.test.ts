import { describe, expect, it } from 'vitest'
import { nextStep, passwordProblem } from './flow'

describe('nextStep', () => {
  it('asks for a new password before anything else', () => {
    expect(nextStep({ password_change_required: true })).toBe('change-password')
  })
  it('separates MFA setup from MFA verification', () => {
    expect(nextStep({ mfa_required_activate: true, mfa_challenge_token: 't' })).toBe('mfa-setup')
    expect(nextStep({ mfa_challenge_token: 't' })).toBe('mfa-verify')
  })
  it('signs in when tokens arrive', () => {
    expect(nextStep({ access_token: 'a' })).toBe('signed-in')
  })
  it('rejects an empty response', () => {
    expect(() => nextStep({})).toThrow()
  })
})

describe('passwordProblem', () => {
  it.each([
    ['old-password', 'short', 'short'],
    ['old-password', 'old-password', 'old-password'],
    ['old-password', 'new-password', 'new-passwore'],
  ])('rejects %s -> %s / %s', (oldPassword, next, repeated) => {
    expect(passwordProblem(oldPassword, next, repeated)).not.toBe('')
  })
  it('accepts a valid change', () => {
    expect(passwordProblem('old-password', 'new-password', 'new-password')).toBe('')
  })
})
