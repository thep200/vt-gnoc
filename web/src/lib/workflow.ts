import type { OrgUnit, Rule, RuleType, UnitType, WorkflowStep } from '../api/types'

export const RULES: Record<RuleType, string> = {
  SUPERIOR: 'Cấp trên thứ N của người gửi',
  SUPERIOR_AT_TYPE: 'Người đứng đầu đơn vị loại X',
  UNIT_HEAD: 'Trưởng một đơn vị chỉ định',
  USER: 'Người cụ thể',
  ROLE: 'Vai trò trong auth',
}

export const UNIT_TYPES: Record<UnitType, string> = {
  COMPANY: 'Công ty',
  BOARD: 'Ban',
  DEPARTMENT: 'Phòng',
  CENTER: 'Trung tâm',
  BRANCH: 'Chi nhánh',
  TEAM: 'Tổ, nhóm, BU',
}

export function newRule(type: RuleType): Rule {
  if (type === 'SUPERIOR') return { type, level_offset: 0 }
  if (type === 'SUPERIOR_AT_TYPE') return { type, unit_type: 'CENTER' }
  return { type }
}

export const newStep = (): WorkflowStep => ({ name: '', mode: 'ANY', condition: null, rules: [newRule('SUPERIOR')], sla_hours: null })

export const MAX_SLA_HOURS = 90 * 24

function incomplete(rule: Rule): boolean {
  if (rule.type === 'SUPERIOR') return !Number.isInteger(rule.level_offset) || rule.level_offset! < 0
  if (rule.type === 'SUPERIOR_AT_TYPE') return !rule.unit_type
  if (rule.type === 'UNIT_HEAD') return !rule.unit_id
  if (rule.type === 'USER') return !rule.user_id
  return !rule.role_id
}

/** First problem in a workflow, or an empty string. */
export function workflowProblem(steps: WorkflowStep[]): string {
  if (!steps.length) return 'Luồng cần ít nhất một bước.'
  for (const [i, step] of steps.entries()) {
    if (!step.name.trim()) return `Bước ${i + 1} chưa có tên.`
    if (!step.rules.length) return `Bước ${i + 1} chưa có quy tắc người duyệt.`
    if (step.rules.some(incomplete)) return `Bước ${i + 1} có quy tắc chưa chọn đủ tham số.`
    const hours = step.sla_hours
    if (hours !== null && (!Number.isInteger(hours) || hours < 1 || hours > MAX_SLA_HOURS)) {
      return `Bước ${i + 1}: thời hạn phải là số giờ nguyên từ 1 đến ${MAX_SLA_HOURS}.`
    }
    if (step.condition && step.condition.value === '') return `Bước ${i + 1} có điều kiện chưa nhập giá trị.`
  }
  return ''
}

export interface UnitNode extends OrgUnit {
  children: UnitNode[]
}

/** Units whose parent is missing become roots, so nothing disappears from the screen. */
export function buildTree(units: OrgUnit[]): UnitNode[] {
  const nodes = new Map(units.map((u) => [u.id, { ...u, children: [] as UnitNode[] }]))
  const roots: UnitNode[] = []
  for (const node of nodes.values()) {
    const parent = node.parent_id ? nodes.get(node.parent_id) : undefined
    ;(parent ? parent.children : roots).push(node)
  }
  return roots
}
