import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from './http'

const authed = vi.hoisted(() => vi.fn())
vi.mock('../auth/session', () => ({ authed }))
const { sr } = await import('./sr')

const keys = () => authed.mock.calls.map((call) => call[2].headers['Idempotency-Key'])

describe('idempotency key', () => {
  beforeEach(() => authed.mockReset())

  it('is reused when the outcome of the first call is unknown', async () => {
    authed.mockRejectedValueOnce(new ApiError(0, 'offline')).mockResolvedValue({})
    await expect(sr.submit('r1')).rejects.toThrow()
    await sr.submit('r1')
    await sr.submit('r1')
    const [first, retry, later] = keys()
    expect(retry).toBe(first)
    expect(later).not.toBe(first)
  })

  it('changes after the server refused the call', async () => {
    authed.mockRejectedValueOnce(new ApiError(400, 'bad')).mockResolvedValue({})
    await expect(sr.submit('r2')).rejects.toThrow()
    await sr.submit('r2')
    const [first, retry] = keys()
    expect(retry).not.toBe(first)
  })
})
