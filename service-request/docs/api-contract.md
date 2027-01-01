# Hợp đồng API `service-request`

Nguồn chung cho BE và FE. Đổi gì thì sửa file này trước, rồi báo bên kia.

Tài liệu liên quan: `ke-hoach-yeu-cau-dich-vu.md` (luật duyệt §5, DB §7, vòng đời §8), `design/ui-mockup.html` (giao diện đã được duyệt).

## Quy ước

- BE nghe cổng `4101`, tiền tố `/api/v1`. Web gọi `/sr/api/v1/...`, Vite proxy bỏ `/sr`.
- Header `Authorization: Bearer <access token của auth>`.
- Response: `{ "status": bool, "msg": string, "data": any }`.
- HTTP: `200` thành công, `400` dữ liệu sai, `401` token hỏng hoặc hết hạn, `403` không đủ quyền, `404` không có, `409` trạng thái đã đổi.
- `POST /requests`, `/submit` và ba lệnh phê duyệt nhận header `Idempotency-Key`.
- Thời gian là RFC 3339. Danh sách phân trang: `?limit=&offset=` trả `{ items, total }`.

## Kiểu dữ liệu

```ts
type Ref = { id: string; name: string }
type Person = { user_id: string; username: string; full_name: string; title: string; unit: Ref | null }
type Status = 'draft' | 'pending_approval' | 'returned' | 'rejected' | 'approved'
  | 'in_progress' | 'resolved' | 'closed' | 'cancelled'
type Priority = 'normal' | 'urgent'

type Field = { key: string; label: string
  type: 'text' | 'textarea' | 'number' | 'date' | 'select' | 'boolean'
  required: boolean; options?: string[] }

type ServiceType = { id: string; code: string; name: string; description: string
  category: Ref; owner_unit: Ref; is_active: boolean }
type ServiceTypeDetail = ServiceType & { form: { version_id: string; version_no: number; fields: Field[] } }

type Summary = { id: string; code: string; title: string; status: Status; priority: Priority
  service_type: Ref; requester: Person; handler: Person | null
  waiting_on: string          // chuỗi hiển thị, ví dụ "Lê Cường · bước 2/3"
  created_at: string; submitted_at: string | null; approved_at: string | null
  due_at: string | null       // hạn của bước đang chờ duyệt, null khi không có hạn
  overdue: boolean }          // bước đang chờ duyệt đã quá hạn

type Step = { step_no: number; name: string; mode: 'ANY' | 'ALL'
  status: 'waiting' | 'active' | 'approved' | 'rejected' | 'returned' | 'skipped' | 'blocked'
  due_at: string | null; overdue: boolean   // overdue chỉ true khi bước còn active
  tasks: { id: string; assignee: Person
    delegated_from: Person | null   // người mà assignee duyệt thay
    status: 'pending' | 'approved' | 'rejected' | 'returned' | 'cancelled'
    comment: string; acted_at: string | null }[] }

type Detail = Summary & {
  reason: string; form_data: Record<string, unknown>; fields: Field[]
  round: number; steps: Step[]
  events: { at: string; actor: string; action: string; comment: string }[]
  comments: { at: string; author: Person; body: string }[]
  resolution: string
  can: { edit: boolean; submit: boolean; cancel: boolean; claim: boolean; assign: boolean
    release: boolean; resolve: boolean; confirm: boolean; approve_task_id: string | null } }

type StepPreview = { step_no: number; name: string; mode: 'ANY' | 'ALL'
  skipped: boolean; blocked: boolean; approvers: (Person & { delegated_from: Person | null })[] }

type Delegation = { id: string; delegator: Person; delegate: Person; starts_at: string; ends_at: string
  reason: string; status: 'upcoming' | 'active' | 'ended' | 'revoked' }

type Condition = { field: string; op: 'gt' | 'gte' | 'lt' | 'lte' | 'eq' | 'neq'; value: string | number | boolean }
type Rule = { type: 'SUPERIOR' | 'SUPERIOR_AT_TYPE' | 'UNIT_HEAD' | 'USER' | 'ROLE'
  level_offset?: number; unit_type?: UnitType; unit_id?: string; user_id?: string; role_id?: string
  user_name?: string }        // chỉ để hiển thị khi đọc; gửi lên thì bỏ qua
type WorkflowStep = { name: string; mode: 'ANY' | 'ALL'; condition: Condition | null; rules: Rule[]
  sla_hours: number | null }  // giờ lịch, số nguyên 1 đến 2160; null hoặc bỏ trống là không có hạn
type Workflow = { scope_unit: Ref | null; version_no: number; steps: WorkflowStep[] }

type UnitType = 'COMPANY' | 'BOARD' | 'DEPARTMENT' | 'CENTER' | 'BRANCH' | 'TEAM'
type OrgUnit = { id: string; parent_id: string | null; name: string; unit_type: UnitType
  head: Person | null; head_source: 'ldap' | 'manual' | null }
```

