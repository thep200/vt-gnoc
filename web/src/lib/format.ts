import { ApiError } from '../api/http'
import type { Approver, DelegationStatus, Field, Person, Status, StepPreview } from '../api/types'

export const STATUS: Record<Status, { label: string; tone: string }> = {
  draft: { label: 'Nháp', tone: '' },
  pending_approval: { label: 'Chờ duyệt', tone: 'warn' },
  returned: { label: 'Trả lại', tone: 'bad' },
  rejected: { label: 'Từ chối', tone: 'bad' },
  approved: { label: 'Đã duyệt', tone: 'ok' },
  in_progress: { label: 'Đang xử lý', tone: 'info' },
  resolved: { label: 'Chờ xác nhận', tone: 'info' },
  closed: { label: 'Đã đóng', tone: 'ok' },
  cancelled: { label: 'Đã huỷ', tone: '' },
}

export const DELEGATION: Record<DelegationStatus, { label: string; tone: string }> = {
  upcoming: { label: 'Sắp tới', tone: 'info' },
  active: { label: 'Đang hiệu lực', tone: 'ok' },
  ended: { label: 'Đã hết hạn', tone: '' },
  revoked: { label: 'Đã thu hồi', tone: '' },
}

const ACTIONS: Record<string, { label: string; tone?: string }> = {
  created: { label: 'Tạo yêu cầu' },
  submitted: { label: 'Gửi yêu cầu' },
  step_blocked: { label: 'Bước bị kẹt', tone: 'bad' },
  approved: { label: 'Duyệt', tone: 'ok' },
  returned: { label: 'Trả lại', tone: 'bad' },
  rejected: { label: 'Từ chối', tone: 'bad' },
  approval_completed: { label: 'Duyệt xong mọi bước', tone: 'ok' },
  cancelled: { label: 'Huỷ yêu cầu' },
  claimed: { label: 'Nhận xử lý' },
  assigned: { label: 'Phân công' },
  released: { label: 'Trả về hàng đợi' },
  resolved: { label: 'Hoàn thành xử lý', tone: 'info' },
  confirmed: { label: 'Xác nhận hoàn thành', tone: 'ok' },
  reopened: { label: 'Báo chưa đạt', tone: 'warn' },
  delegated: { label: 'Uỷ quyền duyệt', tone: 'info' },
  reminded: { label: 'Nhắc duyệt', tone: 'warn' },
  reassigned: { label: 'Chuyển người duyệt' },
  auto_closed: { label: 'Tự đóng' },
}
export const actionInfo = (action: string): { label: string; tone?: string } => ACTIONS[action] ?? { label: action }

const two = (n: number) => String(n).padStart(2, '0')

export function formatDate(iso: string | null): string {
  if (!iso) return '—'
  const d = new Date(iso)
  return `${two(d.getDate())}/${two(d.getMonth() + 1)}/${d.getFullYear()}`
}

export function formatDateTime(iso: string | null): string {
  if (!iso) return '—'
  const d = new Date(iso)
  return `${formatDate(iso)} ${two(d.getHours())}:${two(d.getMinutes())}`
}

export function waited(since: string, now = Date.now()): string {
  const minutes = Math.max(0, Math.floor((now - Date.parse(since)) / 60_000))
  if (minutes < 1) return 'vừa xong'
  if (minutes < 60) return `${minutes} phút`
  if (minutes < 24 * 60) return `${Math.floor(minutes / 60)} giờ`
  return `${Math.floor(minutes / (24 * 60))} ngày`
}

/** A length of time in its two largest units, e.g. "2 ngày 3 giờ". */
export function duration(seconds: number | null): string {
  if (seconds === null) return '—'
  const minutes = Math.round(seconds / 60)
  if (minutes < 1) return 'dưới 1 phút'
  const days = Math.floor(minutes / (24 * 60))
  const hours = Math.floor(minutes / 60) % 24
  const parts = days ? [[days, 'ngày'], [hours, 'giờ']] : [[hours, 'giờ'], [minutes % 60, 'phút']]
  return parts.filter(([n]) => n).map(([n, unit]) => `${n} ${unit}`).join(' ')
}

export const percent = (rate: number | null) =>
  rate === null ? '—' : `${(rate * 100).toLocaleString('vi-VN', { maximumFractionDigits: 1 })}%`

/** The calendar day in Vietnam as YYYY-MM-DD, `back` days before now. */
export function vietnamDay(back = 0, now = Date.now()): string {
  return new Date(now + (7 - back * 24) * 3_600_000).toISOString().slice(0, 10)
}

export function fieldText(field: Field, value: unknown): string {
  if (value === undefined || value === null || value === '') return '—'
  if (field.type === 'boolean') return value ? 'Có' : 'Không'
  // A date field is a calendar day, so it must not go through a time zone.
  if (field.type === 'date') return String(value).slice(0, 10).split('-').reverse().join('/')
  return String(value)
}

export const personText = (p: Person) => [p.full_name, p.title].filter(Boolean).join(' · ')

export const approverText = (p: Person, delegatedFrom: Approver['delegated_from']) =>
  personText(p) + (delegatedFrom ? ` (duyệt thay ${delegatedFrom.full_name})` : '')

export function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean)
  return words.slice(-2).map((w) => w[0]!.toUpperCase()).join('') || '?'
}

export function previewText(step: StepPreview): string {
  if (step.skipped) return 'Bỏ qua vì không thoả điều kiện'
  if (step.blocked || !step.approvers.length) return 'Chưa tìm được người duyệt. Quản trị sẽ được báo.'
  const joiner = step.mode === 'ALL' ? ' và ' : ' hoặc '
  return step.approvers.map((p) => approverText(p, p.delegated_from)).join(joiner)
}

/** Text for the user. The server prefixes its reason with a log line. */
export function errorText(error: unknown): string {
  if (!(error instanceof ApiError)) return 'Có lỗi ngoài dự kiến. Thử lại.'
  if (error.status === 0) return error.message
  const reason = error.message.replace(/^\[LOG ID: \w+\].*? error: /s, '')
  const log = error.logId ? ` (mã log ${error.logId})` : ''
  if (error.status >= 500 && error.status !== 503) return `Máy chủ đang lỗi. Thử lại sau.${log}`
  if (error.status === 401) return 'Phiên đăng nhập đã hết hạn.'
  if (error.status === 404) return 'Không tìm thấy dữ liệu, hoặc bạn không được xem.'
  return `${reason}${log}`
}
