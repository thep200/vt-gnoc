# GNOC: Kế hoạch thiết kế tính năng Yêu cầu dịch vụ

Ngày lập: 31/12/2026. Trạng thái: đã chốt 4 điểm chính (mục 10.1), 24 ticket đã có trên backlog.

## 1. Tóm tắt

- Xây một service Go riêng `service-request`, có database PostgreSQL riêng. Danh tính và quyền lấy từ `auth`.
- Cơ cấu tổ chức (cây đơn vị, trưởng đơn vị) lấy từ LDAP. `auth` đồng bộ về, `service-request` giữ một bản sao để tìm người phê duyệt.
- Người phê duyệt "cấp trên" mặc định là trưởng đơn vị của người yêu cầu. Từng loại dịch vụ vẫn cấu hình khác được.
- MVP gồm cả backend và giao diện web.
- Phê duyệt là engine nhiều bước tự viết trên PostgreSQL. Cấu hình theo từng loại dịch vụ, có thể ghi đè theo đơn vị của người yêu cầu, có đánh phiên bản.
- Kafka phát sự kiện nghiệp vụ qua mẫu outbox. Redis chỉ làm cache và chống gửi trùng, không giữ dữ liệu gốc.
- `auth` hiện chưa đủ cho tính năng này và có hai lỗi phải sửa trước (mục 2).

## 2. Hiện trạng `auth`

Các điểm sau rút ra từ đọc mã nguồn. Đã build được `cmd/http` và `cmd/grpc`, chưa chạy thử service.

| # | Phát hiện | Vị trí | Ảnh hưởng |
|---|---|---|---|
| A1 | `directory.Service` không bao giờ được gán `users`: `NewService` không nhận `UserStore` | `auth/internal/directory/service.go:42` | Tạo, sửa, liệt kê người dùng và tự tạo tài khoản LDAP sẽ gặp nil pointer |
| A2 | Tài khoản tạo từ LDAP được gán mật khẩu mặc định chung; xác thực DB là đường dự phòng; `Login` không kiểm tra `must_change_pass` | `auth/internal/authn/ldap.go`, `auth/internal/authority/service.go` | Sau khi sửa A1, người biết username có thể đăng nhập thay người chưa bật MFA và tự đăng ký TOTP. Với hệ thống phê duyệt, đây là giả mạo người duyệt |
| A3 | `departments` phẳng: không có đơn vị cha, không có trưởng đơn vị; `name` là UNIQUE | `auth/migration/000001_users.up.sql` | Không tìm được cấp trên; không nhập được các phòng trùng tên ở nhiều chi nhánh |
| A4 | `AuthService` (VerifyToken, CheckPermission) đã khai báo trong proto nhưng chưa đăng ký vào gRPC server | `auth/cmd/grpc/main.go` | Service khác chưa gọi được để xác thực |
| A5 | Thuộc tính `department` từ LDAP được đọc rồi bỏ | `auth/internal/authn/ldap.go` | Người dùng mới không có đơn vị |

Ảnh chụp danh bạ Viettel IDC cho thấy: 717 nhân sự, cây đơn vị sâu tối đa khoảng 4 cấp, lãnh đạo thường nằm trong nút con "Lãnh đạo phòng" hoặc "Ban Giám đốc Trung tâm", tên phòng lặp lại giữa các chi nhánh. Vì vậy người đứng đầu phải được **gán tường minh cho đơn vị**, không suy ra từ tên nút.

## 3. Phạm vi

**Trong phạm vi (MVP):** danh mục và loại dịch vụ, form động, cấu hình luồng phê duyệt và người phê duyệt, tự tìm cấp trên, tạo và duyệt yêu cầu, đơn vị xử lý tiếp nhận và hoàn thành, thông báo, lịch sử thao tác, đồng bộ tổ chức từ LDAP, API REST, giao diện web (người yêu cầu, người duyệt, người xử lý, quản trị).

**Giai đoạn sau:** uỷ quyền khi vắng mặt, SLA và chuyển cấp, tệp đính kèm, báo cáo.

