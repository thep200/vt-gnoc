import type { Condition, ConditionOp, Field, FieldType, FormData } from '../api/types'

export const FIELD_TYPES: Record<FieldType, string> = {
  text: 'Văn bản',
  textarea: 'Văn bản dài',
  number: 'Số',
  date: 'Ngày',
  select: 'Danh sách chọn',
  boolean: 'Có / Không',
}

const isBlank = (value: unknown) => value === undefined || value === null || value === ''

/** Drops blanks and keys the current form does not have; numbers are sent as numbers. */
export function toFormData(fields: Field[], values: FormData): FormData {
  const data: FormData = {}
  for (const { key, type } of fields) {
    const value = values[key]
    if (isBlank(value)) continue
    data[key] = type === 'number' ? Number(value) : value
  }
  return data
}

export function fieldErrors(fields: Field[], values: FormData): Record<string, string> {
  const errors: Record<string, string> = {}
  for (const { key, type, required, options } of fields) {
    const value = values[key]
    if (isBlank(value) || (typeof value === 'string' && !value.trim())) {
      if (required) errors[key] = 'Trường này là bắt buộc.'
    } else if (type === 'number' && !Number.isFinite(Number(value))) {
      errors[key] = 'Nhập một số.'
    } else if (type === 'select' && !options?.includes(String(value))) {
      errors[key] = 'Chọn một giá trị trong danh sách.'
    }
  }
  return errors
}

export function slugKey(label: string, taken: string[]): string {
  const base =
    label
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .replace(/đ/gi, 'd')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '_')
      .replace(/^_+|_+$/g, '')
      .replace(/^(?=\d)/, 'f_') || 'truong'
  let key = base
  for (let n = 2; taken.includes(key); n++) key = `${base}_${n}`
  return key
}

/** First problem in a form definition, or an empty string. */
export function formProblem(fields: Field[]): string {
  for (const [i, field] of fields.entries()) {
    if (!field.label.trim()) return `Trường ${i + 1} chưa có tên.`
    if (field.type === 'select' && !field.options?.length) return `Trường “${field.label}” cần ít nhất một lựa chọn.`
  }
  return ''
}

export const OPS: Record<ConditionOp, string> = { gt: '>', gte: '≥', lt: '<', lte: '≤', eq: '=', neq: '≠' }

export const opsFor = (type: FieldType): ConditionOp[] =>
  type === 'number' ? ['gt', 'gte', 'lt', 'lte', 'eq', 'neq'] : ['eq', 'neq']

export function defaultCondition(field: Field): Condition {
  if (field.type === 'number') return { field: field.key, op: 'gt', value: 0 }
  if (field.type === 'boolean') return { field: field.key, op: 'eq', value: true }
  return { field: field.key, op: 'eq', value: field.options?.[0] ?? '' }
}
