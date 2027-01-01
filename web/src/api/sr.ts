import { authed } from '../auth/session'
import { ApiError } from './http'
import type {
  AdminServiceType,
  BlockedRequest,
  Counts,
  Delegation,
  DelegationInput,
  Detail,
  Field,
  FormData,
  Me,
  OrgUnit,
  Page,
  PendingApproval,
  Person,
  Ref,
  RequestInput,
  RequestReport,
  Scope,
  ServiceType,
  ServiceTypeDetail,
  ServiceTypeInput,
  ServiceTypePatch,
  Status,
  StepPreview,
  Summary,
  Workflow,
  WorkflowStep,
} from './types'

const BASE = '/sr/api/v1'

const get = <T>(path: string) => authed<T>('GET', BASE + path)
const send = <T>(method: string, path: string, body?: unknown) => authed<T>(method, BASE + path, { body })

function query(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) if (value !== undefined && value !== '') search.set(key, String(value))
  const text = search.toString()
  return text ? `?${text}` : ''
}

// randomUUID only exists on https and localhost.
function newKey(): string {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, '0')).join('')
}

const unsettled = new Map<string, string>()

/** Repeating a call whose outcome is unknown reuses its key, so the server applies it once. */
async function once<T>(path: string, body?: unknown): Promise<T> {
  const call = `${path} ${JSON.stringify(body ?? null)}`
  const key = unsettled.get(call) ?? newKey()
  unsettled.set(call, key)
  try {
    const data = await authed<T>('POST', BASE + path, { body, headers: { 'Idempotency-Key': key } })
    unsettled.delete(call)
    return data
  } catch (error) {
    if (error instanceof ApiError && error.status >= 400 && error.status < 500) unsettled.delete(call)
    throw error
  }
}

export const sr = {
  me: () => get<Me>('/me'),
  counts: () => get<Counts>('/me/counts'),

  catalog: () => get<ServiceType[]>('/catalog'),
  serviceType: (id: string) => get<ServiceTypeDetail>(`/service-types/${id}`),

  requests: (scope: Scope, status: Status[], limit: number, offset: number) =>
    get<Page<Summary>>(`/requests${query({ scope, status: status.join(','), limit, offset })}`),
  request: (id: string) => get<Detail>(`/requests/${id}`),
  create: (service_type_id: string, input: RequestInput) => once<Detail>('/requests', { service_type_id, ...input }),
  update: (id: string, input: RequestInput) => send<Detail>('PATCH', `/requests/${id}`, input),
  submit: (id: string) => once<Detail>(`/requests/${id}/submit`),
  cancel: (id: string) => send<Detail>('POST', `/requests/${id}/cancel`),
  comment: (id: string, body: string) => send<Detail>('POST', `/requests/${id}/comments`, { body }),
  previewApprovers: (service_type_id: string, form_data: FormData) =>
    send<StepPreview[]>('POST', '/requests/preview-approvers', { service_type_id, form_data }),

  pendingApprovals: () => get<PendingApproval[]>('/approvals/pending'),
  decide: (taskId: string, decision: 'approve' | 'reject' | 'return', comment: string) =>
    once<Detail>(`/approvals/${taskId}/${decision}`, { comment }),

  delegations: () => get<{ given: Delegation[]; received: Delegation[] }>('/delegations'),
  delegate: (input: DelegationInput) => send<Delegation>('POST', '/delegations', input),
  revokeDelegation: (id: string) => send<Delegation>('POST', `/delegations/${id}/revoke`),

  claim: (id: string) => send<Detail>('POST', `/requests/${id}/claim`),
  assign: (id: string, handler_id: string) => send<Detail>('POST', `/requests/${id}/assign`, { handler_id }),
  release: (id: string) => send<Detail>('POST', `/requests/${id}/release`),
  resolve: (id: string, note: string) => send<Detail>('POST', `/requests/${id}/resolve`, { note }),
  confirm: (id: string) => send<Detail>('POST', `/requests/${id}/confirm`),
  reopen: (id: string, note: string) => send<Detail>('POST', `/requests/${id}/reopen`, { note }),

  requestReport: (from: string, to: string) => get<RequestReport>(`/reports/requests${query({ from, to })}`),

  orgUnits: () => get<OrgUnit[]>('/org-units'),
  /** With `unit_id`, only people who work for that unit, i.e. those who may handle its requests. */
  employees: (q: string, unit_id?: string) => get<Person[]>(`/employees${query({ q, unit_id })}`),
  roles: () => get<Ref[]>('/roles'),

  categories: () => get<Ref[]>('/admin/categories'),
  createCategory: (code: string, name: string) => send<Ref>('POST', '/admin/categories', { code, name }),
  adminServiceTypes: () => get<AdminServiceType[]>('/admin/service-types'),
  createServiceType: (input: ServiceTypeInput) => send<ServiceType>('POST', '/admin/service-types', input),
  updateServiceType: (id: string, patch: ServiceTypePatch) => send<ServiceType>('PATCH', `/admin/service-types/${id}`, patch),
  publishForm: (id: string, fields: Field[]) => send<ServiceTypeDetail>('PUT', `/admin/service-types/${id}/form`, { fields }),
  workflows: (id: string) => get<{ workflows: Workflow[]; fallback: Person | null }>(`/admin/service-types/${id}/workflows`),
  publishWorkflow: (id: string, scope_unit_id: string | null, steps: WorkflowStep[]) =>
    send<Workflow>('PUT', `/admin/service-types/${id}/workflow`, { scope_unit_id, steps }),
  /** Empty steps on a scope remove the override. */
  removeOverride: (id: string, scope_unit_id: string) => send<unknown>('PUT', `/admin/service-types/${id}/workflow`, { scope_unit_id, steps: [] }),
  simulate: (id: string, user_id: string, form_data: FormData) =>
    send<StepPreview[]>('POST', `/admin/service-types/${id}/simulate`, { user_id, form_data }),
  setHead: (unitId: string, user_id: string | null) => send<OrgUnit>('PUT', `/admin/org-units/${unitId}/head`, { user_id }),
  syncOrg: () => send<{ units: number; employees: number; synced_at: string }>('POST', '/admin/org/sync'),
  blocked: () => get<BlockedRequest[]>('/admin/requests/blocked'),
  reassign: (id: string, assignee_id: string) => send<Detail>('POST', `/admin/requests/${id}/reassign`, { assignee_id }),
}