**Ngoài phạm vi:** trình vẽ quy trình kéo thả (BPMN), ký số, chi phí và ngân sách, ứng dụng di động, tích hợp tự động thực thi yêu cầu (cấp máy ảo, mở quyền).

## 4. Yêu cầu

### 4.1 Vai trò

| Vai trò | Việc làm |
|---|---|
| Người yêu cầu | Tạo, gửi, sửa khi bị trả lại, huỷ, theo dõi |
| Người phê duyệt | Duyệt, từ chối, trả lại, ghi ý kiến |
| Người xử lý | Thuộc đơn vị cung cấp dịch vụ: nhận, xử lý, đóng |
| Quản trị dịch vụ | Cấu hình loại dịch vụ, form, luồng của đơn vị mình |
| Quản trị hệ thống | Cây tổ chức, phân quyền, xử lý yêu cầu bị kẹt |

### 4.2 Yêu cầu chức năng

| Mã | Yêu cầu | Ưu tiên |
|---|---|---|
| FR-01 | Danh mục dịch vụ nhiều phòng ban; mỗi loại dịch vụ có một đơn vị cung cấp | Must |
| FR-02 | Form động theo loại dịch vụ, kiểm tra dữ liệu ở server, có phiên bản | Must |
| FR-03 | Luồng phê duyệt nhiều bước, mỗi bước một hoặc nhiều người, chế độ ANY hoặc ALL | Must |
| FR-04 | Cấu hình người phê duyệt theo loại dịch vụ: cấp trên, người cụ thể, trưởng một đơn vị, vai trò | Must |
| FR-05 | Ghi đè luồng theo đơn vị của người yêu cầu (đơn vị gần nhất thắng) | Should |
| FR-06 | Tự tìm người phê duyệt là cấp trên; không tự duyệt yêu cầu của mình | Must |
| FR-07 | Bước có điều kiện theo dữ liệu form (ví dụ số lượng > 10 thì thêm cấp duyệt) | Should |
| FR-08 | Xem trước chuỗi phê duyệt trước khi gửi | Should |
| FR-09 | Lưu nháp, gửi, duyệt, từ chối, trả lại, gửi lại, huỷ | Must |
| FR-10 | Đổi cấu hình không ảnh hưởng yêu cầu đang chạy | Must |
| FR-11 | Hộp "chờ tôi duyệt", "yêu cầu của tôi", "hàng đợi của đơn vị" | Must |
| FR-12 | Phân công người xử lý, cập nhật tiến độ, đóng yêu cầu | Must |
| FR-13 | Bình luận và lịch sử thao tác không sửa được | Must |
| FR-14 | Thông báo khi đến lượt duyệt, có kết quả, được phân công | Must |
| FR-15 | Quản trị viên chuyển người duyệt khi nghỉ việc hoặc không tìm được người | Must |
| FR-16 | Uỷ quyền phê duyệt theo khoảng thời gian | Should |
| FR-17 | SLA từng bước, nhắc trước hạn và đánh dấu quá hạn | Should |
| FR-18 | Tệp đính kèm | Should |
| FR-19 | Báo cáo số lượng, thời gian xử lý, tỷ lệ quá hạn | Could |
| FR-20 | Đồng bộ cây đơn vị, người dùng, trưởng đơn vị từ LDAP | Must |
| FR-21 | Giao diện web: tạo, theo dõi, phê duyệt, xử lý yêu cầu | Must |
| FR-22 | Giao diện web quản trị: loại dịch vụ, form, luồng duyệt, trưởng đơn vị còn thiếu | Must |

### 4.3 Yêu cầu phi chức năng

- Thao tác duyệt an toàn khi nhiều người bấm cùng lúc: khoá dòng `requests` và kiểm tra `version`.
- API tạo và duyệt nhận `Idempotency-Key`.
- Không mất sự kiện khi Kafka ngừng: ghi outbox cùng transaction với nghiệp vụ.
- Phân quyền dữ liệu: chỉ người yêu cầu, người duyệt, người xử lý, quản trị của đơn vị liên quan xem được yêu cầu.
- Quy mô khoảng 700 đến vài nghìn người dùng: một PostgreSQL là đủ, không cần chia shard hay phân vùng.

