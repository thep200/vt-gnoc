package request

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/catalog"
	"service-request/internal/database"
	"service-request/internal/delegation"
	"service-request/internal/form"
	"service-request/internal/org"
	"service-request/internal/workflow"

	"github.com/google/uuid"
)

const (
	PriorityNormal = "normal"
	PriorityUrgent = "urgent"

	maxTitle = 200
	maxText  = 5000
)

type Actor = catalog.Actor

type Service struct {
	db *database.DB
}

func NewService(database *database.DB) *Service { return &Service{db: database} }

type Input struct {
	ServiceTypeID string         `json:"service_type_id"`
	Title         string         `json:"title"`
	Reason        string         `json:"reason"`
	Priority      string         `json:"priority"`
	FormData      map[string]any `json:"form_data"`
}

// Create saves a draft.
func (s *Service) Create(ctx context.Context, actor Actor, in Input) (*Detail, error) {
	var out *Detail
	err := s.db.WithTx(ctx, func(q *db.Queries) error {
		dir, err := org.Load(ctx, q)
		if err != nil {
			return err
		}
		st, err := activeServiceType(ctx, q, in.ServiceTypeID)
		if err != nil {
			return err
		}
		content, err := readContent(ctx, q, st.ID, in, false)
		if err != nil {
			return err
		}
		requester, _ := dir.Employee(actor.ID)
		row, err := q.InsertRequest(ctx, db.InsertRequestParams{
			ID: newID(), ServiceTypeID: st.ID, FormVersionID: content.formID,
			RequesterID: actor.ID, RequesterUnitID: optional(requester.UnitID), HandlingUnitID: st.OwnerUnitID,
			Title: content.title, Reason: content.reason, Priority: content.priority, FormData: content.raw,
		})
		if err != nil {
			return err
		}
		t := &txn{ctx: ctx, q: q, dir: dir, actor: actor, req: row}
		if err := t.event("created", ""); err != nil {
			return err
		}
		out, err = t.detail()
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Update edits a draft or a returned request.
func (s *Service) Update(ctx context.Context, actor Actor, id string, in Input) (*Detail, error) {
	return s.change(ctx, actor, id, actEdit, func(t *txn) error {
		if err := t.requireRequester(); err != nil {
			return err
		}
		content, err := readContent(ctx, t.q, t.req.ServiceTypeID, in, false)
		if err != nil {
			return err
		}
		t.setContent(content)
		return nil
	})
}

// Submit pins the form and workflow versions and starts the first approval step.
func (s *Service) Submit(ctx context.Context, actor Actor, id string) (*Detail, error) {
	return s.change(ctx, actor, id, actSubmit, func(t *txn) error {
		if err := t.requireRequester(); err != nil {
			return err
		}
		st, err := activeServiceType(ctx, t.q, t.req.ServiceTypeID)
		if err != nil {
			return err
		}
		var data map[string]any
		if err := json.Unmarshal(t.req.FormData, &data); err != nil {
			return err
		}
		content, err := readContent(ctx, t.q, st.ID, Input{
			Title: t.req.Title, Reason: t.req.Reason, Priority: t.req.Priority, FormData: data,
		}, true)
		if err != nil {
			return err
		}
		requester, _ := t.dir.Employee(actor.ID)
		flow, steps, err := pickWorkflow(ctx, t.q, t.dir, st.ID, requester.UnitID)
		if err != nil {
			return err
		}

		now := time.Now()
		t.setContent(content)
		t.req.WorkflowID = &flow.ID
		t.req.RequesterUnitID = optional(requester.UnitID)
		t.req.HandlingUnitID = st.OwnerUnitID
		t.req.Round++
		t.req.SubmittedAt = &now

		runs := false
		for i, step := range steps {
			status := "skipped"
			if step.Applies(content.data) {
				status, runs = "waiting", true
			}
			rules, err := json.Marshal(step.Rules)
			if err != nil {
				return err
			}
			if err := t.q.InsertStep(ctx, db.InsertStepParams{
				ID: newID(), RequestID: t.req.ID, Round: t.req.Round, StepNo: int32(i + 1),
				Name: step.Name, Mode: step.Mode, Rules: rules, Status: status, SlaHours: step.SLAHours,
			}); err != nil {
				return err
			}
		}
		// Publishing requires an unconditional step; never let a request through without one.
		if !runs {
			return apperr.Invalid("Luồng duyệt của dịch vụ không có bước nào áp dụng, hãy báo quản trị")
		}
		if err := t.event("submitted", ""); err != nil {
			return err
		}
		return t.activateNext()
	})
}

func (s *Service) Cancel(ctx context.Context, actor Actor, id string) (*Detail, error) {
	return s.change(ctx, actor, id, actCancel, func(t *txn) error {
		if err := t.requireRequester(); err != nil {
			return err
		}
		step, err := t.openStep()
		if err != nil {
			return err
		}
		var waiting []string
		if step != nil {
			if waiting, err = t.pendingAssignees(step.ID); err != nil {
				return err
			}
			if err := t.closeStep(step.ID, "skipped"); err != nil {
				return err
			}
		}
		if err := t.event("cancelled", ""); err != nil {
			return err
		}
		return t.notify("request.cancelled", waiting, "")
	})
}

// Preview shows who would approve a request with this data.
func (s *Service) Preview(ctx context.Context, requesterID, serviceTypeID string, data map[string]any, includeClosed bool) ([]StepPreview, error) {
	q := s.db.Queries
	st, err := q.GetServiceType(ctx, serviceTypeID)
	if database.IsNotFound(err) || (err == nil && !st.IsActive && !includeClosed) {
		return nil, apperr.NotFound("loại dịch vụ")
	}
	if err != nil {
		return nil, err
	}
	dir, err := org.Load(ctx, q)
	if err != nil {
		return nil, err
	}
	if !dir.IsActive(requesterID) {
		return nil, apperr.Invalid("Người yêu cầu không tồn tại hoặc đã ngừng")
	}
	content, err := readContent(ctx, q, st.ID, Input{FormData: data}, false)
	if err != nil {
		return nil, err
	}
	requester, _ := dir.Employee(requesterID)
	_, steps, err := pickWorkflow(ctx, q, dir, st.ID, requester.UnitID)
	if err != nil {
		return nil, err
	}
	delegates, err := delegation.Active(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]StepPreview, 0, len(steps))
	for i, step := range steps {
		p := StepPreview{StepNo: i + 1, Name: step.Name, Mode: step.Mode, Approvers: []Approver{}}
		if p.Skipped = !step.Applies(content.data); !p.Skipped {
			approvers := workflow.Resolve(dir, step.Mode, step.Rules, workflow.Subject{
				RequesterID: requesterID, UnitID: requester.UnitID, FallbackID: deref(st.FallbackUserID),
			})
			for _, a := range workflow.Assign(dir, step.Mode, approvers, delegates, requesterID) {
				p.Approvers = append(p.Approvers, Approver{Person: dir.Person(a.UserID), DelegatedFrom: dir.PersonOrNil(&a.ForID)})
			}
			p.Blocked = len(p.Approvers) == 0
		}
		out = append(out, p)
	}
	return out, nil
}

// Comment adds a remark; everyone who sees the request may.
func (s *Service) Comment(ctx context.Context, actor Actor, id, body string) (*Detail, error) {
	body, err := requiredText(body, "Nội dung bình luận")
	if err != nil {
		return nil, err
	}
	return s.read(ctx, actor, id, func(t *txn) error {
		return t.q.InsertComment(ctx, db.InsertCommentParams{RequestID: id, AuthorID: actor.ID, Body: body})
	})
}

func (s *Service) Get(ctx context.Context, actor Actor, id string) (*Detail, error) {
	return s.read(ctx, actor, id, func(*txn) error { return nil })
}

// read runs fn for someone allowed to see the request, without changing its state.
func (s *Service) read(ctx context.Context, actor Actor, id string, fn func(*txn) error) (*Detail, error) {
	var out *Detail
	err := s.db.WithTx(ctx, func(q *db.Queries) error {
		row, err := q.GetRequest(ctx, id)
		if database.IsNotFound(err) {
			return apperr.NotFound("yêu cầu")
		}
		if err != nil {
			return err
		}
		dir, err := org.Load(ctx, q)
		if err != nil {
			return err
		}
		t := &txn{ctx: ctx, q: q, dir: dir, actor: actor, req: row}
		if err := t.requireViewer(); err != nil {
			return err
		}
		if err := fn(t); err != nil {
			return err
		}
		out, err = t.detail()
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// change locks the request, checks that the action fits its status, runs fn and
// saves the new status. fn may move the status further, never back.
func (s *Service) change(ctx context.Context, actor Actor, id string, a action, fn func(*txn) error) (*Detail, error) {
	return s.changeAs(ctx, actor, false, id, a, fn)
}

func (s *Service) changeAsSystem(ctx context.Context, id string, a action, fn func(*txn) error) (*Detail, error) {
	return s.changeAs(ctx, Actor{}, true, id, a, fn)
}

func (s *Service) changeAs(ctx context.Context, actor Actor, system bool, id string, a action, fn func(*txn) error) (*Detail, error) {
	var out *Detail
	err := s.db.WithTx(ctx, func(q *db.Queries) error {
		row, err := q.LockRequest(ctx, id)
		if database.IsNotFound(err) {
			return apperr.NotFound("yêu cầu")
		}
		if err != nil {
			return err
		}
		dir, err := org.Load(ctx, q)
		if err != nil {
			return err
		}
		t := &txn{ctx: ctx, q: q, dir: dir, actor: actor, req: row}
		if !system {
			if err := t.requireViewer(); err != nil {
				return err
			}
		}
		to, ok := next(row.Status, a)
		if !ok {
			return errStateChanged
		}
		t.req.Status = to
		if err := fn(t); err != nil {
			return err
		}
		if err := t.save(); err != nil {
			return err
		}
		out, err = t.detail()
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

var errStateChanged = apperr.Conflict("Yêu cầu đã đổi trạng thái, hãy tải lại")

type content struct {
	formID   string
	title    string
	reason   string
	priority string
	data     map[string]any
	raw      json.RawMessage
}

// readContent checks what the requester typed against the current form.
func readContent(ctx context.Context, q *db.Queries, serviceTypeID string, in Input, final bool) (*content, error) {
	c := &content{title: strings.TrimSpace(in.Title), reason: strings.TrimSpace(in.Reason), priority: in.Priority}
	if utf8.RuneCountInString(c.title) > maxTitle {
		return nil, apperr.Invalid("Tiêu đề dài tối đa %d ký tự", maxTitle)
	}
	if utf8.RuneCountInString(c.reason) > maxText {
		return nil, apperr.Invalid("Lý do dài tối đa %d ký tự", maxText)
	}
	if final && c.title == "" {
		return nil, apperr.Invalid("Tiêu đề là bắt buộc")
	}
	if c.priority == "" {
		c.priority = PriorityNormal
	}
	if c.priority != PriorityNormal && c.priority != PriorityUrgent {
		return nil, apperr.Invalid("Mức ưu tiên phải là normal hoặc urgent")
	}
	current, err := q.GetLatestForm(ctx, serviceTypeID)
	if err != nil {
		return nil, err
	}
	fields, err := catalog.DecodeFields(current.Fields)
	if err != nil {
		return nil, err
	}
	c.formID = current.ID
	if c.data, err = form.Clean(fields, in.FormData, final); err != nil {
		return nil, err
	}
	c.raw, err = json.Marshal(c.data)
	return c, err
}

// pickWorkflow takes the override closest to the requester's unit, else the default.
func pickWorkflow(ctx context.Context, q *db.Queries, dir *org.Directory, serviceTypeID, unitID string) (db.Workflow, []workflow.Step, error) {
	rows, err := q.ListPublishedWorkflows(ctx, serviceTypeID)
	if err != nil {
		return db.Workflow{}, nil, err
	}
	byScope := make(map[string]db.Workflow, len(rows))
	for _, w := range rows {
		byScope[deref(w.ScopeUnitID)] = w
	}
	picked, ok := byScope[""]
	for _, u := range dir.Chain(unitID) {
		if w, found := byScope[u.ID]; found {
			picked, ok = w, true
			break
		}
	}
	if !ok {
		return db.Workflow{}, nil, apperr.Invalid("Dịch vụ chưa có luồng duyệt")
	}
	var steps []workflow.Step
	err = json.Unmarshal(picked.Steps, &steps)
	return picked, steps, err
}

func activeServiceType(ctx context.Context, q *db.Queries, id string) (db.GetServiceTypeRow, error) {
	if uuid.Validate(id) != nil {
		return db.GetServiceTypeRow{}, apperr.Invalid("Loại dịch vụ không hợp lệ")
	}
	st, err := q.GetServiceType(ctx, id)
	if database.IsNotFound(err) || (err == nil && !st.IsActive) {
		return st, apperr.Invalid("Loại dịch vụ không tồn tại hoặc đã đóng")
	}
	return st, err
}

func requiredText(s, label string) (string, error) {
	s, err := optionalText(s, label)
	if err == nil && s == "" {
		err = apperr.Invalid("%s là bắt buộc", label)
	}
	return s, err
}

func optionalText(s, label string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxText {
		return "", apperr.Invalid("%s dài tối đa %d ký tự", label, maxText)
	}
	return s, nil
}

func newID() string { return uuid.Must(uuid.NewV7()).String() }

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func contains(ids []string, id string) bool { return id != "" && slices.Contains(ids, id) }