## Endpoint

### Người dùng hiện tại
| Method | Path | Body / query | data |
|---|---|---|---|
| GET | `/me` | | `Person & { is_admin: bool, headed_unit_ids: string[] }` |
| GET | `/me/counts` | | `{ need_my_action, pending_approvals, queue_unclaimed, blocked }` |

### Danh mục và yêu cầu
| Method | Path | Body / query | data |
|---|---|---|---|
| GET | `/catalog` | | `ServiceType[]` (chỉ loại đang mở) |
| GET | `/service-types/:id` | | `ServiceTypeDetail` |
| POST | `/requests` | `{ service_type_id, title, reason, priority, form_data }` | `Detail` (nháp) |
| PATCH | `/requests/:id` | như trên, trừ `service_type_id` | `Detail` |
| POST | `/requests/:id/submit` | | `Detail` |
| POST | `/requests/:id/cancel` | | `Detail` |
| POST | `/requests/preview-approvers` | `{ service_type_id, form_data }` | `StepPreview[]` |
| GET | `/requests` | `scope=mine\|queue_unclaimed\|queue_mine\|queue_all\|queue_done`, `status`, phân trang | `{ items: Summary[], total }` |
| GET | `/requests/:id` | | `Detail` |
| POST | `/requests/:id/comments` | `{ body }` | `Detail` |

### Phê duyệt
| Method | Path | Body | data |
|---|---|---|---|
| GET | `/approvals/pending` | | `{ task_id, request: Summary, step_no, total_steps, activated_at, delegated_from: Person \| null }[]` |
| POST | `/approvals/:taskId/approve` | `{ comment }` | `Detail` |
| POST | `/approvals/:taskId/reject` | `{ comment }` (bắt buộc) | `Detail` |
| POST | `/approvals/:taskId/return` | `{ comment }` (bắt buộc) | `Detail` |

### Uỷ quyền phê duyệt
Mỗi người chỉ uỷ quyền lượt duyệt của chính mình.

| Method | Path | Body | data |
|---|---|---|---|
| GET | `/delegations` | | `{ given: Delegation[], received: Delegation[] }` (`given`: 50 mục mới nhất; `received`: chỉ mục chưa kết thúc) |
| POST | `/delegations` | `{ delegate_id, starts_at?, ends_at, reason? }` | `Delegation` |
| POST | `/delegations/:id/revoke` | | `Delegation` |

- `starts_at` bỏ trống hoặc ở quá khứ là bắt đầu ngay. `ends_at` tối đa 1 năm tới.
- `400`: tự uỷ quyền cho mình, người nhận đã ngừng, thời gian sai, trùng khoảng với uỷ quyền khác của mình. `403`: người nhận tự thu hồi. `404`: không liên quan đến mình. `409`: đã kết thúc hoặc đã thu hồi.
- Uỷ quyền xét lúc bước duyệt được kích hoạt. Lượt duyệt đã tạo không đổi người, cả khi uỷ quyền bắt đầu lẫn khi hết hạn hoặc bị thu hồi.
- Người duyệt gốc vẫn giữ lượt khi người nhận là người yêu cầu, đã ngừng, hoặc ở bước `ALL` đã có lượt khác (một người không được thay hai chữ duyệt).
- Không uỷ quyền bắc cầu. Quản trị chuyển người duyệt (`reassign`) thì đúng người được chọn.
- Người duyệt gốc xem được yêu cầu mà người khác duyệt thay mình. Lịch sử ghi sự kiện `delegated`.

