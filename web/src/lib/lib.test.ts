import { describe, expect, it } from 'vitest'
import { ApiError } from '../api/http'
import type { Field, OrgUnit, Person } from '../api/types'
import { duration, errorText, fieldText, initials, percent, previewText, vietnamDay, waited } from './format'
import { fieldErrors, formProblem, slugKey, toFormData } from './form'
import { buildTree, newStep, workflowProblem } from './workflow'

const fields: Field[] = [
  { key: 'qty', label: 'Số lượng', type: 'number', required: true },
  { key: 'env', label: 'Môi trường', type: 'select', required: true, options: ['Kiểm thử', 'Sản xuất'] },
  { key: 'ha', label: 'Dự phòng', type: 'boolean', required: false },
  { key: 'due', label: 'Cần trước ngày', type: 'date', required: false },
]

describe('form data', () => {
  it('sends numbers as numbers and drops blanks and unknown keys', () => {
    expect(toFormData(fields, { qty: '12', env: '', ha: false, old: 'x' })).toEqual({ qty: 12, ha: false })
  })
  it('keeps zero and false as answers', () => {
    expect(fieldErrors(fields, { qty: 0, env: 'Kiểm thử', ha: false })).toEqual({})
  })
  it('reports each invalid field', () => {
    expect(Object.keys(fieldErrors(fields, { qty: 'abc', env: 'Khác' }))).toEqual(['qty', 'env'])
    expect(Object.keys(fieldErrors(fields, {}))).toEqual(['qty', 'env'])
  })
})

describe('form definition', () => {
  it('builds unique ascii keys from Vietnamese labels', () => {
    expect(slugKey('Đơn vị sử dụng', [])).toBe('don_vi_su_dung')
    expect(slugKey('Số lượng', ['so_luong', 'so_luong_2'])).toBe('so_luong_3')
    expect(slugKey('2 ổ đĩa', [])).toBe('f_2_o_dia')
    expect(slugKey('???', [])).toBe('truong')
  })
  it('needs labels and select options', () => {
    expect(formProblem(fields)).toBe('')
    expect(formProblem([{ key: 'a', label: ' ', type: 'text', required: false }])).not.toBe('')
    expect(formProblem([{ key: 'a', label: 'A', type: 'select', required: false, options: [] }])).not.toBe('')
  })
})

describe('workflow', () => {
  it('rejects empty and incomplete workflows', () => {
    expect(workflowProblem([])).not.toBe('')
    expect(workflowProblem([newStep()])).not.toBe('')
    expect(workflowProblem([{ ...newStep(), name: 'A', rules: [{ type: 'USER' }] }])).not.toBe('')
    expect(workflowProblem([{ ...newStep(), name: 'A' }])).toBe('')
  })
  it('accepts whole hours as a deadline, or none', () => {
    const problem = (sla_hours: number | null) => workflowProblem([{ ...newStep(), name: 'A', sla_hours }])
    expect([null, 1, 2160].map(problem)).toEqual(['', '', ''])
    for (const hours of [0, -1, 1.5, 2161, NaN]) expect(problem(hours)).not.toBe('')
  })
  it('keeps units with a missing parent visible', () => {
    const unit = (id: string, parent_id: string | null): OrgUnit => ({ id, parent_id, name: id, unit_type: 'TEAM', head: null, head_source: null })
    const tree = buildTree([unit('child', 'root'), unit('root', null), unit('orphan', 'gone')])
    expect(tree.map((n) => n.id)).toEqual(['root', 'orphan'])
    expect(tree[0]!.children.map((n) => n.id)).toEqual(['child'])
  })
})

describe('format', () => {
  it('shows a date field as the same calendar day', () => {
    expect(fieldText(fields[3]!, '2027-01-15')).toBe('15/01/2027')
    expect(fieldText(fields[2]!, false)).toBe('Không')
    expect(fieldText(fields[0]!, undefined)).toBe('—')
  })
  it('rounds waiting time down', () => {
    const now = Date.parse('2026-12-31T10:00:00Z')
    expect(waited('2026-12-31T07:30:00Z', now)).toBe('2 giờ')
    expect(waited('2026-12-29T09:00:00Z', now)).toBe('2 ngày')
    expect(waited('2026-12-31T10:05:00Z', now)).toBe('vừa xong')
  })
  it('uses the last two words of a Vietnamese name', () => {
    expect(initials('Nguyễn Văn An')).toBe('VA')
    expect(initials('')).toBe('?')
  })
  it('names the approver someone stands in for', () => {
    const person = (full_name: string): Person => ({ user_id: full_name, username: full_name, full_name, title: '', unit: null })
    const approvers = [{ ...person('An'), delegated_from: person('Bình') }, { ...person('Cường'), delegated_from: null }]
    expect(previewText({ step_no: 1, name: 'A', mode: 'ANY', skipped: false, blocked: false, approvers })).toBe('An (duyệt thay Bình) hoặc Cường')
  })
  it('strips the log prefix and keeps the log id', () => {
    const error = new ApiError(400, '[LOG ID: 01ABC] POST /api/v1/requests from 127.0.0.1 error: Thiếu tiêu đề')
    expect(errorText(error)).toBe('Thiếu tiêu đề (mã log 01ABC)')
  })
})

describe('report helpers', () => {
  it('shows a length of time in its two largest units', () => {
    expect([null, 0, 90 * 60, 3600, 86_399, 2 * 86_400 + 3 * 3600].map(duration)).toEqual([
      '—', 'dưới 1 phút', '1 giờ 30 phút', '1 giờ', '1 ngày', '2 ngày 3 giờ',
    ])
  })
  it('shows a rate, or a dash without one', () => {
    expect([percent(1 / 3), percent(0), percent(null)]).toEqual(['33,3%', '0%', '—'])
  })
  it('takes the day in Vietnam, not in UTC', () => {
    const now = Date.parse('2026-12-31T18:00:00Z')
    expect([vietnamDay(0, now), vietnamDay(29, now)]).toEqual(['2027-01-01', '2026-12-03'])
  })
})