## 5. Cơ chế phê duyệt

### 5.1 Loại quy tắc chọn người duyệt

| `rule_type` | Ý nghĩa | Tham số |
|---|---|---|
| `SUPERIOR` | Cấp trên thứ N của người yêu cầu | `level_offset` (0 là gần nhất) |
| `SUPERIOR_AT_TYPE` | Người đứng đầu đơn vị loại X trên nhánh của người yêu cầu | `unit_type` (ví dụ `CENTER`) |
| `UNIT_HEAD` | Người đứng đầu một đơn vị chỉ định (ví dụ Phòng Tài chính kế toán) | `unit_id` |
| `USER` | Người cụ thể | `user_id` |
| `ROLE` | Mọi người có vai trò trong `auth` | `role_id` |

Một bước có thể có nhiều quy tắc; tập người duyệt là hợp của các quy tắc, loại trùng.

Luồng mặc định khi tạo loại dịch vụ mới: một bước `SUPERIOR` với `level_offset = 0`, tức trưởng đơn vị của người yêu cầu.

### 5.2 Thuật toán tìm cấp trên

1. Lấy đơn vị chính của người yêu cầu, lập chuỗi từ đơn vị đó lên gốc.
2. Giữ các đơn vị có người đứng đầu đang hiệu lực và **không phải người yêu cầu**.
3. Loại người trùng liên tiếp (một người đứng đầu cả đơn vị cha và con).
4. Chọn phần tử thứ `level_offset`.
5. Áp dụng uỷ quyền nếu người đó đang vắng.
6. Không còn ai (ví dụ Tổng Giám đốc tự gửi): dùng nhóm dự phòng của loại dịch vụ. Nếu cũng không có, bước chuyển sang `BLOCKED` và báo quản trị. Không bao giờ tự động duyệt.

Ví dụ: nhân viên thuộc "BU Cloud Storage" trong "Trung tâm Dịch vụ Cloud Toàn cầu". `level_offset = 0` là trưởng BU, `level_offset = 1` là Giám đốc Trung tâm. Nếu chính trưởng BU gửi yêu cầu thì `level_offset = 0` tự nhảy lên Giám đốc Trung tâm.

### 5.3 Thời điểm chốt

- Khi gửi: chốt phiên bản form, phiên bản luồng, đơn vị người yêu cầu, và sinh các bước (snapshot). Bước không thoả điều kiện được ghi `SKIPPED`.
- Khi một bước được kích hoạt: mới tìm người duyệt và sinh `approval_tasks`, để phản ánh thay đổi nhân sự gần nhất.
- Gửi lại sau khi bị trả: tăng `round`, chạy lại từ bước đầu, giữ nguyên lịch sử vòng trước.

## 6. Kiến trúc giải pháp

```mermaid
flowchart LR
    UI[Web SPA] -->|REST| SR[service-request API]
    LDAP[(LDAP)] --> LSYNC[LDAP sync worker của auth]
    LSYNC --> ADB
    UI -->|đăng nhập| AUTH[auth]
    SR -->|gRPC VerifyToken, CheckPermission| AUTH
    AUTH --> ADB[(PostgreSQL auth_svc)]
    SR --> SDB[(PostgreSQL service_request)]
    SR --> R[(Redis)]
    SDB --> RELAY[outbox relay]
    ADB --> ARELAY[outbox relay của auth]
    RELAY -->|sr.request.events.v1| K{{Kafka}}
    ARELAY -->|directory.org.events.v1| K
    K --> ORG[org sync worker]
    ORG --> SDB
    K --> NOTI[notification worker]
    NOTI --> CH[Email / chat nội bộ]
    SCH[SLA scheduler] --> SDB
```

