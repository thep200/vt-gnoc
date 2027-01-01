// Mirrors service-request/docs/api-contract.md. Change the contract first.

export interface Ref {
  id: string
  name: string
}

export interface Person {
  user_id: string
  username: string
  full_name: string
  title: string
  unit: Ref | null
}

export type Me = Person & { is_admin: boolean; headed_unit_ids: string[] }

export interface Counts {
  need_my_action: number
  pending_approvals: number
  queue_unclaimed: number
  blocked: number
}

export type Status =
  | 'draft'
  | 'pending_approval'
  | 'returned'
  | 'rejected'
  | 'approved'
  | 'in_progress'
  | 'resolved'
  | 'closed'
  | 'cancelled'
export type Priority = 'normal' | 'urgent'

export type FieldType = 'text' | 'textarea' | 'number' | 'date' | 'select' | 'boolean'
export interface Field {
  key: string
  label: string
  type: FieldType
  required: boolean
  options?: string[]
}
export type FormData = Record<string, unknown>

export interface ServiceType {
  id: string
  code: string
  name: string
  description: string
  category: Ref
  owner_unit: Ref
  is_active: boolean
}
export type ServiceTypeDetail = ServiceType & { form: { version_id: string; version_no: number; fields: Field[] } }
export type AdminServiceType = ServiceType & { form_version: number; step_count: number }

export interface Summary {
  id: string
  code: string
  title: string
  status: Status
  priority: Priority
  service_type: Ref
  requester: Person
  handler: Person | null
  waiting_on: string
  created_at: string
  submitted_at: string | null
  approved_at: string | null
  /** Deadline of the approval step waiting for a decision. */
  due_at: string | null
  overdue: boolean
}

export type Mode = 'ANY' | 'ALL'
export type StepStatus = 'waiting' | 'active' | 'approved' | 'rejected' | 'returned' | 'skipped' | 'blocked'
export type TaskStatus = 'pending' | 'approved' | 'rejected' | 'returned' | 'cancelled'
export interface Step {
  step_no: number
  name: string
  mode: Mode
  status: StepStatus
  due_at: string | null
  overdue: boolean
  tasks: { id: string; assignee: Person; delegated_from: Person | null; status: TaskStatus; comment: string; acted_at: string | null }[]
}

export interface RequestEvent {
  at: string
  actor: string
  action: string
  comment: string
}
export interface Comment {
  at: string
  author: Person
  body: string
}

export type Detail = Summary & {
  reason: string
  form_data: FormData
  fields: Field[]
  round: number
  steps: Step[]
  events: RequestEvent[]
  comments: Comment[]
  resolution: string
  can: {
    edit: boolean
    submit: boolean
    cancel: boolean
    claim: boolean
    assign: boolean
    release: boolean
    resolve: boolean
    confirm: boolean
    approve_task_id: string | null
  }
}

export interface StepPreview {
  step_no: number
  name: string
  mode: Mode
  skipped: boolean
  blocked: boolean
  approvers: Approver[]
}
/** `delegated_from` is the approver this person stands in for. */
export type Approver = Person & { delegated_from: Person | null }

export interface PendingApproval {
  task_id: string
  request: Summary
  step_no: number
  total_steps: number
  activated_at: string
  delegated_from: Person | null
}

export type DelegationStatus = 'upcoming' | 'active' | 'ended' | 'revoked'
export interface Delegation {
  id: string
  delegator: Person
  delegate: Person
  starts_at: string
  ends_at: string
  reason: string
  status: DelegationStatus
}
export interface DelegationInput {
  delegate_id: string
  /** null: from now on. */
  starts_at: string | null
  ends_at: string
  reason: string
}

export type ConditionOp = 'gt' | 'gte' | 'lt' | 'lte' | 'eq' | 'neq'
export interface Condition {
  field: string
  op: ConditionOp
  value: string | number | boolean
}
export type RuleType = 'SUPERIOR' | 'SUPERIOR_AT_TYPE' | 'UNIT_HEAD' | 'USER' | 'ROLE'
export interface Rule {
  type: RuleType
  level_offset?: number
  unit_type?: UnitType
  unit_id?: string
  user_id?: string
  /** Read only, sent by the server so that the editor can show a name. */
  user_name?: string
  role_id?: string
}
export interface WorkflowStep {
  name: string
  mode: Mode
  condition: Condition | null
  rules: Rule[]
  /** Calendar hours to decide; null: no deadline. */
  sla_hours: number | null
}
export interface Workflow {
  scope_unit: Ref | null
  version_no: number
  steps: WorkflowStep[]
}

export type UnitType = 'COMPANY' | 'BOARD' | 'DEPARTMENT' | 'CENTER' | 'BRANCH' | 'TEAM'
export interface OrgUnit {
  id: string
  parent_id: string | null
  name: string
  unit_type: UnitType
  head: Person | null
  head_source: 'ldap' | 'manual' | null
}

export interface BlockedRequest {
  request: Summary
  step_no: number
  reason: string
}
export interface Page<T> {
  items: T[]
  total: number
}

export interface ReportFigures {
  total: number
  approved: number
  /** null: nothing to measure yet. */
  avg_approval_seconds: number | null
  resolved: number
  avg_handling_seconds: number | null
  /** Requests with at least one approval step under a deadline. */
  with_deadline: number
  overdue: number
  overdue_rate: number | null
}
export type ReportLine = Ref & ReportFigures
export interface RequestReport {
  from: string
  to: string
  total: ReportFigures
  by_unit: ReportLine[]
  by_service_type: ReportLine[]
}

export type Scope = 'mine' | 'queue_unclaimed' | 'queue_mine' | 'queue_all' | 'queue_done'
export interface RequestInput {
  title: string
  reason: string
  priority: Priority
  form_data: FormData
}
export interface ServiceTypeInput {
  code: string
  name: string
  description: string
  category_id: string
  owner_unit_id: string
}
export type ServiceTypePatch = Partial<Omit<ServiceTypeInput, 'code'>> & {
  is_active?: boolean
  fallback_user_id?: string | null
}
