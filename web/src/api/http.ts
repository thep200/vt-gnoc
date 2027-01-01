export class ApiError extends Error {
  readonly status: number
  readonly logId?: string

  constructor(status: number, message: string) {
    super(message)
    this.status = status
    this.logId = /LOG ID: (\w+)|log ID: (\w+)/.exec(message)?.slice(1).find(Boolean)
  }
}

interface Envelope<T> {
  status: boolean
  msg: string
  data: T
}

export interface RequestOptions {
  body?: unknown
  token?: string
  headers?: Record<string, string>
}

/** Calls an endpoint that answers with the `{status, msg, data}` envelope. */
export async function request<T>(method: string, url: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = { ...options.headers }
  if (options.token) headers.Authorization = `Bearer ${options.token}`
  if (options.body !== undefined) headers['Content-Type'] = 'application/json'

  let response: Response
  try {
    response = await fetch(url, {
      method,
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    })
  } catch {
    throw new ApiError(0, 'Không kết nối được máy chủ.')
  }

  const envelope = (await response.json().catch(() => null)) as Envelope<T> | null
  if (!envelope) throw new ApiError(response.status, `Máy chủ trả lỗi ${response.status}.`)
  if (!response.ok || !envelope.status) throw new ApiError(response.status, envelope.msg)
  return envelope.data
}