| Quyết định | Chọn | Lý do | Phương án đã cân nhắc |
|---|---|---|---|
| Ranh giới service | Service riêng, database riêng | Vòng đời khác `auth`, không làm phình service xác thực | Gộp vào `auth` |
| Nguồn cơ cấu tổ chức | LDAP là nguồn, `auth` đồng bộ định kỳ, `service-request` giữ bản sao | Đúng quyết định; duyệt vẫn chạy khi LDAP tạm lỗi | Đọc LDAP mỗi lần tìm người duyệt; nhập tay |
| Dữ liệu LDAP thiếu | Cho gán tay trưởng đơn vị, không bị đồng bộ ghi đè | Yêu cầu không bị kẹt vì thiếu dữ liệu | Chờ sửa LDAP |
| Xác thực token | Gọi `auth` qua gRPC | `auth` có kiểm tra thu hồi token; chỉ kiểm chữ ký tại chỗ sẽ bỏ qua bước này | Xác minh JWT cục bộ |
| Engine phê duyệt | Tự viết, máy trạng thái trên PostgreSQL | Luồng tuần tự đơn giản, đúng ràng buộc công nghệ | Temporal, Camunda (thêm hạ tầng) |
| Đồng bộ tổ chức | Sự kiện Kafka, thêm đối soát toàn bộ hằng ngày | Bù được sự kiện bị sót | Chỉ sự kiện |

Cấu trúc mã đề xuất, theo cách tổ chức của `auth`: `cmd/{http,worker}`, `internal/{catalog,workflow,approver,request,org,notify,outbox,transport}`, `migration/`, `gen/db` (sqlc), Fiber v3, pgx. Giao diện web là SPA Vue.js riêng trong thư mục `web/` (Vue 3, Vite, TypeScript). Màn hình được thiết kế trên Google Stitch trước khi code.