### Xử lý
| Method | Path | Body | data |
|---|---|---|---|
| POST | `/requests/:id/claim` | | `Detail` |
| POST | `/requests/:id/assign` | `{ handler_id }` (trưởng đơn vị xử lý hoặc admin) | `Detail` |
| POST | `/requests/:id/release` | | `Detail` |
| POST | `/requests/:id/resolve` | `{ note }` | `Detail` |
| POST | `/requests/:id/confirm` | | `Detail` (đóng) |
| POST | `/requests/:id/reopen` | `{ note }` | `Detail` |

### Báo cáo
Quyền: `sr:admin` xem mọi đơn vị xử lý; trưởng đơn vị xem đơn vị mình và các đơn vị cấp dưới; người khác nhận `403`.

| Method | Path | Query | data |
|---|---|---|---|
| GET | `/reports/requests` | `from`, `to` (bắt buộc, `YYYY-MM-DD`, ngày Việt Nam, gồm cả hai đầu, tối đa 366 ngày) | `{ from, to, total: Figures, by_unit: (Ref & Figures)[], by_service_type: (Ref & Figures)[] }` |

```ts
type Figures = { total: number; approved: number; avg_approval_seconds: number | null
  resolved: number; avg_handling_seconds: number | null
  with_deadline: number; overdue: number; overdue_rate: number | null }   // tỷ lệ 0..1; null: chưa có gì để đo
```

- Kỳ báo cáo tính theo lần gửi gần nhất (`submitted_at`); không tính nháp chưa gửi. "Đơn vị" là đơn vị xử lý.
- Duyệt: từ lần gửi gần nhất đến khi duyệt xong. Xử lý: từ khi duyệt xong đến lần báo hoàn thành cuối.
- Quá hạn: yêu cầu có ít nhất một bước duyệt, ở bất kỳ vòng nào, quá `due_at` (kể cả bước đang chờ). Tỷ lệ tính trên `with_deadline`, tức các yêu cầu có bước đã đặt hạn. Bước chưa có quyết định vì yêu cầu bị huỷ thì không tính. Khâu xử lý chưa có hạn. Bước được chuyển người duyệt tính theo hạn mới.

### Quản trị
Quyền: `sr:admin` (hoặc super_admin). Trưởng đơn vị cung cấp được sửa loại dịch vụ của đơn vị mình.

| Method | Path | Body / query | data |
|---|---|---|---|
| GET, POST | `/admin/categories` | `{ code, name }` | `Ref[]` / `Ref` |
| GET | `/admin/service-types` | | `(ServiceType & { form_version: number, step_count: number })[]` |
| POST | `/admin/service-types` | `{ code, name, description, category_id, owner_unit_id }` | `ServiceType` |
| PATCH | `/admin/service-types/:id` | `{ name?, description?, category_id?, owner_unit_id?, is_active?, fallback_user_id? }` | `ServiceType` |
| PUT | `/admin/service-types/:id/form` | `{ fields }` (phát hành phiên bản mới) | `ServiceTypeDetail` |
| GET | `/admin/service-types/:id/workflows` | | `{ workflows: Workflow[], fallback: Person \| null }` |
| PUT | `/admin/service-types/:id/workflow` | `{ scope_unit_id: string \| null, steps }` | `Workflow` |
| POST | `/admin/service-types/:id/simulate` | `{ user_id, form_data }` | `StepPreview[]` |
| GET | `/org-units` | | `OrgUnit[]` (phẳng, dựng cây ở FE) |
| GET | `/employees` | `q`, `unit_id` (chỉ người làm việc cho đơn vị đó) | `Person[]` (tối đa 20) |
| GET | `/roles` | | `Ref[]` (lấy từ auth) |
| PUT | `/admin/org-units/:id/head` | `{ user_id: string \| null }` (`null` bỏ gán tay) | `OrgUnit` |
| POST | `/admin/org/sync` | | `{ units, employees, synced_at }` |
| GET | `/admin/requests/blocked` | | `{ request: Summary, step_no, reason }[]` |
| POST | `/admin/requests/:id/reassign` | `{ assignee_id }` | `Detail` |