**Đồng bộ LDAP:** LDAP không phát sự kiện, nên `auth` quét định kỳ, so khác biệt rồi ghi outbox. Số bản ghi giảm bất thường thì dừng, không ghi. Mã hiện tại lọc theo `inetOrgPerson` và đọc thuộc tính `department`, còn cây đơn vị và trưởng đơn vị nằm ở đâu trong LDAP thì chưa biết (ticket #1).

**Redis:** cache danh mục và luồng đã publish, cache kết quả verify token trong thời gian rất ngắn (vài giây, đổi lại token vừa thu hồi còn hiệu lực trong khoảng đó), khoá `Idempotency-Key`.

**Kafka:** `sr.request.events.v1` (key là `request_id` để giữ thứ tự), `directory.org.events.v1` (key là `unit_id` hoặc `user_id`). Consumer phải idempotent qua bảng `processed_events`.

### 6.1 API chính

| Nhóm | Endpoint |
|---|---|
| Danh mục | `GET /api/v1/catalog`, `GET /api/v1/service-types/:id` |
| Yêu cầu | `POST /api/v1/requests`, `PATCH /:id`, `POST /:id/submit`, `POST /:id/cancel`, `GET /api/v1/requests`, `GET /:id` |
| Xem trước | `POST /api/v1/requests/preview-approvers` |
| Phê duyệt | `GET /api/v1/approvals/pending`, `POST /api/v1/approvals/:taskId/{approve,reject,return}` |
| Xử lý | `POST /api/v1/requests/:id/{assign,start,resolve,close}` |
| Cấu hình | `/api/v1/admin/{categories,service-types,forms,workflows,delegations}` |
| Tra cứu cho giao diện | `GET /api/v1/org-units`, `GET /api/v1/employees` |

## 7. Thiết kế cơ sở dữ liệu

Quy ước: khoá do service sinh dùng `uuid` (UUIDv7); khoá lấy từ `auth` giữ `varchar`; thời gian dùng `timestamptz`; trạng thái dùng `varchar` kèm `CHECK`.

### 7.1 Danh mục, form, luồng phê duyệt

```mermaid
erDiagram
    service_categories ||--o{ service_types : contains
    org_units ||--o{ service_types : provides
    service_types ||--o{ form_versions : has
    service_types ||--o{ workflows : has
    org_units |o--o{ workflows : "scope override"
    workflows ||--o{ workflow_steps : has
    workflow_steps ||--o{ step_approver_rules : has

    service_categories {
        uuid id PK
        varchar code UK
        varchar name
        int sort_order
        boolean is_active
    }
    service_types {
        uuid id PK
        uuid category_id FK
        varchar owner_unit_id FK
        varchar code UK
        varchar name
        text description
        varchar fallback_role_id
        boolean is_active
    }
    form_versions {
        uuid id PK
        uuid service_type_id FK
        int version_no
        jsonb schema
        varchar status "draft, published, retired"
        timestamptz published_at
    }
    workflows {
        uuid id PK
        uuid service_type_id FK
        varchar scope_unit_id FK "null = mặc định"
        int version_no
        varchar status "draft, published, retired"
        varchar created_by
    }
    workflow_steps {
        uuid id PK
        uuid workflow_id FK
        int step_no
        varchar name
        varchar mode "ANY, ALL"
        jsonb condition
        int sla_hours
    }
    step_approver_rules {
        uuid id PK
        uuid step_id FK
        varchar rule_type
        int level_offset
        varchar unit_type
        varchar unit_id FK
        varchar user_id FK
        varchar role_id
    }
    org_units {
        varchar id PK
        varchar name
    }
```

### 7.2 Yêu cầu và phê duyệt

```mermaid
erDiagram
    service_types ||--o{ requests : "instance of"
    form_versions ||--o{ requests : uses
    workflows ||--o{ requests : follows
    requests ||--o{ request_steps : has
    request_steps ||--o{ approval_tasks : has
    requests ||--o{ request_comments : has
    requests ||--o{ request_attachments : has
    requests ||--o{ request_events : audits
    employees ||--o{ requests : creates
    employees ||--o{ approval_tasks : assigned
    employees ||--o{ delegations : delegates

    requests {
        uuid id PK
        varchar code UK "SR-2027-000001"
        uuid service_type_id FK
        uuid form_version_id FK
        uuid workflow_id FK
        varchar requester_id FK
        varchar requester_unit_id FK
        varchar handling_unit_id FK
        varchar handler_id FK
        varchar title
        jsonb form_data
        varchar status
        varchar priority
        int round
        int current_step_no
        int version "optimistic lock"
        timestamptz submitted_at
        timestamptz completed_at
        timestamptz created_at
        timestamptz updated_at
    }
    request_steps {
        uuid id PK
        uuid request_id FK
        int round
        int step_no
        varchar name
        varchar mode
        jsonb rules_snapshot
        varchar status "WAITING, ACTIVE, APPROVED, REJECTED, RETURNED, SKIPPED, BLOCKED"
        timestamptz activated_at
        timestamptz due_at
    }
    approval_tasks {
        uuid id PK
        uuid request_step_id FK
        varchar assignee_id FK
        varchar delegated_from_id FK
        varchar resolved_by
        varchar status "PENDING, APPROVED, REJECTED, RETURNED, CANCELLED"
        text comment
        timestamptz acted_at
    }
    delegations {
        uuid id PK
        varchar delegator_id FK
        varchar delegate_id FK
        uuid service_type_id FK "null = tất cả"
        timestamptz starts_at
        timestamptz ends_at
    }
    request_comments {
        uuid id PK
        uuid request_id FK
        varchar author_id FK
        text body
        timestamptz created_at
    }
    request_attachments {
        uuid id PK
        uuid request_id FK
        varchar file_name
        varchar object_key
        bigint size_bytes
        varchar uploaded_by
    }
    request_events {
        bigint id PK
        uuid request_id FK
        varchar actor_id
        varchar action
        jsonb payload
        timestamptz created_at
    }
```

### 7.3 Bản sao tổ chức và bảng hạ tầng

```mermaid
erDiagram
    org_units |o--o{ org_units : "parent of"
    org_units ||--o{ employees : "primary unit"
    org_units ||--o{ unit_managers : "managed by"
    employees ||--o{ unit_managers : holds

    org_units {
        varchar id PK
        varchar parent_id FK
        varchar code UK
        varchar name
        varchar unit_type "COMPANY, BOARD, DEPARTMENT, CENTER, BRANCH, TEAM"
        boolean is_active
        timestamptz synced_at
    }
    employees {
        varchar user_id PK
        varchar username UK
        varchar full_name
        varchar email
        varchar position_title
        varchar primary_unit_id FK
        boolean is_active
        timestamptz synced_at
    }
    unit_managers {
        uuid id PK
        varchar unit_id FK
        varchar user_id FK
        varchar role "HEAD, DEPUTY"
        boolean is_acting
        timestamptz valid_from
        timestamptz valid_to
    }
    outbox_events {
        uuid id PK
        varchar topic
        varchar message_key
        jsonb payload
        timestamptz created_at
        timestamptz published_at
    }
    processed_events {
        varchar consumer PK
        uuid event_id PK
        timestamptz processed_at
    }
```

### 7.4 Ràng buộc và chỉ mục quan trọng

```sql
-- One published workflow per service type and scope
CREATE UNIQUE INDEX uq_workflow_published ON workflows (service_type_id, COALESCE(scope_unit_id, ''))
    WHERE status = 'published';

-- One active head per unit
CREATE UNIQUE INDEX uq_unit_head ON unit_managers (unit_id)
    WHERE role = 'HEAD' AND valid_to IS NULL;

CREATE UNIQUE INDEX uq_request_step ON request_steps (request_id, round, step_no);
CREATE UNIQUE INDEX uq_task_assignee ON approval_tasks (request_step_id, assignee_id);
CREATE INDEX idx_task_pending ON approval_tasks (assignee_id) WHERE status = 'PENDING';
CREATE INDEX idx_requests_requester ON requests (requester_id, created_at DESC);
CREATE INDEX idx_requests_queue ON requests (handling_unit_id, status);
CREATE INDEX idx_outbox_unpublished ON outbox_events (created_at) WHERE published_at IS NULL;
```

### 7.5 Thay đổi ở `auth`

| Bảng | Thay đổi |
|---|---|
| `departments` | Thêm `code` (UNIQUE), `parent_id`, `unit_type`, `is_active`, `external_id` (định danh trên LDAP), `source`; bỏ UNIQUE trên `name`, thay bằng UNIQUE `(parent_id, name)` |
| `user_departments` | Thêm `is_primary`, `position_title`; mỗi người đúng một đơn vị chính |
| `department_managers` (mới) | `department_id`, `user_id`, `role`, `is_acting`, `valid_from`, `valid_to`, `source` (`ldap` hoặc `manual`) |
| `users` | Thêm `source`, `external_id` để phân biệt tài khoản LDAP |
| `directory_sync_runs` (mới) | Lịch sử đồng bộ: thời gian, số thêm, sửa, ngừng, lỗi |
| `outbox_events` (mới) | Phát sự kiện thay đổi tổ chức |

## 8. Vòng đời yêu cầu

```mermaid
stateDiagram-v2
    [*] --> DRAFT
    DRAFT --> PENDING_APPROVAL: gửi
    DRAFT --> CANCELLED: huỷ
    PENDING_APPROVAL --> APPROVED: bước cuối được duyệt
    PENDING_APPROVAL --> REJECTED: từ chối
    PENDING_APPROVAL --> RETURNED: trả lại
    PENDING_APPROVAL --> CANCELLED: người yêu cầu huỷ
    RETURNED --> PENDING_APPROVAL: gửi lại
    RETURNED --> CANCELLED: huỷ
    APPROVED --> IN_PROGRESS: người xử lý nhận
    IN_PROGRESS --> RESOLVED: xử lý xong
    RESOLVED --> CLOSED: xác nhận hoặc hết hạn chờ
    RESOLVED --> IN_PROGRESS: chưa đạt
    REJECTED --> [*]
    CANCELLED --> [*]
    CLOSED --> [*]
```

```mermaid
sequenceDiagram
    participant U as Người yêu cầu
    participant S as service-request
    participant D as PostgreSQL
    participant K as Kafka
    participant A as Người duyệt
    U->>S: submit (Idempotency-Key)
    S->>D: TX: snapshot bước, tìm người duyệt bước 1, ghi task, event, outbox
    S-->>U: PENDING_APPROVAL
    D->>K: relay phát request.submitted
    K-->>A: notification worker gửi thông báo
    A->>S: approve
    S->>D: TX: khoá request, cập nhật task, chuyển bước, ghi event, outbox
    S-->>A: kết quả
```

## 9. Kế hoạch ticket

Thứ tự xếp theo rủi ro trước, giá trị sau. Mục tiêu và tiêu chí nghiệm thu của từng ticket nằm trên backlog. Bắt đầu ngay được: #1, #2, #3, #6. Các ticket còn lại đang chờ ticket phụ thuộc.

### Đợt 0: Nền tảng

| Backlog | Ticket | Chờ | Câu hỏi mở |
|---|---|---|---|
| #1 | T-01 Khảo sát dữ liệu tổ chức trên LDAP |  | Q4, Q16, Q18 |
| #2 | T-02 Gắn `UserStore` vào `directory.Service` (A1) |  |  |
| #3 | T-03 Chặn đăng nhập bằng mật khẩu mặc định (A2), phát hành cùng #2 |  | Q9 |
| #4 | T-04 Cây tổ chức và trưởng đơn vị trong `auth` | #1, #2 | Q3, Q18 |
| #5 | T-05 Đồng bộ tổ chức từ LDAP vào `auth` | #4 |  |
| #6 | T-06 Đăng ký `AuthService` trên gRPC |  |  |
| #7 | T-07 Khung service `service-request` | #6 |  |
| #8 | T-08 Khung giao diện web và đăng nhập | #2 | Q17 |

### Đợt 1: MVP

| Backlog | Ticket | Chờ | Câu hỏi mở |
|---|---|---|---|
| #9 | T-09 Đồng bộ tổ chức sang `service-request` | #5, #7 |  |
| #10 | T-10 Danh mục, loại dịch vụ và form động | #7 | Q7 |
| #11 | T-11 Cấu hình luồng và người phê duyệt | #10 |  |
| #12 | T-12 Tìm người phê duyệt và xem trước | #9, #11 | Q4 |
| #13 | T-13 Tạo và gửi yêu cầu | #12 |  |
| #14 | T-14 Duyệt, từ chối, trả lại | #13 | Q3, Q5 |
| #15 | T-15 Xử lý yêu cầu sau phê duyệt | #14 | Q8 |
| #16 | T-16 Outbox, Kafka, thông báo | #14 | Q6 |
| #17 | T-17 Công cụ quản trị cho yêu cầu bị kẹt | #14 |  |
| #18 | T-18 Web: màn hình người yêu cầu | #8, #13 |  |
| #19 | T-19 Web: màn hình phê duyệt và xử lý | #8, #15 |  |
| #20 | T-20 Web: màn hình quản trị | #8, #11, #17 | Q7 |

### Đợt 2: Sau MVP

| Backlog | Ticket | Chờ | Câu hỏi mở |
|---|---|---|---|
| #21 | T-21 Uỷ quyền phê duyệt | #14 | Q10 |
| #22 | T-22 SLA, nhắc hạn, chuyển cấp | #16 | Q11 |
| #23 | T-23 Tệp đính kèm | #13 | Q12 |
| #24 | T-24 Báo cáo | #15 | Q13 |

## 10. Câu hỏi

### 10.1 Đã chốt (31/12/2026)

| Mã | Câu hỏi | Quyết định |
|---|---|---|
| Q1 | Cây phòng ban và trưởng đơn vị lấy từ đâu? | LDAP |
| Q2 | "Người phê duyệt là cấp trên của phòng" là ai? | Trưởng đơn vị |
| Q14 | MVP có giao diện web không? | Có |
| Q17 | Công nghệ giao diện web? | Vue.js |
| Q11 | Thời hạn SLA tính theo giờ làm việc và ngày lễ? | Giờ lịch |
| | Quá hạn duyệt thì cấp trên làm gì? | Không làm gì: chỉ nhắc trước hạn và đánh dấu quá hạn, không chuyển cấp |
| Q4 | Người thuộc nhiều đơn vị thì duyệt theo đơn vị nào? | Hiện mỗi người thuộc một đơn vị; DB vẫn thiết kế cho nhiều đơn vị để không phải sửa lại |
| Q18 | LDAP thiếu trưởng đơn vị thì có được gán tay trong GNOC không? | Có, giá trị gán tay được ưu tiên |
| | Đưa ticket lên backlog? | Cả 3 đợt |
| | Tổ chức mã nguồn `service-request`? | Giữ trong repo `gnoc`, thư mục và module Go riêng cạnh `auth` |

Giả định kèm theo Q2: trưởng đơn vị tự gửi yêu cầu thì người duyệt là trưởng đơn vị cấp trên.

### 10.2 Còn mở

Cột "Giả định" là phương án thiết kế đang dùng nếu chưa có câu trả lời.

| Mã | Câu hỏi | Ảnh hưởng | Giả định |
|---|---|---|---|
| Q16 | LDAP lưu cây đơn vị, trưởng đơn vị, chức vụ ở đâu (OU, `manager`, `title`, `departmentNumber`)? Có tài khoản chỉ đọc không? | Làm được đồng bộ hay không | OU là đơn vị; trưởng suy ra từ `manager` hoặc chức vụ |
| Q3 | Phó phòng có được duyệt thay không? | `unit_managers`, quy tắc | Chỉ người đứng đầu; phó duyệt khi được uỷ quyền |
| Q5 | Cùng một người ở hai bước thì có tự bỏ qua bước sau không? | Engine | Không bỏ qua |
| Q6 | Kênh thông báo: email, chat nội bộ, SMS? Duyệt ngay từ thông báo? | #16 | Email, không duyệt từ email |
| Q7 | Ai được cấu hình loại dịch vụ: quản trị chung hay từng phòng tự quản? | Phân quyền | Từng phòng tự quản loại của mình |
| Q8 | Sau khi duyệt, có cần người yêu cầu xác nhận hoàn thành? Tự đóng sau bao lâu? | Vòng đời | Có xác nhận, tự đóng sau 3 ngày |
| Q9 | Có cần giữ đăng nhập mật khẩu nội bộ, hay chỉ LDAP và tài khoản quản trị? | #3 | Chỉ tài khoản tạo tại chỗ dùng mật khẩu DB |
| Q10 | Uỷ quyền có cần cấp trên chấp thuận? Áp dụng cho task đang chờ không? | #21 | Không cần; chỉ task mới |
| Q12 | Lưu tệp ở đâu (MinIO, S3)? Dung lượng tối đa? | Thêm hạ tầng ngoài 4 công nghệ đã nêu | MinIO, 20 MB |
| Q13 | Cần báo cáo nào và ai xem? | #24 | Theo đơn vị cung cấp |
| Q15 | Có phải chuyển dữ liệu từ quy trình hay công cụ yêu cầu hiện tại không? Loại dịch vụ nào làm thử đầu tiên? | Phạm vi thí điểm | Không chuyển dữ liệu |

## 11. Rủi ro

| Rủi ro | Giảm thiểu |
|---|---|
| Dữ liệu người đứng đầu sai hoặc thiếu làm yêu cầu đi nhầm người | Báo cáo đơn vị thiếu trưởng trước khi mở dùng; xem trước chuỗi duyệt; trạng thái `BLOCKED` |
| LDAP không có cây đơn vị hoặc trưởng đơn vị (rủi ro lớn nhất) | Làm khảo sát #1 trước; phương án gán tay |
| Đồng bộ LDAP lỗi làm ngừng hàng loạt người dùng | Ngưỡng dừng khi số bản ghi giảm bất thường; không xoá cứng |
| Giả mạo người duyệt qua mật khẩu mặc định | #3 xong trước khi phát hành |
| Cấu hình luồng phức tạp, phòng ban không tự làm được | Cung cấp vài mẫu luồng; chỉ tuần tự, không rẽ nhánh song song |
| Thí điểm quá rộng | Chọn 1 đến 2 loại dịch vụ của một phòng làm trước |