## Chi tiết hành vi

- `status` ở `GET /requests` nhận một hoặc nhiều giá trị, cách nhau bằng dấu phẩy, và chỉ lọc trong phạm vi của `scope`.
- `scope`: `mine` do tôi tạo; `queue_unclaimed` chờ đơn vị tôi nhận; `queue_mine` tôi đang xử lý; `queue_all` mọi yêu cầu đã duyệt của đơn vị tôi (admin thấy mọi đơn vị); `queue_done` đã xử lý hoặc đã đóng.
- `need_my_action` đếm yêu cầu của tôi đang `returned` hoặc `resolved`. `blocked` chỉ khác 0 với admin.
- Tạo và sửa nháp được thiếu trường bắt buộc; `/submit` mới kiểm đủ. Gửi lỗi thì nháp giữ nguyên. Nháp và yêu cầu bị trả về dùng form mới nhất.
- `events[].action`: `created`, `submitted`, `step_blocked`, `approved`, `returned`, `rejected`, `approval_completed`, `cancelled`, `claimed`, `assigned`, `released`, `resolved`, `confirmed`, `reopened`, `reassigned`, `auto_closed`. Sửa nháp và bình luận không sinh sự kiện.
- `can` không có cờ mở lại: `can.confirm` đúng thì `reopen` cũng được phép.
- `PUT .../workflow` với `scope_unit_id` khác null và `steps` rỗng: xoá luồng riêng của đơn vị. Luồng mặc định không xoá được. Yêu cầu đã gửi giữ luồng cũ.
- Bước có điều kiện mà trường đó để trống thì vẫn chạy (không bỏ qua bước duyệt khi thiếu dữ liệu).
- `fallback_user_id: null` xoá người duyệt dự phòng; không gửi thì giữ nguyên.
- `GET /admin/service-types` chỉ trả loại người gọi được sửa. `GET /service-types/:id` trả cả loại đã đóng cho người được sửa loại đó.
- `/employees`, `/org-units`, `/roles`: mọi người đã đăng nhập.
- `reassign` thay mọi người còn chờ ở bước hiện tại bằng một người; không gán được cho chính người yêu cầu.
- `Idempotency-Key`: gọi lại cùng key và cùng nội dung nhận kết quả cũ; khác nội dung trả `400`; lần trước đang chạy trả `409`.
- `msg` là câu tiếng Việt hiển thị thẳng được, không có tiền tố log.
- `409` ở `/admin/org/sync`: LDAP trả về ít hơn hẳn lần trước, đồng bộ bị chặn để bảo vệ dữ liệu.
- `503`: không gọi được auth hoặc LDAP.

## Giả định đang dùng (người dùng chưa trả lời)

- Phải có người yêu cầu xác nhận hoàn thành; tự đóng sau 3 ngày.
- Phân công cho người khác: chỉ trưởng đơn vị xử lý hoặc admin. Thành viên tự nhận.
- Không duyệt hàng loạt.
- Uỷ quyền không cần cấp trên chấp thuận và chỉ áp dụng cho lượt duyệt mới (Q10).
- Thời hạn duyệt tính theo giờ lịch từ lúc bước được kích hoạt; chuyển người duyệt thì tính lại từ đầu. Nhắc một lần khi đã qua 80% thời gian. Quá hạn chỉ đánh dấu: không chuyển cấp, không đổi người duyệt, không tự duyệt.
- Ngoài đợt này: tệp đính kèm (#23).
